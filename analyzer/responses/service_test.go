package responses

import (
	"io"
	"log"
	"testing"
	"time"

	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/testutils"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type serviceTestSuite struct {
	testutils.DBSuite
	service *Service
}

func TestResponseService(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping database-backed test in short mode")
	}
	suite.Run(t, new(serviceTestSuite))
}

func (s *serviceTestSuite) SetupSuite() {
	s.DBSuite.SetupSuite()
	s.service = NewService(log.New(io.Discard, "", 0), s.DB)
}

func (s *serviceTestSuite) TestInsertResponseAndGetAllResponsesRoundTrip() {
	ctx := s.T().Context()
	appName := "responses-round-trip"
	app := &pb.Application{Value: &appName}
	sentAt := time.Now().UTC().Truncate(time.Microsecond)

	ctxMsg1 := &pb.Message{
		Msg: &pb.Message_User{User: &pb.UserMessage{}},
		Timestamp: timestamppb.New(sentAt),
	}
	ctxMsg2 := &pb.Message{
		Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(sentAt.Add(1 * time.Second)),
	}
	respMsg := &pb.Message{
		Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(sentAt.Add(2 * time.Second)),
	}

	err := s.service.InsertResponse(ctx, app, []*pb.Message{ctxMsg1, ctxMsg2}, respMsg, sentAt)
	s.Require().NoError(err, "insert response failed")

	responses, err := s.service.GetAllResponses(ctx)
	s.Require().NoError(err, "get all responses failed")
	s.Require().Len(responses, 1, "expected one response")

	got := responses[0]
	s.Equal(appName, got.App)
	s.True(got.SentAt.UTC().Equal(sentAt), "expected sent_at %v, got %v", sentAt, got.SentAt.UTC())

	s.Require().Len(got.Context, 2, "expected two context messages")
	s.True(proto.Equal(ctxMsg1, got.Context[0]), "first context message mismatch")
	s.True(proto.Equal(ctxMsg2, got.Context[1]), "second context message mismatch")
	s.True(proto.Equal(respMsg, got.Message), "response message mismatch")
}

func (s *serviceTestSuite) TestInsertResponseWithEmptyContext() {
	ctx := s.T().Context()
	appName := "responses-empty-context"
	app := &pb.Application{Value: &appName}
	sentAt := time.Now().UTC().Truncate(time.Microsecond)

	respMsg := &pb.Message{
		Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(sentAt),
	}

	err := s.service.InsertResponse(ctx, app, nil, respMsg, sentAt)
	s.Require().NoError(err, "insert response with empty context failed")

	responses, err := s.service.GetAllResponses(ctx)
	s.Require().NoError(err, "get all responses failed")
	s.Require().Len(responses, 1, "expected one response")

	got := responses[0]
	s.Require().NotNil(got.Context, "expected empty context slice, not nil")
	s.Len(got.Context, 0, "expected empty context")
	s.True(proto.Equal(respMsg, got.Message), "response message mismatch")
}
