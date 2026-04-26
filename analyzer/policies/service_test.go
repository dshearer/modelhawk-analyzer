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
		App:           "fixture-app",
		Content:       types.JSON([]byte(`{"role":"user","text":"hello"}`)),
		ContentSha256: []byte("fixture-message-sha-" + suffix),
	}
	s.Require().NoError(message.Insert(ctx, s.DB, boil.Whitelist(
		models.MessageColumns.App,
		models.MessageColumns.Content,
		models.MessageColumns.ContentSha256,
	)))
	s.Require().NotZero(message.ID, "expected DB-assigned message id in fixtures")

	conversation, err := models.Conversations(models.ConversationWhere.App.EQ(null.StringFrom(message.App))).One(ctx, s.DB)
	s.Require().NoError(err)

	return frozen, message, conversation
}

func (s *serviceTestSuite) TestMessageRuleViolationCRUD() {
	ctx := s.T().Context()
	frozen, message, _ := s.makeFixtureRows()

	created, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, 2, message.ID, "message violation")
	s.Require().NoError(err)
	s.Require().NotNil(created)
	s.Equal(frozen.ID, created.FrozenPolicyID)
	s.Equal(2, created.RuleIndex)
	s.Equal(message.ID, created.MessageID)
	s.Equal("message violation", created.Description)

	fetched, err := s.service.GetMessageRuleViolation(ctx, created.ID)
	s.Require().NoError(err)
	s.Equal(created.ID, fetched.ID)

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

	created, err := s.service.CreateConversationRuleViolation(ctx, frozen.ID, 5, conversation.App.String, "conversation violation")
	s.Require().NoError(err)
	s.Require().NotNil(created)
	s.Equal(frozen.ID, created.FrozenPolicyID)
	s.Equal(5, created.RuleIndex)
	s.Equal(conversation.App.String, created.ConversationApp)
	s.Equal("conversation violation", created.Description)

	fetched, err := s.service.GetConversationRuleViolation(ctx, created.ID)
	s.Require().NoError(err)
	s.Equal(created.ID, fetched.ID)

	err = s.service.DeleteConversationRuleViolation(ctx, created.ID)
	s.Require().NoError(err)

	_, err = s.service.GetConversationRuleViolation(ctx, created.ID)
	s.Require().Error(err)

	err = s.service.DeleteConversationRuleViolation(ctx, created.ID)
	s.Require().ErrorIs(err, sql.ErrNoRows)
}

func (s *serviceTestSuite) TestListViolations_ReturnsBothTypes() {
	ctx := s.T().Context()
	frozen, message, conversation := s.makeFixtureRows()

	mv, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, 0, message.ID, "msg violation")
	s.Require().NoError(err)
	defer s.service.DeleteMessageRuleViolation(ctx, mv.ID)

	cv, err := s.service.CreateConversationRuleViolation(ctx, frozen.ID, 1, conversation.App.String, "conv violation")
	s.Require().NoError(err)
	defer s.service.DeleteConversationRuleViolation(ctx, cv.ID)

	items, total, err := s.service.ListViolations(ctx, 1, 100, ViolationFilter{RuleIndex: -1})
	s.Require().NoError(err)
	s.GreaterOrEqual(total, int64(2))
	s.GreaterOrEqual(len(items), 2)

	var foundMessage, foundConversation bool
	for _, item := range items {
		if item.Type == "message" && item.ID == mv.ID {
			foundMessage = true
			s.Equal(frozen.ID, item.FrozenPolicyID)
			s.Equal(0, item.RuleIndex)
			s.Equal("msg violation", item.Description)
			s.Require().NotNil(item.MessageID)
			s.Equal(message.ID, *item.MessageID)
			s.Nil(item.ConversationID)
		}
		if item.Type == "conversation" && item.ID == cv.ID {
			foundConversation = true
			s.Equal(frozen.ID, item.FrozenPolicyID)
			s.Equal(1, item.RuleIndex)
			s.Equal("conv violation", item.Description)
			s.Require().NotNil(item.ConversationApp)
			s.Equal(conversation.App.String, *item.ConversationApp)
			s.Nil(item.MessageID)
		}
	}
	s.True(foundMessage, "expected message violation in results")
	s.True(foundConversation, "expected conversation violation in results")
}

func (s *serviceTestSuite) TestListViolations_FilterByViolationTypeMessage() {
	ctx := s.T().Context()
	frozen, message, conversation := s.makeFixtureRows()

	mv, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, 0, message.ID, "msg only")
	s.Require().NoError(err)
	defer s.service.DeleteMessageRuleViolation(ctx, mv.ID)

	cv, err := s.service.CreateConversationRuleViolation(ctx, frozen.ID, 0, conversation.App.String, "conv only")
	s.Require().NoError(err)
	defer s.service.DeleteConversationRuleViolation(ctx, cv.ID)

	items, _, err := s.service.ListViolations(ctx, 1, 100, ViolationFilter{ViolationType: "message", RuleIndex: -1})
	s.Require().NoError(err)

	for _, item := range items {
		s.Equal("message", item.Type)
	}

	var found bool
	for _, item := range items {
		if item.ID == mv.ID {
			found = true
		}
	}
	s.True(found, "expected message violation to appear")
}

