package policies

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"testing"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/types"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"github.com/dylan/modelhawk-analyzer/analyzer/testutils"
	"github.com/stretchr/testify/suite"
)

type serviceTestSuite struct {
	testutils.DBSuite
	service *Service
}

func TestPolicyService(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping database-backed test in short mode")
	}
	suite.Run(t, new(serviceTestSuite))
}

func (s *serviceTestSuite) SetupSuite() {
	s.DBSuite.SetupSuite()
	s.service = NewService(log.New(io.Discard, "", 0), s.DB)
}

func (s *serviceTestSuite) TestFreezePolicy_InsertsAndReturnsFrozenRow() {
	ctx := s.T().Context()

	content := Content{
		MessageRules:      []Rule{{Description: "No secrets"}},
		ConversationRules: []Rule{{Description: "No abuse"}},
	}

	policy, err := s.service.Create(ctx, "policy-freeze-insert", content)
	s.Require().NoError(err)

	frozen, err := s.service.FreezePolicy(ctx, policy.ID)
	s.Require().NoError(err)
	s.Require().NotNil(frozen)
	s.Equal("policy-freeze-insert", frozen.PolicyName)

	var frozenContent Content
	err = json.Unmarshal(frozen.Content, &frozenContent)
	s.Require().NoError(err)
	s.Equal(content, frozenContent)

	expectedHash, err := hashPolicy(policy.ID, content)
	s.Require().NoError(err)
	s.Equal(expectedHash, frozen.Sha256)

	count, err := models.FrozenPolicies(models.FrozenPolicyWhere.Sha256.EQ(expectedHash)).Count(ctx, s.DB)
	s.Require().NoError(err)
	s.EqualValues(1, count)
}

func (s *serviceTestSuite) TestFreezePolicy_SecondCallReturnsExistingFrozenRow() {
	ctx := s.T().Context()

	content := Content{
		MessageRules:      []Rule{{Description: "No PII"}},
		ConversationRules: []Rule{{Description: "Stay on topic"}},
	}

	policy, err := s.service.Create(ctx, "policy-freeze-duplicate", content)
	s.Require().NoError(err)

	firstFrozen, err := s.service.FreezePolicy(ctx, policy.ID)
	s.Require().NoError(err)
	s.Require().NotNil(firstFrozen)

	secondFrozen, err := s.service.FreezePolicy(ctx, policy.ID)
	s.Require().NoError(err)
	s.Require().NotNil(secondFrozen)

	s.Equal(firstFrozen.ID, secondFrozen.ID)
	s.Equal(firstFrozen.Sha256, secondFrozen.Sha256)

	hash, err := hashPolicy(policy.ID, content)
	s.Require().NoError(err)
	count, err := models.FrozenPolicies(models.FrozenPolicyWhere.Sha256.EQ(hash)).Count(ctx, s.DB)
	s.Require().NoError(err)
	s.EqualValues(1, count)
}

func (s *serviceTestSuite) makeFixtureRows() (*models.FrozenPolicy, *models.Message, *models.Conversation) {
	s.T().Helper()
	ctx := s.T().Context()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	frozen := &models.FrozenPolicy{
		PolicyName: "fixture-policy",
		Content:    types.JSON([]byte(`{"message_rules":[],"conversation_rules":[]}`)),
		Sha256:     []byte("fixture-frozen-sha-" + suffix),
	}
	s.Require().NoError(frozen.Insert(ctx, s.DB, boil.Whitelist(
		models.FrozenPolicyColumns.PolicyName,
		models.FrozenPolicyColumns.Content,
		models.FrozenPolicyColumns.Sha256,
	)))

	message := &models.Message{
		Sha256:  []byte("fixture-message-sha-" + suffix),
		App:     "fixture-app",
		SentAt:  time.Now().UTC(),
		Content: types.JSON([]byte(`{"role":"user","text":"hello"}`)),
	}
	s.Require().NoError(message.Insert(ctx, s.DB, boil.Whitelist(
		models.MessageColumns.Sha256,
		models.MessageColumns.App,
		models.MessageColumns.SentAt,
		models.MessageColumns.Content,
	)))
	s.Require().NotZero(message.ID, "expected DB-assigned message id in fixtures")

	conversation := &models.Conversation{
		App:                 "fixture-conv-app",
		LatestMessageSha256: message.Sha256,
		LatestMessageID:     null.Int64From(message.ID),
	}
	s.Require().NoError(conversation.Insert(ctx, s.DB, boil.Whitelist(
		models.ConversationColumns.App,
		models.ConversationColumns.LatestMessageSha256,
		models.ConversationColumns.LatestMessageID,
	)))

	return frozen, message, conversation
}

