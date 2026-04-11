package main

import (
	"io"
	"log"
	"testing"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"github.com/dylan/modelhawk-analyzer/analyzer/responses"
	"github.com/dylan/modelhawk-analyzer/analyzer/testutils"
	"github.com/stretchr/testify/suite"
)

type remakeConvsTestSuite struct {
	testutils.DBSuite
	respSvc *responses.Service
}

func TestRemakeConvs(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping database-backed test in short mode")
	}
	suite.Run(t, new(remakeConvsTestSuite))
}

func (s *remakeConvsTestSuite) SetupTest() {
	s.DBSuite.SetupTest()
	s.respSvc = responses.NewService(log.New(io.Discard, "", 0), s.DB)
}

func (s *remakeConvsTestSuite) TestRemakeConvs() {
	/*
		Set up
	*/

	const appName = "some-app"

	// make responses
	app := &pb.Application{
		Value: new(appName),
	}
	context := []*pb.Message{
		{
			Msg: &pb.Message_System{
				System: &pb.SystemMessage{
					Contents: []*pb.MessageContent{
						{
							Content: &pb.MessageContent_Text{
								Text: &pb.TextContent{Content: new("This is a system prompt")},
							},
						},
					},
				},
			},
		},
		{
			Msg: &pb.Message_User{
				User: &pb.UserMessage{
					Contents: []*pb.MessageContent{
						{
							Content: &pb.MessageContent_Text{
								Text: &pb.TextContent{Content: new("hi")},
							},
						},
					},
				},
			},
		},
		{
			Msg: &pb.Message_Assistant{
				Assistant: &pb.AssistantMessage{
					Contents: []*pb.MessageContent{
						{
							Content: &pb.MessageContent_Thinking{
								Thinking: &pb.ThinkingContent{
									Content: new("The user is saying 'hi'"),
								},
							},
						},
						{
							Content: &pb.MessageContent_ToolCall{
								ToolCall: &pb.ToolCallContent{
									Tool: &pb.ToolInfo{
										Name: new("weather"),
									},
									Args: map[string]string{
										"when": "today",
									},
								},
							},
						},
					},
					StopReason: new("tool_call"),
				},
			},
		},
		{
			Msg: &pb.Message_ToolResult{
				ToolResult: &pb.ToolResultMessage{
					ToolName: new("weather"),
					Contents: []*pb.MessageContent{
						{
							Content: &pb.MessageContent_Text{
								Text: &pb.TextContent{
									Content: new("warm"),
								},
							},
						},
					},
				},
			},
		},
	}
	response := &pb.Message{
		Msg: &pb.Message_Assistant{
			Assistant: &pb.AssistantMessage{
				Contents: []*pb.MessageContent{
					{
						Content: &pb.MessageContent_Text{
							Text: &pb.TextContent{
								Content: new("Hello! It's a nice day today, isn't it?"),
							},
						},
					},
				},
			},
		},
	}

	s.Require().NoError(s.respSvc.InsertResponse(s.T().Context(), app, context, response, time.Now()), "failed to insert response")

	// add some junk to conversations/messages that should get cleared
	msg := &models.Message{
		App:     appName,
		Sha256:  []byte("junk"),
		Content: []byte("{}"),
		SentAt:  time.Now(),
	}
	s.Require().NoError(msg.Insert(s.T().Context(), s.DB, boil.Infer()), "failed to insert junk message")

	conv := &models.Conversation{
		App:                 appName,
		LatestMessageSha256: msg.Sha256,
		LatestMessageID:     null.Int64From(msg.ID),
	}
	s.Require().NoError(conv.Insert(s.T().Context(), s.DB, boil.Infer()), "failed to insert junk conversation")

	/*
		Run
	*/
	err := remakeConvsRun(s.T().Context(), s.DB)

	/*
		Test
	*/
	s.Require().NoError(err, "remakeConvsRun failed")

	// conversations should be rebuilt
	convDB, err := models.Conversations(models.ConversationWhere.App.EQ(appName)).One(s.T().Context(), s.DB)
	s.Require().NoError(err, "failed to fetch conversation")
	s.NotEmpty(convDB.LatestMessageSha256, "conversation should point to latest message")
}
