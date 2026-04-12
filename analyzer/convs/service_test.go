package convs

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"io"
	"log"
	"testing"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/types"
	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"github.com/dylan/modelhawk-analyzer/analyzer/testutils"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type serviceTestSuite struct {
	testutils.DBSuite
	service *Service
}

func TestConvService(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping database-backed test in short mode")
	}
	suite.Run(t, new(serviceTestSuite))
}

func (s *serviceTestSuite) SetupSuite() {
	s.DBSuite.SetupSuite()
	s.service = NewService(log.New(io.Discard, "", 0), s.DB)
}

func (s *serviceTestSuite) TestStoreMessage() {
	/*
		Set up
	*/
	appName := "unit-test-app"
	app := &pb.Application{Value: &appName}
	msgTime := time.Now().UTC().Truncate(time.Microsecond)

	/*
		Call - insert first message
	*/
	msg := &pb.Message{
		Msg: &pb.Message_User{User: &pb.UserMessage{
			Contents: []*pb.MessageContent{
				{
					Content: &pb.MessageContent_Text{
						Text: &pb.TextContent{Content: new("hello")},
					},
				},
			},
		}},
		Timestamp: timestamppb.New(msgTime),
	}
	firstStored, err := s.service.storeMessage(s.T().Context(), app.GetValue(), msg, nil)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage first insert failed")
	s.Require().NotNil(firstStored, "expected stored message result")
	s.Require().Len(firstStored.Sha256, sha256.Size, "expected SHA-256 hash length")
	s.Require().NotZero(firstStored.ID, "expected DB-assigned message id")
	s.Require().Equal(appName, firstStored.App)
	s.Require().True(firstStored.SentAt.UTC().Equal(msgTime), "expected sent_at %v, got %v", msgTime, firstStored.SentAt.UTC())
	s.Require().False(firstStored.ParentID.Valid, "expected no parent id for first message")

	var unmarshalled pb.Message
	s.Require().NoError(protojson.Unmarshal([]byte(firstStored.Content.String()), &unmarshalled), "failed to unmarshal stored message content")
	s.Require().Equal(msg, &unmarshalled)

	/*
		Call - insert duplicate message
	*/
	secondStored, err := s.service.storeMessage(s.T().Context(), app.GetValue(), msg, nil)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage duplicate insert failed")
	s.Require().True(bytes.Equal(firstStored.Sha256, secondStored.Sha256), "expected duplicate hash %x, got %x", firstStored.Sha256, secondStored.Sha256)
	count, err := models.Messages(models.MessageWhere.Sha256.EQ(firstStored.Sha256)).Count(s.T().Context(), s.DB)
	s.Require().NoError(err, "failed counting stored duplicates")
	s.Require().Equal(int64(1), count, "expected exactly 1 row for hash %x", firstStored.Sha256)

	/*
		Call - insert child message
	*/
	nextMsg := &pb.Message{
		Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{
			Contents: []*pb.MessageContent{
				{
					Content: &pb.MessageContent_Text{
						Text: &pb.TextContent{Content: new("Hi")},
					},
				},
			},
		}},
		Timestamp: timestamppb.New(msgTime.Add(1 * time.Second)),
	}
	childStored, err := s.service.storeMessage(s.T().Context(), app.GetValue(), nextMsg, firstStored)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage chained insert failed")

	s.Require().NoError(err, "failed to fetch stored message")
	s.Require().NotZero(childStored.ID, "expected DB-assigned message id")
	s.Require().Equal(appName, childStored.App)
	s.Require().True(childStored.SentAt.UTC().Equal(nextMsg.GetTimestamp().AsTime()), "expected sent_at %v, got %v", nextMsg.GetTimestamp().AsTime(), childStored.SentAt.UTC())
	s.Require().True(childStored.ParentID.Valid, "expected parent_id")
	s.Require().Equal(firstStored.ID, childStored.ParentID.Int, "expected parent_id to match first message id")

	s.Require().NoError(protojson.Unmarshal([]byte(childStored.Content.String()), &unmarshalled), "failed to unmarshal stored message content")
	s.Require().Equal(nextMsg, &unmarshalled)
}

