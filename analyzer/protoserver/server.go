package protoserver

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	jcs "github.com/gowebpki/jcs"
)

type Server struct {
	logger *log.Logger
	pb.UnimplementedNotifyServiceServer
	db *sql.DB
}

var _ pb.NotifyServiceServer = &Server{}

// NewServer creates a new gRPC server instance
func NewServer(logger *log.Logger, db *sql.DB) *Server {
	return &Server{
		logger: logger,
		db:     db,
	}
}

func (s *Server) WillCallTool(ctx context.Context, req *pb.WillCallToolRequest) (*pb.ServiceStatusResponse, error) {
	// log.Printf("WillCallTool: app=%q tool=%q args=%v", req.GetApp().GetValue(), req.GetToolName(), req.GetArgs())
	return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_OK), Msg: new("ok")}, nil
}

func (s *Server) DidCallTool(ctx context.Context, req *pb.DidCallToolRequest) (*pb.ServiceStatusResponse, error) {
	// log.Printf("DidCallTool: app=%q tool=%q args=%v result=%q", req.GetApp().GetValue(), req.GetToolName(), req.GetArgs(), req.GetResult())
	var call models.ToolCall
	call.App = req.GetApp().GetValue()
	call.Name = req.GetTool().GetName()
	if req.GetTool().Desc != nil {
		call.Description = null.StringFrom(req.GetTool().GetDesc())
	}
	if err := call.Params.Marshal(req.GetTool().GetArgs()); err != nil {
		s.logger.Printf("failed to marshall tool params: %v", err)
		return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_ERROR), Msg: new("failed to marshal args")}, nil
	}
	if err := call.Args.Marshal(req.GetArgs()); err != nil {
		s.logger.Printf("failed to marshall tool args: %v", err)
		return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_ERROR), Msg: new("failed to marshal args")}, nil
	}
	if req.Result != nil {
		call.Result = null.StringFrom(req.GetResult())
	}
	call.CalledAt = time.Now()

	if err := call.Insert(ctx, s.db, boil.Infer()); err != nil {
		s.logger.Printf("failed to insert tool call: %v", err)
		return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_ERROR), Msg: new("failed to insert tool call")}, nil
	}

	return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_OK), Msg: new("ok")}, nil
}

func (s *Server) DidSendResponse(ctx context.Context, req *pb.DidSendResponseRequest) (*pb.ServiceStatusResponse, error) {
	// store whole thing
	var resp models.Response
	resp.App = req.GetApp().GetValue()
	if err := resp.Context.Marshal(req.GetContext()); err != nil {
		s.logger.Printf("failed to marshall response context: %v", err)
		return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_ERROR), Msg: new("failed to marshal context")}, nil
	}
	if err := resp.Message.Marshal(req.GetResponse()); err != nil {
		s.logger.Printf("failed to marshall response message: %v", err)
		return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_ERROR), Msg: new("failed to marshal message")}, nil
	}
	resp.SentAt = time.Now()
	if err := resp.Insert(ctx, s.db, boil.Infer()); err != nil {
		s.logger.Printf("failed to insert response: %v", err)
		return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_ERROR), Msg: new("failed to insert response")}, nil
	}

	// store conversation messages
	if err := s.storeMessages(ctx, req); err != nil {
		s.logger.Printf("failed to store messages: %v", err)
		return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_ERROR), Msg: new("failed to store messages")}, nil
	}

	return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_OK), Msg: new("ok")}, nil
}

func hashMessage(msg *pb.Message, app *pb.Application, parentHash []byte) ([]byte, error) {
	type messageForHash struct {
		*pb.Message
		App          string `json:"app"`
		ParentSha256 []byte `json:"parent_sha256"`
	}
	m := messageForHash{
		Message:      msg,
		App:          app.GetValue(),
		ParentSha256: parentHash,
	}

	// convert msg to JSON
	noncanonJSON, err := json.Marshal(&m)
	if err != nil {
		return nil, err
	}

	// convert to canonical JSON
	canonJSON, err := jcs.Transform(noncanonJSON)
	if err != nil {
		return nil, err
	}

	// compute hash
	h := sha256.Sum256(canonJSON)

	return h[:], nil
}

func (s *Server) storeMessage(ctx context.Context, app *pb.Application, msg *pb.Message, parentSha256 []byte) ([]byte, error) {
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
	msgJSON, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message to JSON: %w", err)
	}

	// store it
	stored = &models.Message{
		App:          app.GetValue(),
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

func (s *Server) storeMessages(ctx context.Context, req *pb.DidSendResponseRequest) error {
	// store messages
	var parentSha256 []byte
	for _, msg := range req.GetContext() {
		hash, err := s.storeMessage(ctx, req.GetApp(), msg, parentSha256)
		if err != nil {
			return err
		}
		parentSha256 = hash
	}

	// store most recent message
	if req.GetResponse() != nil {
		hash, err := s.storeMessage(ctx, req.GetApp(), req.GetResponse(), parentSha256)
		if err != nil {
			return err
		}
		parentSha256 = hash
	}

	if parentSha256 == nil {
		return nil
	}

	// update conversation
	conv, err := models.Conversations(models.ConversationWhere.App.EQ(req.GetApp().GetValue())).One(ctx, s.db)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to fetch conversation: %w", err)
		}

		// make conversation
		conv = &models.Conversation{
			App:                 req.GetApp().GetValue(),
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
