package convs

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io"
	"log"
	"testing"
	"time"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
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

func (s *serviceTestSuite) insertMessageRow(app string, ts time.Time) {
	s.T().Helper()
	ctx := s.T().Context()

	timestamp := ts.UTC().Format(time.RFC3339Nano)
	content := types.JSON([]byte(fmt.Sprintf(`{"timestamp":%q}`, timestamp)))
	hash := sha256.Sum256([]byte(app + "|" + timestamp))

	m := &models.Message{
		App:           app,
		Content:       content,
		ContentSha256: hash[:],
	}
	s.Require().NoError(m.Insert(ctx, s.DB, boil.Whitelist(
		models.MessageColumns.App,
		models.MessageColumns.Content,
		models.MessageColumns.ContentSha256,
	)))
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
	s.Require().Len(firstStored.ContentSha256, sha256.Size, "expected SHA-256 hash length")
	s.Require().NotZero(firstStored.ID, "expected DB-assigned message id")
	s.Require().Equal(appName, firstStored.App)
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
	s.Require().True(bytes.Equal(firstStored.ContentSha256, secondStored.ContentSha256), "expected duplicate hash %x, got %x", firstStored.ContentSha256, secondStored.ContentSha256)
	count, err := models.Messages(models.MessageWhere.ContentSha256.EQ(firstStored.ContentSha256)).Count(s.T().Context(), s.DB)
	s.Require().NoError(err, "failed counting stored duplicates")
	s.Require().Equal(int64(1), count, "expected exactly 1 row for hash %x", firstStored.ContentSha256)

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

	// First call should create a 3-message chain and create a conversation row.
	_, err := s.service.StoreMessages(ctx, app.GetValue(), []*pb.Message{msg1, msg2}, msg3)
	s.Require().NoError(err, "storeMessages initial call failed")

	chain, err := models.Messages(models.MessageWhere.App.EQ(appName), qm.OrderBy(models.MessageColumns.CreatedAt+" ASC")).All(ctx, s.DB)
	s.Require().NoError(err, "failed querying stored message chain with boilerplate")
	s.Require().NotEmpty(chain, "expected stored message chain results")

	s.Require().Len(chain, 3, "expected 3 chained messages")
	// Parent links should form msg1 -> msg2 -> msg3.
	s.False(chain[0].ParentID.Valid, "expected first message to have no parent")
	s.Equal(chain[0].ID, chain[1].ParentID.Int, "expected second message parent_id to match first message id")
	s.True(chain[1].ParentID.Valid, "expected second message parent_id to be populated")
	s.Equal(chain[1].ID, chain[2].ParentID.Int, "expected third message parent_id to match second message id")
	s.True(chain[2].ParentID.Valid, "expected third message parent_id to be populated")
	s.Equal(chain[1].ID, chain[2].ParentID.Int, "expected third message parent_id to match second message id")

	msg4 := &pb.Message{
		Msg:       &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(base.Add(3 * time.Second)),
	}

	// Second call replays prior context and appends one new response message.
	_, err = s.service.StoreMessages(ctx, app.GetValue(), []*pb.Message{msg1, msg2, msg3}, msg4)
	s.Require().NoError(err, "storeMessages update call failed")

	messageCount, err := models.Messages(models.MessageWhere.App.EQ(appName)).Count(ctx, s.DB)
	s.Require().NoError(err, "failed counting messages after second storeMessages call")
	s.Equal(int64(4), messageCount, "expected only one new message after second storeMessages call")
}