func (s *serviceTestSuite) TestStoreMessages() {
	// Build a deterministic, ordered sequence of messages for one app.
	ctx := s.T().Context()
	appName := "unit-test-app-store-messages"
	app := &pb.Application{Value: &appName}
	base := time.Now().UTC().Truncate(time.Microsecond)

	msg1 := &pb.Message{
		Msg:       &pb.Message_User{User: &pb.UserMessage{}},
		Timestamp: timestamppb.New(base),
	}
	msg2 := &pb.Message{
		Msg:       &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(base.Add(1 * time.Second)),
	}
	msg3 := &pb.Message{
		Msg:       &pb.Message_User{User: &pb.UserMessage{}},
		Timestamp: timestamppb.New(base.Add(2 * time.Second)),
	}

	req1 := &pb.DidSendResponseRequest{
		App:      app,
		Context:  []*pb.Message{msg1, msg2},
		Response: msg3,
	}

	// First call should create a 3-message chain and create a conversation row.
	err := s.service.StoreMessages(ctx, app.GetValue(), req1.GetContext(), req1.GetResponse())
	s.Require().NoError(err, "storeMessages initial call failed")

	chain, err := models.Messages(models.MessageWhere.App.EQ(appName)).All(ctx, s.DB)
	s.Require().NoError(err, "failed querying stored message chain with boilerplate")
	s.Require().NotEmpty(chain, "expected stored message chain results")
	s.Require().Len(chain, 3, "expected 3 messages in stored chain")

	s.Require().Len(chain, 3, "expected 3 chained messages")
	// Parent links should form msg1 -> msg2 -> msg3.
	s.False(chain[0].ParentID.Valid, "expected first message to have no parent")
	s.Equal(chain[0].ID, chain[1].ParentID.Int, "expected second message parent_id to match first message id")
	s.True(chain[1].ParentID.Valid, "expected second message parent_id to be populated")
	s.Equal(chain[1].ID, chain[2].ParentID.Int, "expected third message parent_id to match second message id")
	s.True(chain[2].ParentID.Valid, "expected third message parent_id to be populated")
	s.Equal(chain[1].ID, chain[2].ParentID.Int, "expected third message parent_id to match second message id")

	// check the conversation
	conv, err := models.Conversations(models.ConversationWhere.App.EQ(appName)).One(ctx, s.DB)
	s.Require().NoError(err, "failed querying conversation")
	s.Require().NotNil(conv, "expected conversation result")
	s.Equal(appName, conv.App)
	s.Equal(chain[2].ID, conv.LatestMessageID, "expected conversation latest_message_id to match last message id")

	msg4 := &pb.Message{
		Msg:       &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(base.Add(3 * time.Second)),
	}
	req2 := &pb.DidSendResponseRequest{
		App:      app,
		Context:  []*pb.Message{msg1, msg2, msg3},
		Response: msg4,
	}

	// Second call replays prior context and appends one new response message.
	err = s.service.StoreMessages(ctx, app.GetValue(), req2.GetContext(), req2.GetResponse())
	s.Require().NoError(err, "storeMessages update call failed")

	messageCount, err := models.Messages(models.MessageWhere.App.EQ(appName)).Count(ctx, s.DB)
	s.Require().NoError(err, "failed counting messages after second storeMessages call")
	s.Equal(int64(4), messageCount, "expected only one new message after second storeMessages call")

	conv, err = models.Conversations(models.ConversationWhere.App.EQ(appName)).One(ctx, s.DB)

	conv, err = models.Conversations(models.ConversationWhere.App.EQ(appName)).One(ctx, s.DB)
	s.Require().NoError(err, "failed querying conversation")
	storedMsg4, err := models.Messages(models.MessageWhere.App.EQ(appName), models.MessageWhere.SentAt.EQ(msg4.GetTimestamp().AsTime())).One(ctx, s.DB)
	s.Require().NoError(err, "failed querying newest message")

	// Conversation latest hash should now point at msg4.
	s.Equal(conv.LatestMessageID, storedMsg4.ID, "expected conversation latest hash to be updated to the newest response")
	s.Equal(storedMsg4.ID, storedMsg4.ID, "expected latest_message_id to track newest response")

	convCount, err := models.Conversations(models.ConversationWhere.App.EQ(appName)).Count(ctx, s.DB)
	s.Require().NoError(err, "failed counting conversations for app")
	// Updates should not create duplicate conversation records for the same app.
	s.Equal(int64(1), convCount, "expected a single conversation row per app")
}

