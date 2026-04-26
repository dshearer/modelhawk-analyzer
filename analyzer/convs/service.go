package convs

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/aarondl/sqlboiler/v4/queries"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/hashing"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"google.golang.org/protobuf/encoding/protojson"
)

type Service struct {
	logger *log.Logger
	db     *sql.DB
}

type ConversationListItem struct {
	App               string     `json:"app"`
	LastMessageSentAt *time.Time `json:"last_message_sent_at"`
}

type Session struct {
	App          string              `json:"app"`
	FirstMsgTime time.Time           `json:"first_msg_time"`
	LastMsgTIme  time.Time           `json:"last_msg_time"`
	Messages     models.MessageSlice `json:"messages"`
}

func NewSession(app string, messages models.MessageSlice) (*Session, error) {
	if len(messages) == 0 {
		return nil, fmt.Errorf("no messages provided")
	}

	lastMsg := messages[0]
	firstMsg := messages[len(messages)-1]
	lastMsgTs, err := getMsgTimestamp(lastMsg)
	if err != nil {
		// return nil, fmt.Errorf("failed to get timestamp for last message: %w", err)
	}
	firstMsgTs, err := getMsgTimestamp(firstMsg)
	if err != nil {
		// return nil, fmt.Errorf("failed to get timestamp for first message: %w", err)
	}

	return &Session{
		App:          app,
		FirstMsgTime: firstMsgTs,
		LastMsgTIme:  lastMsgTs,
		Messages:     messages,
	}, nil
}

func getMsgTimestamp(msg *models.Message) (time.Time, error) {
	var pbMsg pb.Message
	if err := protojson.Unmarshal(msg.Content, &pbMsg); err != nil {
		return time.Time{}, fmt.Errorf("failed to unmarshal message content: %w", err)
	}
	ts := pbMsg.GetTimestamp()
	if ts == nil {
		return time.Time{}, fmt.Errorf("message content missing timestamp")
	}
	return ts.AsTime(), nil
}

func NewService(logger *log.Logger, db *sql.DB) *Service {
	return &Service{
		logger: logger,
		db:     db,
	}
}

func (s *Service) storeMessage(ctx context.Context, app string, msg *pb.Message, parent *models.Message) (*models.Message, error) {
	// hash message content
	hash, err := hashing.ComputeForProtoMsg(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to hash message: %w", err)
	}

	// convert to JSON
	msgJSON, err := protojson.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message to JSON: %w", err)
	}

	var parentID any
	if parent != nil {
		parentID = parent.ID
	}

	const upsertAndReturnMessage = `
WITH lock AS (
	SELECT pg_advisory_xact_lock(
		hashtext($1),
		hashtext(encode($2, 'hex') || ':' || COALESCE($4::text, 'null'))
	)
),
existing AS (
	SELECT id, app, content, content_sha256, parent_id, created_at
	FROM messages, lock
	WHERE app = $1
		AND content_sha256 = $2
		AND parent_id IS NOT DISTINCT FROM $4::int
	LIMIT 1
),
ins AS (
	INSERT INTO messages (app, content, content_sha256, parent_id)
	SELECT $1, $3::jsonb, $2, $4::int
	FROM lock
	WHERE NOT EXISTS (SELECT 1 FROM existing)
	RETURNING id, app, content, content_sha256, parent_id, created_at
)
SELECT id, app, content, content_sha256, parent_id, created_at FROM ins
UNION ALL
SELECT id, app, content, content_sha256, parent_id, created_at FROM existing
LIMIT 1;
`

	var stored models.Message
	err = queries.Raw(upsertAndReturnMessage, app, hash, msgJSON, parentID).Bind(ctx, s.db, &stored)
	if err != nil {
		return nil, fmt.Errorf("failed to upsert message: %w", err)
	}

	return &stored, nil
}

func (s *Service) GetAllMessages(ctx context.Context) (models.MessageSlice, error) {
	return models.Messages().All(ctx, s.db)
}