func (s *serviceTestSuite) TestList_IncludesNewConversationsAndSortsByLastMessageSentAt() {
	ctx := s.T().Context()
	beforeTotal, err := models.Conversations().Count(ctx, s.DB)
	s.Require().NoError(err)

	base := time.Now().UTC().Truncate(time.Microsecond)
	apps := []struct {
		name string
		ts   time.Time
	}{
		{name: "list-order-a", ts: base.Add(10 * time.Second)},
		{name: "list-order-b", ts: base.Add(20 * time.Second)},
		{name: "list-order-c", ts: base.Add(30 * time.Second)},
	}

	for _, app := range apps {
		s.insertMessageRow(app.name, app.ts)
	}

	items, total, err := s.service.List(ctx, 1, 1000)
	s.Require().NoError(err)
	s.Equal(beforeTotal+int64(len(apps)), total)

	indices := map[string]int{}
	for i, c := range items {
		if c.App.Valid {
			indices[c.App.String] = i
		}
	}

	for _, app := range apps {
		_, ok := indices[app.name]
		s.True(ok, "expected app %s in list results", app.name)
	}

	s.Less(indices[apps[2].name], indices[apps[1].name], "expected descending order by last_message_sent_at")
	s.Less(indices[apps[1].name], indices[apps[0].name], "expected descending order by last_message_sent_at")
}

func (s *serviceTestSuite) TestList_PaginationHasStableTotalAndNoOverlapBetweenPages() {
	ctx := s.T().Context()

	base := time.Now().UTC().Truncate(time.Microsecond)
	for i := 0; i < 4; i++ {
		appName := fmt.Sprintf("list-page-app-%d", i)
		s.insertMessageRow(appName, base.Add(time.Duration(i)*time.Second))
	}

	page1, total1, err := s.service.List(ctx, 1, 2)
	s.Require().NoError(err)
	s.Len(page1, 2)

	page2, total2, err := s.service.List(ctx, 2, 2)
	s.Require().NoError(err)
	s.Len(page2, 2)

	s.Equal(total1, total2, "expected stable total across pages")

	seen := map[string]struct{}{}
	for _, c := range page1 {
		if c.App.Valid {
			seen[c.App.String] = struct{}{}
		}
	}
	for _, c := range page2 {
		if !c.App.Valid {
			continue
		}
		_, dup := seen[c.App.String]
		s.False(dup, "app %s appeared on both pages", c.App.String)
	}
}

func (s *serviceTestSuite) TestGetLeaves_ReturnsOnlyLeafMessagesForApp() {
	ctx := s.T().Context()
	base := time.Now().UTC().Truncate(time.Microsecond)

	// Build two separate branches for app1 that share the first message:
	// msg1 <- msg2 <- msg3 and msg1 <- msg4 <- msg5.
	// StoreMessages returns newest-first, so index 0 is the leaf for each branch.
	app1 := "leaves-app-1"
	msg1 := &pb.Message{Msg: &pb.Message_User{User: &pb.UserMessage{}}, Timestamp: timestamppb.New(base)}
	msg2 := &pb.Message{Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}}, Timestamp: timestamppb.New(base.Add(1 * time.Second))}
	msg3 := &pb.Message{Msg: &pb.Message_User{User: &pb.UserMessage{}}, Timestamp: timestamppb.New(base.Add(2 * time.Second))}
	storedApp1ChainA, err := s.service.StoreMessages(ctx, app1, []*pb.Message{msg1, msg2}, msg3)
	s.Require().NoError(err)

	msg4 := &pb.Message{Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}}, Timestamp: timestamppb.New(base.Add(3 * time.Second))}
	msg5 := &pb.Message{Msg: &pb.Message_User{User: &pb.UserMessage{}}, Timestamp: timestamppb.New(base.Add(4 * time.Second))}
	storedApp1ChainB, err := s.service.StoreMessages(ctx, app1, []*pb.Message{msg1, msg4}, msg5)
	s.Require().NoError(err)

	// Add a separate app to confirm GetLeaves is scoped by app.
	app2 := "leaves-app-2"
	msgA := &pb.Message{Msg: &pb.Message_User{User: &pb.UserMessage{}}, Timestamp: timestamppb.New(base.Add(10 * time.Second))}
	msgB := &pb.Message{Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}}, Timestamp: timestamppb.New(base.Add(11 * time.Second))}
	storedApp2Chain, err := s.service.StoreMessages(ctx, app2, []*pb.Message{msgA}, msgB)
	s.Require().NoError(err)

	// Act: query leaves for app1.
	leaves, err := s.service.GetLeaves(ctx, app1)
	s.Require().NoError(err)
	s.Require().Len(leaves, 2, "expected two leaf messages for app1")

	// Collect IDs for order-independent assertions.
	returnedIDs := map[int]struct{}{}
	for _, m := range leaves {
		returnedIDs[m.ID] = struct{}{}
		s.Equal(app1, m.App)
	}

	// Verify both app1 branch tips are returned.
	app1LeafA := storedApp1ChainA[0]
	app1LeafB := storedApp1ChainB[0]
	_, hasLeafA := returnedIDs[app1LeafA.ID]
	_, hasLeafB := returnedIDs[app1LeafB.ID]
	s.True(hasLeafA, "expected chain A leaf in GetLeaves result")
	s.True(hasLeafB, "expected chain B leaf in GetLeaves result")

	// Verify app1 internal nodes are excluded.
	for _, nonLeaf := range []*models.Message{storedApp1ChainA[1], storedApp1ChainA[2], storedApp1ChainB[1]} {
		_, found := returnedIDs[nonLeaf.ID]
		s.False(found, "did not expect non-leaf message %d in GetLeaves result", nonLeaf.ID)
	}

	// Verify app2 messages never leak into app1 results.
	for _, app2Msg := range storedApp2Chain {
		_, found := returnedIDs[app2Msg.ID]
		s.False(found, "did not expect other app message %d in GetLeaves result", app2Msg.ID)
	}
}

