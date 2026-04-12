package convs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/hashing"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"github.com/gowebpki/jcs"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type Service struct {
	logger *log.Logger
	db     *sql.DB
}

type ConversationListItem struct {
	ID                int        `json:"id"`
	LastMessageSentAt *time.Time `json:"last_message_sent_at"`
}

func NewService(logger *log.Logger, db *sql.DB) *Service {
	return &Service{
		logger: logger,
		db:     db,
	}
}

func hashMessage(msg *pb.Message, app string, parent *models.Message) ([]byte, error) {
	pbCanonMashal := func(m proto.Message) ([]byte, error) {
		jsonBytes, err := protojson.Marshal(m)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal proto message to JSON: %w", err)
		}
		canonJSON, err := jcs.Transform(jsonBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to convert JSON to canonical form: %w", err)
		}
		return canonJSON, nil
	}

	// convert msg and app to canonical JSON
	msgJSON, err := pbCanonMashal(msg)
	if err != nil {
		return nil, err
	}

	// make envelope for hashing
	type messageForHash struct {
		Msg          []byte `json:"message"`
		App          string `json:"app"`
		ParentSha256 []byte `json:"parent_sha256"`
	}
	m := messageForHash{
		Msg: msgJSON,
		App: app,
	}
	if parent != nil {
		m.ParentSha256 = parent.Sha256
	}

	return hashing.Compute(&m)
}

func (s *Service) getMessageBySHA(ctx context.Context, sha []byte) (*models.Message, error) {
	return models.Messages(models.MessageWhere.Sha256.EQ(sha)).One(ctx, s.db)
}

func (s *Service) storeMessage(ctx context.Context, app string, msg *pb.Message, parent *models.Message) (*models.Message, error) {
	// hash message
	hash, err := hashMessage(msg, app, parent)
	if err != nil {
		return nil, fmt.Errorf("failed to hash message: %w", err)
	}

	// retreive it from DB if we've seen it before
	stored, err := s.getMessageBySHA(ctx, hash)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("failed to fetch existing message: %w", err)
		}
	}

	if stored != nil {
		// already exists
		return stored, nil
	}

	// convert to JSON
	msgJSON, err := protojson.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message to JSON: %w", err)
	}

	// store it
	stored = &models.Message{
		App:     app,
		Sha256:  hash,
		Content: msgJSON,
		SentAt:  msg.GetTimestamp().AsTime(),
	}
	if parent != nil {
		stored.ParentID = null.IntFrom(parent.ID)
	}
	if err := stored.Insert(ctx, s.db, boil.Infer()); err != nil {
		return nil, fmt.Errorf("failed to insert message: %w", err)
	}

	return stored, nil
}

func (s *Service) GetAllMessages(ctx context.Context) ([]*models.Message, error) {
	return models.Messages().All(ctx, s.db)
}

func (s *Service) List(ctx context.Context, page, perPage int) ([]ConversationListItem, int64, error) {
	offset := (page - 1) * perPage

	total, err := models.Conversations().Count(ctx, s.db)
	if err != nil {
		return nil, 0, fmt.Errorf("count conversations: %w", err)
	}

	query := "SELECT c." + models.ConversationColumns.ID + ", m." + models.MessageColumns.SentAt +
		" FROM " + models.TableNames.Conversations + " c" +
		" LEFT JOIN " + models.TableNames.Messages + " m" +
		" ON c." + models.ConversationColumns.LatestMessageID + " = m." + models.MessageColumns.ID +
		" ORDER BY m." + models.MessageColumns.SentAt + " DESC" +
		" LIMIT $1 OFFSET $2"

	rows, err := s.db.QueryContext(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()

	items := make([]ConversationListItem, 0, perPage)
	for rows.Next() {
		var item ConversationListItem
		var sentAt sql.NullTime
		if err := rows.Scan(&item.ID, &sentAt); err != nil {
			return nil, 0, fmt.Errorf("scan conversation row: %w", err)
		}
		if sentAt.Valid {
			t := sentAt.Time
			item.LastMessageSentAt = &t
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate conversation rows: %w", err)
	}
	if items == nil {
		items = []ConversationListItem{}
	}

	return items, total, nil
}

func (s *Service) StoreMessages(ctx context.Context, app string, context []*pb.Message, resp *pb.Message) error {
	// store messages
	var parent *models.Message
	for _, msg := range context {
		stored, err := s.storeMessage(ctx, app, msg, parent)
		if err != nil {
			return err
		}
		parent = stored
	}

	// store most recent message
	if resp != nil {
		stored, err := s.storeMessage(ctx, app, resp, parent)
		if err != nil {
			return err
		}
		parent = stored
	}

	if parent == nil {
		return nil
	}

	// update conversation
	conv, err := models.Conversations(models.ConversationWhere.App.EQ(app)).One(ctx, s.db)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to fetch conversation: %w", err)
		}

		// make conversation
		conv = &models.Conversation{
			App:             app,
			LatestMessageID: parent.ID,
		}
		if err := conv.Insert(ctx, s.db, boil.Infer()); err != nil {
			return fmt.Errorf("failed to insert conversation: %w", err)
		}
	} else {
		// update existing conversation
		conv.LatestMessageID = parent.ID
		if _, err := conv.Update(ctx, s.db, boil.Infer()); err != nil {
			return fmt.Errorf("failed to update conversation: %w", err)
		}
	}

	return nil
}

func (s *Service) GetFullConversation(ctx context.Context, convID int) (*models.Conversation, models.MessageSlice, error) {
	// get conversation
	conv, err := models.FindConversation(ctx, s.db, convID)
	if err != nil {
		return nil, nil, err
	}

	// get messages
	query := "WITH RECURSIVE tree AS (" +
		" SELECT * FROM " + models.TableNames.Messages + " WHERE " + models.MessageColumns.ID + " = $1" +
		" UNION ALL" +
		" SELECT m.* FROM " + models.TableNames.Messages + " m" +
		" JOIN tree t ON m." + models.MessageColumns.ID + " = t." + models.MessageColumns.ParentID +
		") SELECT * FROM tree"
	messages, err := models.Messages(qm.SQL(query, conv.LatestMessageID)).All(ctx, s.db)
	if err != nil {
		return nil, nil, err
	}

	return conv, messages, nil
}