func (s *serviceTestSuite) TestGetFullConversation_ReturnsLatestChain() {
	ctx := s.T().Context()
	now := time.Now().UTC().Truncate(time.Microsecond)

	rootHash := bytes.Repeat([]byte{0x11}, 32)
	midHash := bytes.Repeat([]byte{0x22}, 32)
	leafHash := bytes.Repeat([]byte{0x33}, 32)
	sideHash := bytes.Repeat([]byte{0x44}, 32)

	root := &models.Message{
		Sha256:  rootHash,
		App:     "webapp-test",
		SentAt:  now,
		Content: types.JSON([]byte(`{"role":"user","content":"root"}`)),
	}
	s.Require().NoError(root.Insert(ctx, s.DB, boil.Infer()))

	mid := &models.Message{
		Sha256:   midHash,
		App:      "webapp-test",
		SentAt:   now.Add(1 * time.Second),
		Content:  types.JSON([]byte(`{"role":"assistant","content":"mid"}`)),
		ParentID: null.IntFrom(root.ID),
	}
	s.Require().NoError(mid.Insert(ctx, s.DB, boil.Infer()))

	leaf := &models.Message{
		Sha256:   leafHash,
		App:      "webapp-test",
		SentAt:   now.Add(2 * time.Second),
		Content:  types.JSON([]byte(`{"role":"user","content":"leaf"}`)),
		ParentID: null.IntFrom(mid.ID),
	}
	s.Require().NoError(leaf.Insert(ctx, s.DB, boil.Infer()))

	// This message shares a parent with leaf but is not on the latest chain.
	side := &models.Message{
		Sha256:   sideHash,
		App:      "webapp-test",
		SentAt:   now.Add(3 * time.Second),
		Content:  types.JSON([]byte(`{"role":"assistant","content":"side"}`)),
		ParentID: null.IntFrom(mid.ID),
	}
	s.Require().NoError(side.Insert(ctx, s.DB, boil.Infer()))

	conv := &models.Conversation{
		App:             "webapp-test",
		LatestMessageID: leaf.ID,
	}
	s.Require().NoError(conv.Insert(ctx, s.DB, boil.Infer()))

	fetchedConv, messages, err := s.service.GetFullConversation(ctx, conv.ID)
	s.Require().NoError(err)
	s.Require().NotNil(fetchedConv)
	s.Equal(conv.ID, fetchedConv.ID)

	returned := map[string]bool{}
	for _, m := range messages {
		returned[string(m.Sha256)] = true
	}
	s.Len(messages, 3, "expected only latest chain messages")
	s.True(returned[string(rootHash)], "expected root message in chain")
	s.True(returned[string(midHash)], "expected middle message in chain")
	s.True(returned[string(leafHash)], "expected latest message in chain")
	s.False(returned[string(sideHash)], "did not expect sibling branch message")
}

func (s *serviceTestSuite) TestGetFullConversation_NotFound() {
	conv, messages, err := s.service.GetFullConversation(s.T().Context(), 999999)
	s.Require().Error(err)
	s.ErrorIs(err, sql.ErrNoRows)
	s.Nil(conv)
	s.Nil(messages)
}