func (s *serviceTestSuite) TestGetLeaves_EmptyForUnknownApp() {
	// Unknown apps should return an empty result, not ErrNoRows.
	leaves, err := s.service.GetLeaves(s.T().Context(), "unknown-app")
	s.Require().NoError(err)
	s.Empty(leaves)
}

func (s *serviceTestSuite) TestGetSession_ReturnsLeafToRootChain() {
	ctx := s.T().Context()
	base := time.Now().UTC().Truncate(time.Microsecond)

	// Build one 3-message chain for app1.
	app1 := "session-app-1"
	msg1 := &pb.Message{Msg: &pb.Message_User{User: &pb.UserMessage{}}, Timestamp: timestamppb.New(base)}
	msg2 := &pb.Message{Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}}, Timestamp: timestamppb.New(base.Add(1 * time.Second))}
	msg3 := &pb.Message{Msg: &pb.Message_User{User: &pb.UserMessage{}}, Timestamp: timestamppb.New(base.Add(2 * time.Second))}
	storedApp1Chain, err := s.service.StoreMessages(ctx, app1, []*pb.Message{msg1, msg2}, msg3)
	s.Require().NoError(err)

	// Add another app chain to verify GetSession only follows ancestors of the requested leaf.
	app2 := "session-app-2"
	msgA := &pb.Message{Msg: &pb.Message_User{User: &pb.UserMessage{}}, Timestamp: timestamppb.New(base.Add(10 * time.Second))}
	msgB := &pb.Message{Msg: &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}}, Timestamp: timestamppb.New(base.Add(11 * time.Second))}
	storedApp2Chain, err := s.service.StoreMessages(ctx, app2, []*pb.Message{msgA}, msgB)
	s.Require().NoError(err)

	// StoreMessages returns leaf-first, so index 0 is the leaf id for chain lookup.
	leafID := storedApp1Chain[0].ID
	session, err := s.service.GetSession(ctx, leafID)
	s.Require().NoError(err)
	s.Require().Len(session, 3, "expected 3 messages in session chain")

	returnedIDs := map[int]struct{}{}
	for _, m := range session {
		returnedIDs[m.ID] = struct{}{}
		s.Equal(app1, m.App)
	}

	for _, expected := range storedApp1Chain {
		_, ok := returnedIDs[expected.ID]
		s.True(ok, "expected app1 chain message %d in session result", expected.ID)
	}

	for _, other := range storedApp2Chain {
		_, ok := returnedIDs[other.ID]
		s.False(ok, "did not expect app2 message %d in session result", other.ID)
	}
}

