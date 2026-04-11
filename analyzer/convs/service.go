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

func hashMessage(msg *pb.Message, app string, parentHash []byte) ([]byte, error) {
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
		Msg:          msgJSON,
		App:          app,
		ParentSha256: parentHash,
	}

	return hashing.Compute(&m)
}

func (s *Service) storeMessage(ctx context.Context, app string, msg *pb.Message, parentSha256 []byte) ([]byte, error) {
	// hash message
	hash, err := hashMessage(msg, app, parentSha256)
	if err != nil {
		return nil, fmt.Errorf("failed to hash message: %w", err)
	}

	// retreive it from DB if we've seen it before
	stored, err := models.FindMessage(ctx, s.db, hash[:], models.MessageColumns.Sha256)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("failed to fetch existing message: %w", err)
		}
	}

	if stored != nil {
		// already exists
		return hash, nil
	}

	// convert to JSON
	msgJSON, err := protojson.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message to JSON: %w", err)
	}

	// store it
	var parentMessageID null.Int64
	if len(parentSha256) > 0 {
		id, err := s.lookupMessageIDBySHA(ctx, parentSha256)
		if err != nil {
			return nil, fmt.Errorf("failed to lookup parent message id: %w", err)
		}
		if !id.Valid {
			return nil, fmt.Errorf("parent message id not found")
		}
		parentMessageID = id
	}

	stored = &models.Message{
		App:          app,
		Sha256:       hash,
		Content:      msgJSON,
		SentAt:       msg.GetTimestamp().AsTime(),
		ParentSha256: null.BytesFrom(parentSha256),
		ParentID:     parentMessageID,
	}
	if err := stored.Insert(ctx, s.db, boil.Infer()); err != nil {
		return nil, fmt.Errorf("failed to insert message: %w", err)
	}

	return hash, nil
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
	var parentSha256 []byte
	var parentMessageID null.Int64
	for _, msg := range context {
		hash, err := s.storeMessage(ctx, app, msg, parentSha256)
		if err != nil {
			return err
		}
		id, err := s.lookupMessageIDBySHA(ctx, hash)
		if err != nil {
			return fmt.Errorf("failed to lookup message id: %w", err)
		}
		parentMessageID = id
		parentSha256 = hash
	}

	// store most recent message
	if resp != nil {
		hash, err := s.storeMessage(ctx, app, resp, parentSha256)
		if err != nil {
			return err
		}
		id, err := s.lookupMessageIDBySHA(ctx, hash)
		if err != nil {
			return fmt.Errorf("failed to lookup message id: %w", err)
		}
		parentMessageID = id
		parentSha256 = hash
	}

	if parentSha256 == nil {
		return nil
	}
	if !parentMessageID.Valid {
		return fmt.Errorf("latest message id not found")
	}

	// update conversation
	conv, err := models.Conversations(models.ConversationWhere.App.EQ(app)).One(ctx, s.db)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to fetch conversation: %w", err)
		}

		// make conversation
		conv = &models.Conversation{
			App:                 app,
			LatestMessageSha256: parentSha256,
			LatestMessageID:     parentMessageID,
		}
		if err := conv.Insert(ctx, s.db, boil.Infer()); err != nil {
			return fmt.Errorf("failed to insert conversation: %w", err)
		}
	} else {
		// update existing conversation
		conv.LatestMessageSha256 = parentSha256
		conv.LatestMessageID = parentMessageID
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
	messages, err := models.Messages(qm.SQL(query, conv.LatestMessageID.Int64)).All(ctx, s.db)
	if err != nil {
		return nil, nil, err
	}

	return conv, messages, nil
}

func (s *Service) lookupMessageIDBySHA(ctx context.Context, sha []byte) (null.Int64, error) {
	if len(sha) == 0 {
		return null.Int64{}, nil
	}

	var id sql.NullInt64
	err := s.db.QueryRowContext(
		ctx,
		"SELECT id FROM "+models.TableNames.Messages+" WHERE "+models.MessageColumns.Sha256+" = $1",
		sha,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return null.Int64{}, nil
		}
		return null.Int64{}, err
	}

	if !id.Valid {
		return null.Int64{}, nil
	}

	return null.Int64From(id.Int64), nil
}
