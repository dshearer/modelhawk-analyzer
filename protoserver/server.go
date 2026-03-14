package protoserver

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/models"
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

	return &pb.ServiceStatusResponse{Result: new(pb.ServiceStatusResponse_RESULT_OK), Msg: new("ok")}, nil
}