func (s *serviceTestSuite) TestGetSession_NotFound() {
	session, err := s.service.GetSession(s.T().Context(), 999999999)
	s.Require().Error(err)
	s.ErrorIs(err, sql.ErrNoRows)
	s.Nil(session)
}

func (s *serviceTestSuite) TestGetFullConversation_ReturnsAllMessagesForAppWithoutDuplicates() {
	/*
		Set up
	*/
	ctx := s.T().Context()
	now := time.Now().UTC().Truncate(time.Microsecond)

	base := time.Now().UTC().Truncate(time.Microsecond)

	// store app-1: msg3 -> msg2 -> msg1
	app1Name := "app-1"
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
	storedMsgs_app1_3_2_1, err := s.service.StoreMessages(ctx, app1Name, []*pb.Message{msg1, msg2}, msg3)
	s.Require().NoError(err, "failed to store messages for app-1")

	// store app-1: msg5 -> msg4 -> msg1
	msg4 := &pb.Message{
		Msg:       &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(base.Add(3 * time.Second)),
	}
	msg5 := &pb.Message{
		Msg:       &pb.Message_User{User: &pb.UserMessage{}},
		Timestamp: timestamppb.New(base.Add(4 * time.Second)),
	}
	storedMsgs_app1_5_4_1, err := s.service.StoreMessages(ctx, app1Name, []*pb.Message{msg1, msg4}, msg5)
	s.Require().NoError(err, "failed to store messages for app-1 second chain")

	// store app-2: msgB -> msgA
	app2Name := "app-2"
	msgA := &pb.Message{
		Msg:       &pb.Message_User{User: &pb.UserMessage{}},
		Timestamp: timestamppb.New(now),
	}
	msgB := &pb.Message{
		Msg:       &pb.Message_Assistant{Assistant: &pb.AssistantMessage{}},
		Timestamp: timestamppb.New(now.Add(1 * time.Second)),
	}
	storedMsgs_app2_B_A, err := s.service.StoreMessages(ctx, app2Name, []*pb.Message{msgA}, msgB)
	s.Require().NoError(err, "failed to store messages for app-2")

	/*
		Call
	*/
	messages, err := s.service.GetFullConversation(ctx, app1Name)
	s.Require().NoError(err, "failed to get full conversation for app-1")

	/*
		Test
	*/
	s.Require().Len(messages, 5, "expected five unique messages for app-1")

	returnedIDs := map[int]struct{}{}
	for _, message := range messages {
		returnedIDs[message.ID] = struct{}{}
		s.Equal(app1Name, message.App, "expected only app-1 messages")
	}

	s.Len(returnedIDs, 5, "expected no duplicate messages in app-1 conversation detail")

	for _, message := range storedMsgs_app1_3_2_1 {
		_, ok := returnedIDs[message.ID]
		s.True(ok, "expected app-1 chain 3-2-1 message %d in results", message.ID)
	}
	for _, message := range storedMsgs_app1_5_4_1 {
		_, ok := returnedIDs[message.ID]
		s.True(ok, "expected app-1 chain 5-4-1 message %d in results", message.ID)
	}
	for _, message := range storedMsgs_app2_B_A {
		_, ok := returnedIDs[message.ID]
		s.False(ok, "did not expect app-2 message %d in app-1 results", message.ID)
	}
}

func (s *serviceTestSuite) TestGetFullConversation_NotFound() {
	messages, err := s.service.GetFullConversation(s.T().Context(), "nonexistent-app-xyz")
	s.Require().Error(err)
	s.ErrorIs(err, sql.ErrNoRows)
	s.Nil(messages)
}
