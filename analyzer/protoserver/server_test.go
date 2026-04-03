package protoserver

import (
	"bytes"
	"io"
	"log"
	"testing"
	"time"

	pb "github.com/dshearer/modelhawk/gen/go/v0"
	"github.com/dylan/modelhawk-analyzer/analyzer/testutils"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type protoserverTestSuite struct {
	testutils.DBSuite
}

func TestProtoserver(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping database-backed test in short mode")
	}
	suite.Run(t, new(protoserverTestSuite))
}

func (s *protoserverTestSuite) TestStoreMessage() {
	/*
		Set up
	*/
	srv := NewServer(log.New(io.Discard, "", 0), s.DB)
	appName := "unit-test-app"
	app := &pb.Application{Value: &appName}
	msgTime := time.Now().UTC().Truncate(time.Microsecond)

	/*
		Call - insert first message
	*/
	msg := &pb.Message{
		Msg:       &pb.Message_User{User: &pb.UserMessage{}},
		Timestamp: timestamppb.New(msgTime),
	}
	firstHash, err := srv.storeMessage(s.T().Context(), app, msg, nil)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage first insert failed")
	s.Require().Len(firstHash, 32, "expected SHA-256 hash length")

	var (
		storedApp string
		storedAt  time.Time
		parentRaw []byte
	)
	err = s.DB.QueryRowContext(
		s.T().Context(),
		`SELECT app, sent_at, parent_sha256 FROM messages WHERE sha256 = $1`,
		firstHash,
	).Scan(&storedApp, &storedAt, &parentRaw)
	s.Require().NoError(err, "failed to fetch stored message")
	s.Equal(appName, storedApp)
	s.True(storedAt.UTC().Equal(msgTime), "expected sent_at %v, got %v", msgTime, storedAt.UTC())
	s.Nil(parentRaw, "expected no parent hash for first message")

	/*
		Call - insert duplicate message
	*/
	secondInsertHash, err := srv.storeMessage(s.T().Context(), app, msg, nil)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage duplicate insert failed")
	s.True(bytes.Equal(firstHash, secondInsertHash), "expected duplicate hash %x, got %x", firstHash, secondInsertHash)
	var count int
	err = s.DB.QueryRowContext(s.T().Context(), `SELECT COUNT(*) FROM messages WHERE sha256 = $1`, firstHash).Scan(&count)
	s.Require().NoError(err, "failed counting stored duplicates")
	s.Equal(1, count, "expected exactly 1 row for hash %x", firstHash)

	/*
		Call - insert child message
	*/
	nextMsg := &pb.Message{
		Msg:       &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(msgTime.Add(1 * time.Second)),
	}
	secondHash, err := srv.storeMessage(s.T().Context(), app, nextMsg, firstHash)

	/*
		Test
	*/
	s.Require().NoError(err, "storeMessage chained insert failed")
	var storedParent []byte
	err = s.DB.QueryRowContext(s.T().Context(), `SELECT parent_sha256 FROM messages WHERE sha256 = $1`, secondHash).Scan(&storedParent)
	s.Require().NoError(err, "failed to fetch chained message parent")
	s.True(bytes.Equal(storedParent, firstHash), "expected parent hash %x, got %x", firstHash, storedParent)
}

func (s *protoserverTestSuite) TestStoreMessages() {
	// Build a deterministic, ordered sequence of messages for one app.
	ctx := s.T().Context()
	srv := NewServer(log.New(io.Discard, "", 0), s.DB)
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
	err := srv.storeMessages(ctx, req1)
	s.Require().NoError(err, "storeMessages initial call failed")

	var messageCount int
	err = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE app = $1`, appName).Scan(&messageCount)
	s.Require().NoError(err, "failed counting messages after first storeMessages call")
	s.Equal(3, messageCount, "expected 3 messages after initial storeMessages call")

	type storedMessage struct {
		sha256 []byte
		parent []byte
	}
	rows, err := s.DB.QueryContext(
		ctx,
		`SELECT sha256, parent_sha256 FROM messages WHERE app = $1 ORDER BY sent_at ASC`,
		appName,
	)
	s.Require().NoError(err, "failed querying stored message chain")
	s.T().Cleanup(func() { _ = rows.Close() })

	var chain []storedMessage
	for rows.Next() {
		var m storedMessage
		err := rows.Scan(&m.sha256, &m.parent)
		s.Require().NoError(err, "failed scanning stored message chain row")
		chain = append(chain, m)
	}
	s.Require().NoError(rows.Err(), "error while iterating stored message chain rows")
	s.Require().Len(chain, 3, "expected 3 chained messages")
	// Parent links should form msg1 -> msg2 -> msg3.
	s.Nil(chain[0].parent, "expected first message to have no parent")
	s.True(bytes.Equal(chain[1].parent, chain[0].sha256), "expected second message parent to match first hash")
	s.True(bytes.Equal(chain[2].parent, chain[1].sha256), "expected third message parent to match second hash")

	var latestAfterCreate []byte
	err = s.DB.QueryRowContext(
		ctx,
		`SELECT latest_message_sha256 FROM conversations WHERE app = $1`,
		appName,
	).Scan(&latestAfterCreate)
	s.Require().NoError(err, "failed reading conversation after creation")
	// The latest pointer should track the most recent message (the response).
	s.True(bytes.Equal(latestAfterCreate, chain[2].sha256), "expected conversation latest hash to be the response message hash")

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
	err = srv.storeMessages(ctx, req2)
	s.Require().NoError(err, "storeMessages update call failed")

	err = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE app = $1`, appName).Scan(&messageCount)
	s.Require().NoError(err, "failed counting messages after second storeMessages call")
	s.Equal(4, messageCount, "expected only one new message after second storeMessages call")

	var latestAfterUpdate []byte
	err = s.DB.QueryRowContext(
		ctx,
		`SELECT latest_message_sha256 FROM conversations WHERE app = $1`,
		appName,
	).Scan(&latestAfterUpdate)
	s.Require().NoError(err, "failed reading conversation after update")

	var msg4Hash []byte
	err = s.DB.QueryRowContext(
		ctx,
		`SELECT sha256 FROM messages WHERE app = $1 AND sent_at = $2`,
		appName,
		msg4.GetTimestamp().AsTime(),
	).Scan(&msg4Hash)
	s.Require().NoError(err, "failed reading newest response hash")
	// Conversation latest hash should now point at msg4.
	s.True(bytes.Equal(latestAfterUpdate, msg4Hash), "expected conversation latest hash to be updated to the newest response")

	var convCount int
	err = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM conversations WHERE app = $1`, appName).Scan(&convCount)
	s.Require().NoError(err, "failed counting conversations for app")
	// Updates should not create duplicate conversation records for the same app.
	s.Equal(1, convCount, "expected a single conversation row per app")
}