func (s *serviceTestSuite) TestMessageRuleViolationCRUD() {
	ctx := s.T().Context()
	frozen, message, _ := s.makeFixtureRows()

	created, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, 2, message.Sha256, "message violation")
	s.Require().NoError(err)
	s.Require().NotNil(created)
	s.Equal(frozen.ID, created.FrozenPolicyID)
	s.Equal(2, created.RuleIndex)
	s.Equal(message.Sha256, created.MessageSha256)
	s.Equal("message violation", created.Description)
	s.True(created.MessageID.Valid, "expected dual-written message_id on create")
	s.Equal(message.ID, created.MessageID.Int64, "expected message_id to match messages.id")

	fetched, err := s.service.GetMessageRuleViolation(ctx, created.ID)
	s.Require().NoError(err)
	s.Equal(created.ID, fetched.ID)
	s.True(fetched.MessageID.Valid, "expected persisted message_id")
	s.Equal(message.ID, fetched.MessageID.Int64)

	updated, err := s.service.UpdateMessageRuleViolation(ctx, created.ID, frozen.ID, 3, message.Sha256, "updated message violation")
	s.Require().NoError(err)
	s.Equal(3, updated.RuleIndex)
	s.Equal("updated message violation", updated.Description)
	s.True(updated.MessageID.Valid, "expected dual-written message_id on update")
	s.Equal(message.ID, updated.MessageID.Int64)

	err = s.service.DeleteMessageRuleViolation(ctx, created.ID)
	s.Require().NoError(err)

	_, err = s.service.GetMessageRuleViolation(ctx, created.ID)
	s.Require().Error(err)

	err = s.service.DeleteMessageRuleViolation(ctx, created.ID)
	s.Require().ErrorIs(err, sql.ErrNoRows)
}

func (s *serviceTestSuite) TestConversationRuleViolationCRUD() {
	ctx := s.T().Context()
	frozen, _, conversation := s.makeFixtureRows()

	created, err := s.service.CreateConversationRuleViolation(ctx, frozen.ID, 5, conversation.ID, "conversation violation")
	s.Require().NoError(err)
	s.Require().NotNil(created)
	s.Equal(frozen.ID, created.FrozenPolicyID)
	s.Equal(5, created.RuleIndex)
	s.Equal(conversation.ID, created.ConversationID)
	s.Equal("conversation violation", created.Description)

	fetched, err := s.service.GetConversationRuleViolation(ctx, created.ID)
	s.Require().NoError(err)
	s.Equal(created.ID, fetched.ID)

	updated, err := s.service.UpdateConversationRuleViolation(ctx, created.ID, frozen.ID, 6, conversation.ID, "updated conversation violation")
	s.Require().NoError(err)
	s.Equal(6, updated.RuleIndex)
	s.Equal("updated conversation violation", updated.Description)

	err = s.service.DeleteConversationRuleViolation(ctx, created.ID)
	s.Require().NoError(err)

	_, err = s.service.GetConversationRuleViolation(ctx, created.ID)
	s.Require().Error(err)

	err = s.service.DeleteConversationRuleViolation(ctx, created.ID)
	s.Require().ErrorIs(err, sql.ErrNoRows)
}
