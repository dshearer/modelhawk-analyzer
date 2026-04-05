package convs

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/mherrors"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"github.com/gowebpki/jcs"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type Service struct {
	logger *log.Logger
	db     *sql.DB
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

	// convert msg to JSON
	noncanonJSON, err := json.Marshal(&m)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message for hashing: %w", err)
	}

	// convert to canonical JSON
	canonJSON, err := jcs.Transform(noncanonJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to convert message JSON to canonical form: %w", err)
	}

	// compute hash
	h := sha256.Sum256(canonJSON)

	return h[:], nil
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
	stored = &models.Message{
		App:          app,
		Sha256:       hash,
		Content:      msgJSON,
		SentAt:       msg.GetTimestamp().AsTime(),
		ParentSha256: null.BytesFrom(parentSha256),
	}
	if err := stored.Insert(ctx, s.db, boil.Infer()); err != nil {
		return nil, fmt.Errorf("failed to insert message: %w", err)
	}

	return hash, nil
}

func (s *Service) StoreMessages(ctx context.Context, app string, context []*pb.Message, resp *pb.Message) error {
	// store messages
	var parentSha256 []byte
	for _, msg := range context {
		hash, err := s.storeMessage(ctx, app, msg, parentSha256)
		if err != nil {
			return err
		}
		parentSha256 = hash
	}

	// store most recent message
	if resp != nil {
		hash, err := s.storeMessage(ctx, app, resp, parentSha256)
		if err != nil {
			return err
		}
		parentSha256 = hash
	}

	if parentSha256 == nil {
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
			App:                 app,
			LatestMessageSha256: parentSha256,
		}
		if err := conv.Insert(ctx, s.db, boil.Infer()); err != nil {
			return fmt.Errorf("failed to insert conversation: %w", err)
		}
	} else {
		// update existing conversation
		conv.LatestMessageSha256 = parentSha256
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
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, mherrors.ErrNotFound
		}
		return nil, nil, fmt.Errorf("failed to fetch conversation: %w", err)
	}

	// get messages
	query := "WITH RECURSIVE tree AS (" +
		" SELECT * FROM " + models.TableNames.Messages + " WHERE " + models.MessageColumns.Sha256 + " = $1" +
		" UNION ALL" +
		" SELECT m.* FROM " + models.TableNames.Messages + " m" +
		" JOIN tree t ON m." + models.MessageColumns.Sha256 + " = t." + models.MessageColumns.ParentSha256 +
		") SELECT * FROM tree"
	messages, err := models.Messages(qm.SQL(query, conv.LatestMessageSha256)).All(ctx, s.db)
	if err != nil {
		return nil, nil, err
	}

	return conv, messages, nil
}
