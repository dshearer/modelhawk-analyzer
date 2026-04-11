package webapp

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/types"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"github.com/dylan/modelhawk-analyzer/analyzer/policies"

	"github.com/dylan/modelhawk-analyzer/analyzer/testutils"
	"github.com/stretchr/testify/suite"
)

type dataTestSuite struct {
	testutils.DBSuite
}

func (s *dataTestSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.DB.Exec(`
		TRUNCATE TABLE
			conversation_rule_violation,
			message_rule_violation,
			frozen_policy,
			policies
		RESTART IDENTITY CASCADE
	`)
	s.Require().NoError(err)
}

func (s *dataTestSuite) newHandler() *DataHandler {
	h, err := NewDataHandler(s.DB, log.New(io.Discard, "", 0), nil)
	s.Require().NoError(err)
	return h
}

func (s *dataTestSuite) seedViolations() {
	ctx := s.T().Context()

	frozenA := &models.FrozenPolicy{
		PolicyName: "policy-a",
		Content:    types.JSON([]byte(`{"message_rules":[],"conversation_rules":[]}`)),
		Sha256:     []byte("frozen-sha-a"),
	}
	s.Require().NoError(frozenA.Insert(ctx, s.DB, boil.Whitelist(
		models.FrozenPolicyColumns.PolicyName,
		models.FrozenPolicyColumns.Content,
		models.FrozenPolicyColumns.Sha256,
	)))

	frozenB := &models.FrozenPolicy{
		PolicyName: "policy-b",
		Content:    types.JSON([]byte(`{"message_rules":[],"conversation_rules":[]}`)),
		Sha256:     []byte("frozen-sha-b"),
	}
	s.Require().NoError(frozenB.Insert(ctx, s.DB, boil.Whitelist(
		models.FrozenPolicyColumns.PolicyName,
		models.FrozenPolicyColumns.Content,
		models.FrozenPolicyColumns.Sha256,
	)))

	frozenNoViolations := &models.FrozenPolicy{
		PolicyName: "policy-no-violations",
		Content:    types.JSON([]byte(`{"message_rules":[],"conversation_rules":[]}`)),
		Sha256:     []byte("frozen-sha-empty"),
	}
	s.Require().NoError(frozenNoViolations.Insert(ctx, s.DB, boil.Whitelist(
		models.FrozenPolicyColumns.PolicyName,
		models.FrozenPolicyColumns.Content,
		models.FrozenPolicyColumns.Sha256,
	)))

	message1 := &models.Message{
		Sha256:  []byte("message-sha-1"),
		App:     "app-a",
		SentAt:  time.Now().UTC(),
		Content: types.JSON([]byte(`{"text":"hello 1"}`)),
	}
	s.Require().NoError(message1.Insert(ctx, s.DB, boil.Whitelist(
		models.MessageColumns.Sha256,
		models.MessageColumns.App,
		models.MessageColumns.SentAt,
		models.MessageColumns.Content,
	)))

	message2 := &models.Message{
		Sha256:  []byte("message-sha-2"),
		App:     "app-b",
		SentAt:  time.Now().UTC(),
		Content: types.JSON([]byte(`{"text":"hello 2"}`)),
	}
	s.Require().NoError(message2.Insert(ctx, s.DB, boil.Whitelist(
		models.MessageColumns.Sha256,
		models.MessageColumns.App,
		models.MessageColumns.SentAt,
		models.MessageColumns.Content,
	)))

	conversation := &models.Conversation{
		App:                 "conv-app",
		LatestMessageSha256: message1.Sha256,
		LatestMessageID:     null.Int64From(message1.ID),
	}
	s.Require().NoError(conversation.Insert(ctx, s.DB, boil.Whitelist(
		models.ConversationColumns.App,
		models.ConversationColumns.LatestMessageSha256,
		models.ConversationColumns.LatestMessageID,
	)))

	messageViolationA := &models.MessageRuleViolation{
		FrozenPolicyID: frozenA.ID,
		RuleIndex:      1,
		MessageSha256:  message1.Sha256,
		MessageID:      null.Int64From(message1.ID),
		Description:    "message violation a",
	}
	s.Require().NoError(messageViolationA.Insert(ctx, s.DB, boil.Whitelist(
		models.MessageRuleViolationColumns.FrozenPolicyID,
		models.MessageRuleViolationColumns.RuleIndex,
		models.MessageRuleViolationColumns.MessageSha256,
		models.MessageRuleViolationColumns.MessageID,
		models.MessageRuleViolationColumns.Description,
	)))

	messageViolationB := &models.MessageRuleViolation{
		FrozenPolicyID: frozenB.ID,
		RuleIndex:      2,
		MessageSha256:  message2.Sha256,
		MessageID:      null.Int64From(message2.ID),
		Description:    "message violation b",
	}
	s.Require().NoError(messageViolationB.Insert(ctx, s.DB, boil.Whitelist(
		models.MessageRuleViolationColumns.FrozenPolicyID,
		models.MessageRuleViolationColumns.RuleIndex,
		models.MessageRuleViolationColumns.MessageSha256,
		models.MessageRuleViolationColumns.MessageID,
		models.MessageRuleViolationColumns.Description,
	)))

	conversationViolation := &models.ConversationRuleViolation{
		FrozenPolicyID: frozenA.ID,
		RuleIndex:      1,
		ConversationID: conversation.ID,
		Description:    "conversation violation a",
	}
	s.Require().NoError(conversationViolation.Insert(ctx, s.DB, boil.Whitelist(
		models.ConversationRuleViolationColumns.FrozenPolicyID,
		models.ConversationRuleViolationColumns.RuleIndex,
		models.ConversationRuleViolationColumns.ConversationID,
		models.ConversationRuleViolationColumns.Description,
	)))
}