func (s *serviceTestSuite) TestListViolations_FilterByViolationTypeConversation() {
	ctx := s.T().Context()
	frozen, message, conversation := s.makeFixtureRows()

	mv, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, 0, message.ID, "msg conv-filter")
	s.Require().NoError(err)
	defer s.service.DeleteMessageRuleViolation(ctx, mv.ID)

	cv, err := s.service.CreateConversationRuleViolation(ctx, frozen.ID, 0, conversation.App.String, "conv conv-filter")
	s.Require().NoError(err)
	defer s.service.DeleteConversationRuleViolation(ctx, cv.ID)

	items, _, err := s.service.ListViolations(ctx, 1, 100, ViolationFilter{ViolationType: "conversation", RuleIndex: -1})
	s.Require().NoError(err)

	for _, item := range items {
		s.Equal("conversation", item.Type)
	}

	var found bool
	for _, item := range items {
		if item.ID == cv.ID {
			found = true
		}
	}
	s.True(found, "expected conversation violation to appear")
}

func (s *serviceTestSuite) TestListViolations_FilterByPolicyName() {
	ctx := s.T().Context()
	frozen, message, _ := s.makeFixtureRows()

	// create a second frozen policy with a distinct name
	content := Content{MessageRules: []Rule{{Description: "rule"}}, ConversationRules: []Rule{}}
	otherPolicy, err := s.service.Create(ctx, "other-policy-list-filter", content)
	s.Require().NoError(err)
	otherFrozen, err := s.service.FreezePolicy(ctx, otherPolicy.ID)
	s.Require().NoError(err)

	mv1, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, 0, message.ID, "from fixture policy")
	s.Require().NoError(err)
	defer s.service.DeleteMessageRuleViolation(ctx, mv1.ID)

	mv2, err := s.service.CreateMessageRuleViolation(ctx, otherFrozen.ID, 0, message.ID, "from other policy")
	s.Require().NoError(err)
	defer s.service.DeleteMessageRuleViolation(ctx, mv2.ID)

	items, total, err := s.service.ListViolations(ctx, 1, 100, ViolationFilter{
		PolicyNames: []string{frozen.PolicyName},
		RuleIndex:   -1,
	})
	s.Require().NoError(err)

	for _, item := range items {
		s.Equal(frozen.PolicyName, item.PolicyName)
	}

	var found bool
	for _, item := range items {
		if item.ID == mv1.ID {
			found = true
		}
	}
	s.True(found, "expected violation for fixture policy to appear")
	s.GreaterOrEqual(total, int64(1))
}

func (s *serviceTestSuite) TestListViolations_FilterByRuleIndex() {
	ctx := s.T().Context()
	frozen, message, conversation := s.makeFixtureRows()

	mv, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, 7, message.ID, "rule 7 msg")
	s.Require().NoError(err)
	defer s.service.DeleteMessageRuleViolation(ctx, mv.ID)

	cv, err := s.service.CreateConversationRuleViolation(ctx, frozen.ID, 7, conversation.App.String, "rule 7 conv")
	s.Require().NoError(err)
	defer s.service.DeleteConversationRuleViolation(ctx, cv.ID)

	mvOther, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, 99, message.ID, "rule 99 msg")
	s.Require().NoError(err)
	defer s.service.DeleteMessageRuleViolation(ctx, mvOther.ID)

	items, _, err := s.service.ListViolations(ctx, 1, 100, ViolationFilter{RuleIndex: 7})
	s.Require().NoError(err)

	for _, item := range items {
		s.Equal(7, item.RuleIndex)
	}

	var foundMsg, foundConv bool
	for _, item := range items {
		if item.ID == mv.ID && item.Type == "message" {
			foundMsg = true
		}
		if item.ID == cv.ID && item.Type == "conversation" {
			foundConv = true
		}
	}
	s.True(foundMsg, "expected rule 7 message violation")
	s.True(foundConv, "expected rule 7 conversation violation")
}

func (s *serviceTestSuite) TestListViolations_Pagination() {
	ctx := s.T().Context()
	frozen, message, _ := s.makeFixtureRows()

	var ids []int
	for i := 0; i < 5; i++ {
		mv, err := s.service.CreateMessageRuleViolation(ctx, frozen.ID, i, message.ID, fmt.Sprintf("page-test violation %d", i))
		s.Require().NoError(err)
		ids = append(ids, mv.ID)
	}
	defer func() {
		for _, id := range ids {
			s.service.DeleteMessageRuleViolation(ctx, id)
		}
	}()

	page1, total, err := s.service.ListViolations(ctx, 1, 2, ViolationFilter{RuleIndex: -1})
	s.Require().NoError(err)
	s.GreaterOrEqual(total, int64(5))
	s.Len(page1, 2)

	page2, _, err := s.service.ListViolations(ctx, 2, 2, ViolationFilter{RuleIndex: -1})
	s.Require().NoError(err)
	s.Len(page2, 2)

	// IDs on page 1 and page 2 should not overlap
	page1IDs := make(map[int]struct{}, len(page1))
	for _, item := range page1 {
		page1IDs[item.ID] = struct{}{}
	}
	for _, item := range page2 {
		_, dup := page1IDs[item.ID]
		s.False(dup, "page 2 item %d appeared on page 1", item.ID)
	}
}

func (s *serviceTestSuite) TestListViolations_EmptyResultReturnsEmptySlice() {
	ctx := s.T().Context()

	items, total, err := s.service.ListViolations(ctx, 1, 100, ViolationFilter{
		PolicyNames: []string{"nonexistent-policy-xyz"},
		RuleIndex:   -1,
	})
	s.Require().NoError(err)
	s.EqualValues(0, total)
	s.NotNil(items)
	s.Empty(items)
}