func (s *Service) List(ctx context.Context, page, perPage int) (models.ConversationSlice, int64, error) {
	offset := (page - 1) * perPage

	// count convs
	total, err := models.Conversations().Count(ctx, s.db)
	if err != nil {
		return nil, 0, fmt.Errorf("count conversations: %w", err)
	}

	// get convs
	convs, err := models.Conversations(qm.OrderBy(models.ConversationColumns.LastMessageSentAt+" DESC"), qm.Limit(perPage), qm.Offset(offset)).All(ctx, s.db)
	if err != nil {
		return nil, 0, fmt.Errorf("fetch convs: %w", err)
	}

	return convs, total, nil
}

// Returns stored messages, leaf first.
func (s *Service) StoreMessages(ctx context.Context, app string, context []*pb.Message, resp *pb.Message) (models.MessageSlice, error) {
	storedMessages := make(models.MessageSlice, 0, len(context)+1)

	// store messages
	var parent *models.Message
	for _, msg := range context {
		stored, err := s.storeMessage(ctx, app, msg, parent)
		if err != nil {
			return nil, err
		}
		storedMessages = append(storedMessages, stored)
		parent = stored
	}

	// store most recent message
	if resp != nil {
		stored, err := s.storeMessage(ctx, app, resp, parent)
		if err != nil {
			return nil, err
		}
		storedMessages = append(storedMessages, stored)
	}

	slices.Reverse(storedMessages)
	return storedMessages, nil
}

func (s *Service) GetSessions(ctx context.Context, app string) ([]*Session, error) {
	leaves, err := s.GetLeaves(ctx, app)
	if err != nil {
		return nil, fmt.Errorf("get leaves: %w", err)
	}

	sessions := make([]*Session, 0, len(leaves))
	for _, leaf := range leaves {
		sessionMessages, err := s.GetSession(ctx, leaf.ID)
		if err != nil {
			return nil, fmt.Errorf("get session for leaf %d: %w", leaf.ID, err)
		}
		session, err := NewSession(app, sessionMessages)
		if err != nil {
			return nil, fmt.Errorf("create session for leaf %d: %w", leaf.ID, err)
		}
		sessions = append(sessions, session)
	}

	return sessions, nil
}

func (s *Service) GetLeaves(ctx context.Context, app string) (models.MessageSlice, error) {
	query := "SELECT * FROM " + models.TableNames.Messages +
		" WHERE " + models.MessageColumns.App + " = $1 AND " + models.MessageColumns.ID + " NOT IN (" +
		" SELECT " + models.MessageColumns.ParentID + " FROM " + models.TableNames.Messages +
		" WHERE " + models.MessageColumns.App + " = $1 AND " + models.MessageColumns.ParentID + " IS NOT NULL" +
		")"
	return models.Messages(qm.SQL(query, app)).All(ctx, s.db)
}

// GetSession returns the messages in a session, leaf first.
func (s *Service) GetSession(ctx context.Context, leafMsgID int) (models.MessageSlice, error) {
	query := "WITH RECURSIVE tree AS (" +
		" SELECT * FROM " + models.TableNames.Messages + " WHERE " + models.MessageColumns.ID + " = $1" +
		" UNION ALL" +
		" SELECT m.* FROM " + models.TableNames.Messages + " m" +
		" JOIN tree t ON m." + models.MessageColumns.ID + " = t." + models.MessageColumns.ParentID +
		") SELECT * FROM tree"
	messages, err := models.Messages(qm.SQL(query, leafMsgID)).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return nil, sql.ErrNoRows
	}
	return messages, nil
}

func (s *Service) GetFullConversation(ctx context.Context, app string) (models.MessageSlice, error) {
	messages, err := models.Messages(
		models.MessageWhere.App.EQ(app),
		qm.OrderBy(models.MessageColumns.CreatedAt+" DESC, "+models.MessageColumns.ID+" DESC"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return nil, sql.ErrNoRows
	}

	return messages, nil
}