func (s *dataTestSuite) TestListViolations_FiltersByTypePolicyAndRuleIndex() {
	s.seedViolations()
	h := s.newHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/violations?type=message&policy_name=policy-a&rule_index=1", nil)
	rr := httptest.NewRecorder()

	h.ListViolations(rr, req)

	s.Equal(http.StatusOK, rr.Code)
	var payload struct {
		Items []policies.ViolationListItem `json:"items"`
		Total int64                        `json:"total"`
	}
	s.Require().NoError(json.NewDecoder(rr.Body).Decode(&payload))
	s.Require().Len(payload.Items, 1)
	s.EqualValues(1, payload.Total)
	s.Equal("message", payload.Items[0].Type)
	s.Equal("policy-a", payload.Items[0].PolicyName)
	s.Equal(1, payload.Items[0].RuleIndex)
}

func (s *dataTestSuite) TestListViolations_MultiPolicyFilter() {
	s.seedViolations()
	h := s.newHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/violations?policy_name=policy-a&policy_name=policy-b", nil)
	rr := httptest.NewRecorder()

	h.ListViolations(rr, req)

	s.Equal(http.StatusOK, rr.Code)
	var payload struct {
		Items []policies.ViolationListItem `json:"items"`
		Total int64                        `json:"total"`
	}
	s.Require().NoError(json.NewDecoder(rr.Body).Decode(&payload))
	s.EqualValues(3, payload.Total)
	s.Len(payload.Items, 3)
}

func (s *dataTestSuite) TestListViolations_InvalidType() {
	h := s.newHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/violations?type=oops", nil)
	rr := httptest.NewRecorder()

	h.ListViolations(rr, req)

	s.Equal(http.StatusBadRequest, rr.Code)
}

func (s *dataTestSuite) TestListViolations_InvalidRuleIndex() {
	h := s.newHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/violations?rule_index=abc", nil)
	rr := httptest.NewRecorder()

	h.ListViolations(rr, req)

	s.Equal(http.StatusBadRequest, rr.Code)
}

func (s *dataTestSuite) TestListViolationPolicyNames_OnlyWithViolations() {
	s.seedViolations()
	h := s.newHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/violation-policy-names", nil)
	rr := httptest.NewRecorder()

	h.ListViolationPolicyNames(rr, req)

	s.Equal(http.StatusOK, rr.Code)
	var names []string
	s.Require().NoError(json.NewDecoder(rr.Body).Decode(&names))
	s.Equal([]string{"policy-a", "policy-b"}, names)
}

func TestDataHandler(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping database-backed test in short mode")
	}
	suite.Run(t, new(dataTestSuite))
}
