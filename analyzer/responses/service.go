package responses

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aarondl/sqlboiler/v4/boil"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"google.golang.org/protobuf/encoding/protojson"
)

type Response struct {
	models.Response
	Context []*pb.Message
	Message *pb.Message
}

type Service struct {
	logger *log.Logger
	db     *sql.DB
}

func NewService(logger *log.Logger, db *sql.DB) *Service {
	return &Service{logger: logger, db: db}
}

func (s *Service) GetAllResponses(ctx context.Context) ([]*Response, error) {
	dbResponses, err := models.Responses().All(ctx, s.db)
	if err != nil {
		return nil, err
	}

	var responses []*Response
	for _, dbResp := range dbResponses {
		ctxMsgs, err := unmarshalResponseContext(dbResp.Context)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal context for response %d: %w", dbResp.ID, err)
		}

		var pbMsg pb.Message
		if err := protojson.Unmarshal([]byte(dbResp.Message), &pbMsg); err != nil {
			return nil, fmt.Errorf("failed to unmarshal message for response %d: %w", dbResp.ID, err)
		}

		responses = append(responses, &Response{
			Response: *dbResp,
			Context:  ctxMsgs,
			Message:  &pbMsg,
		})
	}

	return responses, nil
}

func (s *Service) InsertResponse(ctx context.Context, app *pb.Application, context []*pb.Message, message *pb.Message, sentAt time.Time) error {
	ctxBytes, err := marshalResponseContext(context)
	if err != nil {
		return fmt.Errorf("marshal context: %w", err)
	}
	msgBytes, err := protojson.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}
	resp := models.Response{
		App:     app.GetValue(),
		SentAt:  sentAt,
		Context: ctxBytes,
		Message: msgBytes,
	}
	if err := resp.Insert(ctx, s.db, boil.Infer()); err != nil {
		return fmt.Errorf("insert response: %w", err)
	}
	return nil
}

func marshalResponseContext(msgs []*pb.Message) ([]byte, error) {
	if len(msgs) == 0 {
		return []byte("[]"), nil
	}

	raw := make([]json.RawMessage, 0, len(msgs))
	for _, m := range msgs {
		b, err := protojson.Marshal(m)
		if err != nil {
			return nil, err
		}
		raw = append(raw, json.RawMessage(b))
	}

	return json.Marshal(raw)
}

func unmarshalResponseContext(rawJSON []byte) ([]*pb.Message, error) {
	if len(rawJSON) == 0 || string(rawJSON) == "null" {
		return nil, nil
	}

	var rawMsgs []json.RawMessage
	if err := json.Unmarshal(rawJSON, &rawMsgs); err != nil {
		return nil, err
	}

	msgs := make([]*pb.Message, 0, len(rawMsgs))
	for _, rawMsg := range rawMsgs {
		var msg pb.Message
		if err := protojson.Unmarshal(rawMsg, &msg); err != nil {
			return nil, err
		}
		msgs = append(msgs, &msg)
	}

	return msgs, nil
}
