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
	firstHash, err := s.service.storeMessage(s.T().Context(), app.GetValue(), msg, nil)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage first insert failed")
	s.Require().Len(firstHash, sha256.Size, "expected SHA-256 hash length")

	dbMsg, err := models.Messages(models.MessageWhere.Sha256.EQ(firstHash)).One(s.T().Context(), s.DB)
	s.Require().NoError(err, "failed to fetch stored message")
	s.Require().NotZero(dbMsg.ID, "expected DB-assigned message id")
	s.Require().Equal(appName, dbMsg.App)
	s.Require().True(dbMsg.SentAt.UTC().Equal(msgTime), "expected sent_at %v, got %v", msgTime, dbMsg.SentAt.UTC())
	s.Require().False(dbMsg.ParentSha256.Valid, "expected no parent hash for first message")
	s.Require().False(dbMsg.ParentID.Valid, "expected no parent id for first message")

	var unmarshalled pb.Message
	s.Require().NoError(protojson.Unmarshal([]byte(dbMsg.Content.String()), &unmarshalled), "failed to unmarshal stored message content")
	s.Require().Equal(msg, &unmarshalled)

	/*
		Call - insert duplicate message
	*/
	secondInsertHash, err := s.service.storeMessage(s.T().Context(), app.GetValue(), msg, nil)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage duplicate insert failed")
	s.Require().True(bytes.Equal(firstHash, secondInsertHash), "expected duplicate hash %x, got %x", firstHash, secondInsertHash)
	count, err := models.Messages(models.MessageWhere.Sha256.EQ(firstHash)).Count(s.T().Context(), s.DB)
	s.Require().NoError(err, "failed counting stored duplicates")
	s.Require().Equal(int64(1), count, "expected exactly 1 row for hash %x", firstHash)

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
	secondHash, err := s.service.storeMessage(s.T().Context(), app.GetValue(), nextMsg, firstHash)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage chained insert failed")

	dbNextMsg, err := models.Messages(models.MessageWhere.Sha256.EQ(secondHash)).One(s.T().Context(), s.DB)
	s.Require().NoError(err, "failed to fetch stored message")
	s.Require().NotZero(dbNextMsg.ID, "expected DB-assigned message id")
	s.Require().Equal(appName, dbNextMsg.App)
	s.Require().True(dbNextMsg.SentAt.UTC().Equal(nextMsg.GetTimestamp().AsTime()), "expected sent_at %v, got %v", nextMsg.GetTimestamp().AsTime(), dbNextMsg.SentAt.UTC())
	s.Require().Equal(firstHash, dbNextMsg.ParentSha256.Bytes, "expected parent hash %x, got %x", firstHash, dbNextMsg.ParentSha256.Bytes)
	s.Require().True(dbNextMsg.ParentID.Valid, "expected dual-written parent_id")
	s.Require().Equal(dbMsg.ID, dbNextMsg.ParentID.Int64, "expected parent_id to match first message id")

	s.Require().NoError(protojson.Unmarshal([]byte(dbNextMsg.Content.String()), &unmarshalled), "failed to unmarshal stored message content")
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

	var messageCount int
	err = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE app = $1`, appName).Scan(&messageCount)
	s.Require().NoError(err, "failed counting messages after first storeMessages call")
	s.Equal(3, messageCount, "expected 3 messages after initial storeMessages call")

	type storedMessage struct {
		id       int64
		sha256   []byte
		parent   []byte
		parentID sql.NullInt64
	}
	rows, err := s.DB.QueryContext(
		ctx,
		`SELECT id, sha256, parent_sha256, parent_id FROM messages WHERE app = $1 ORDER BY sent_at ASC`,
		appName,
	)
	s.Require().NoError(err, "failed querying stored message chain")
	s.T().Cleanup(func() { _ = rows.Close() })

	var chain []storedMessage
	for rows.Next() {
		var m storedMessage
		err := rows.Scan(&m.id, &m.sha256, &m.parent, &m.parentID)
		s.Require().NoError(err, "failed scanning stored message chain row")
		chain = append(chain, m)
	}
	s.Require().NoError(rows.Err(), "error while iterating stored message chain rows")
	s.Require().Len(chain, 3, "expected 3 chained messages")
	// Parent links should form msg1 -> msg2 -> msg3.
	s.Nil(chain[0].parent, "expected first message to have no parent")
	s.False(chain[0].parentID.Valid, "expected first message to have no parent id")
	s.True(bytes.Equal(chain[1].parent, chain[0].sha256), "expected second message parent to match first hash")
	s.True(chain[1].parentID.Valid, "expected second message parent_id to be populated")
	s.Equal(chain[0].id, chain[1].parentID.Int64, "expected second message parent_id to match first message id")
	s.True(bytes.Equal(chain[2].parent, chain[1].sha256), "expected third message parent to match second hash")
	s.True(chain[2].parentID.Valid, "expected third message parent_id to be populated")
	s.Equal(chain[1].id, chain[2].parentID.Int64, "expected third message parent_id to match second message id")

	var latestAfterCreate []byte
	var latestIDAfterCreate sql.NullInt64
	err = s.DB.QueryRowContext(
		ctx,
		`SELECT latest_message_sha256, latest_message_id FROM conversations WHERE app = $1`,
		appName,
	).Scan(&latestAfterCreate, &latestIDAfterCreate)
	s.Require().NoError(err, "failed reading conversation after creation")
	// The latest pointer should track the most recent message (the response).
	s.True(bytes.Equal(latestAfterCreate, chain[2].sha256), "expected conversation latest hash to be the response message hash")
	s.True(latestIDAfterCreate.Valid, "expected conversation latest_message_id to be populated")
	s.Equal(chain[2].id, latestIDAfterCreate.Int64, "expected latest_message_id to match response message id")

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

	err = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE app = $1`, appName).Scan(&messageCount)
	s.Require().NoError(err, "failed counting messages after second storeMessages call")
	s.Equal(4, messageCount, "expected only one new message after second storeMessages call")

	var latestAfterUpdate []byte
	var latestIDAfterUpdate sql.NullInt64
	err = s.DB.QueryRowContext(
		ctx,
		`SELECT latest_message_sha256, latest_message_id FROM conversations WHERE app = $1`,
		appName,
	).Scan(&latestAfterUpdate, &latestIDAfterUpdate)
	s.Require().NoError(err, "failed reading conversation after update")

	var msg4Hash []byte
	var msg4ID int64
	err = s.DB.QueryRowContext(
		ctx,
		`SELECT sha256, id FROM messages WHERE app = $1 AND sent_at = $2`,
		appName,
		msg4.GetTimestamp().AsTime(),
	).Scan(&msg4Hash, &msg4ID)
	s.Require().NoError(err, "failed reading newest response hash")
	// Conversation latest hash should now point at msg4.
	s.True(bytes.Equal(latestAfterUpdate, msg4Hash), "expected conversation latest hash to be updated to the newest response")
	s.True(latestIDAfterUpdate.Valid, "expected latest_message_id after update")
	s.Equal(msg4ID, latestIDAfterUpdate.Int64, "expected latest_message_id to track newest response")

	var convCount int
	err = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM conversations WHERE app = $1`, appName).Scan(&convCount)
	s.Require().NoError(err, "failed counting conversations for app")
	// Updates should not create duplicate conversation records for the same app.
	s.Equal(1, convCount, "expected a single conversation row per app")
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
		Sha256:       midHash,
		App:          "webapp-test",
		SentAt:       now.Add(1 * time.Second),
		Content:      types.JSON([]byte(`{"role":"assistant","content":"mid"}`)),
		ParentSha256: null.BytesFrom(rootHash),
		ParentID:     null.Int64From(root.ID),
	}
	s.Require().NoError(mid.Insert(ctx, s.DB, boil.Infer()))

	leaf := &models.Message{
		Sha256:       leafHash,
		App:          "webapp-test",
		SentAt:       now.Add(2 * time.Second),
		Content:      types.JSON([]byte(`{"role":"user","content":"leaf"}`)),
		ParentSha256: null.BytesFrom(midHash),
		ParentID:     null.Int64From(mid.ID),
	}
	s.Require().NoError(leaf.Insert(ctx, s.DB, boil.Infer()))

	// This message shares a parent with leaf but is not on the latest chain.
	side := &models.Message{
		Sha256:       sideHash,
		App:          "webapp-test",
		SentAt:       now.Add(3 * time.Second),
		Content:      types.JSON([]byte(`{"role":"assistant","content":"side"}`)),
		ParentSha256: null.BytesFrom(midHash),
		ParentID:     null.Int64From(mid.ID),
	}
	s.Require().NoError(side.Insert(ctx, s.DB, boil.Infer()))

	conv := &models.Conversation{
		App:                 "webapp-test",
		LatestMessageSha256: leafHash,
		LatestMessageID:     null.Int64From(leaf.ID),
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
