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
	App               string     `json:"app" boil:"app"`
	LastMessageSentAt *time.Time `json:"last_message_sent_at" boil:"last_message_sent_at"`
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

func (s *Service) GetAllMessages(ctx context.Context) ([]*models.Message, error) {
	return models.Messages().All(ctx, s.db)
}

func (s *Service) List(ctx context.Context, page, perPage int) ([]*models.Conversation, int64, error) {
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
