package policies

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/aarondl/sqlboiler/v4/types"
	"github.com/dylan/modelhawk-analyzer/analyzer/hashing"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
)

// Rule is a single rule inside a policy's content JSON.
type Rule struct {
	Description string `json:"description"`
}

// Content is the JSON structure stored in policies.content.
type Content struct {
	MessageRules      []Rule `json:"message_rules"`
	ConversationRules []Rule `json:"conversation_rules"`
}

type Service struct {
	// params
	logger *log.Logger
	db     *sql.DB
}

func NewService(logger *log.Logger, db *sql.DB) *Service {
	return &Service{
		logger: logger,
		db:     db,
	}
}

func (s *Service) List(ctx context.Context, page, perPage int) (models.PolicySlice, int64, error) {
	offset := (page - 1) * perPage

	total, err := models.Policies().Count(ctx, s.db)
	if err != nil {
		return nil, 0, fmt.Errorf("count policies: %w", err)
	}

	items, err := models.Policies(
		qm.OrderBy(models.PolicyColumns.UpdatedAt+" DESC"),
		qm.Limit(perPage),
		qm.Offset(offset),
	).All(ctx, s.db)
	if err != nil {
		return nil, 0, fmt.Errorf("list policies: %w", err)
	}
	if items == nil {
		items = models.PolicySlice{}
	}

	return items, total, nil
}

func (s *Service) Get(ctx context.Context, id int) (*models.Policy, error) {
	policy, err := models.FindPolicy(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	return policy, nil
}

func (s *Service) Create(ctx context.Context, name string, content Content) (*models.Policy, error) {
	contentBytes, err := json.Marshal(content)
	if err != nil {
		return nil, fmt.Errorf("marshal content: %w", err)
	}

	policy := models.Policy{
		Name:    name,
		Content: types.JSON(contentBytes),
	}
	if err := policy.Insert(ctx, s.db, boil.Whitelist(
		models.PolicyColumns.Name,
		models.PolicyColumns.Content,
	)); err != nil {
		return nil, fmt.Errorf("insert policy: %w", err)
	}

	return &policy, nil
}

func (s *Service) Update(ctx context.Context, id int, name string, content Content) (*models.Policy, error) {
	policy, err := models.FindPolicy(ctx, s.db, id)
	if err != nil {
		return nil, err
	}

	contentBytes, err := json.Marshal(content)
	if err != nil {
		return nil, fmt.Errorf("marshal content: %w", err)
	}

	policy.Name = name
	policy.Content = types.JSON(contentBytes)
	policy.UpdatedAt = time.Now()
	if _, err := policy.Update(ctx, s.db, boil.Whitelist(
		models.PolicyColumns.Name,
		models.PolicyColumns.Content,
		models.PolicyColumns.UpdatedAt,
	)); err != nil {
		return nil, fmt.Errorf("update policy: %w", err)
	}

	return policy, nil
}

func (s *Service) Delete(ctx context.Context, id int) error {
	n, err := models.Policies(models.PolicyWhere.ID.EQ(id)).DeleteAll(ctx, s.db)
	if err != nil {
		return fmt.Errorf("delete policy: %w", err)
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func hashPolicy(policyID int, content Content) ([]byte, error) {
	// make envelope for hashing
	type policyForHash struct {
		ID      int     `json:"id"`
		Content Content `json:"content"`
	}
	p := policyForHash{
		ID:      policyID,
		Content: content,
	}
	return hashing.Compute(&p)
}

func (s *Service) GetFrozenPolicy(ctx context.Context, id int) (*models.FrozenPolicy, error) {
	frozen, err := models.FindFrozenPolicy(ctx, s.db, id)
	if err != nil {
		return nil, fmt.Errorf("find frozen policy: %w", err)
	}
	return frozen, nil
}

func (s *Service) FreezePolicy(ctx context.Context, policyID int) (*models.FrozenPolicy, error) {
	policy, err := models.FindPolicy(ctx, s.db, policyID)
	if err != nil {
		return nil, fmt.Errorf("find policy: %w", err)
	}

	var content Content
	if err := json.Unmarshal(policy.Content, &content); err != nil {
		return nil, fmt.Errorf("unmarshal policy content: %w", err)
	}

	hash, err := hashPolicy(policyID, content)
	if err != nil {
		return nil, fmt.Errorf("hash policy: %w", err)
	}

	// do insert-ignore
	frozen := models.FrozenPolicy{
		PolicyName: policy.Name,
		// Copy bytes so DB parameter handling can't mutate caller-owned policy content.
		Content: append(types.JSON(nil), policy.Content...),
		Sha256:  hash,
	}
	if err := frozen.Upsert(
		ctx,
		s.db,
		false,
		[]string{models.FrozenPolicyColumns.Sha256},
		boil.None(),
		boil.Infer(),
	); err != nil {
		return nil, fmt.Errorf("upsert frozen policy: %w", err)
	}

	frozenOut, err := models.FrozenPolicies(models.FrozenPolicyWhere.Sha256.EQ(hash)).One(ctx, s.db)
	if err != nil {
		return nil, fmt.Errorf("load frozen policy: %w", err)
	}

	return frozenOut, nil
}

func (s *Service) CreateMessageRuleViolation(ctx context.Context, frozenPolicyID, ruleIndex int, messageSha256 []byte, description string) (*models.MessageRuleViolation, error) {
	v := &models.MessageRuleViolation{
		FrozenPolicyID: frozenPolicyID,
		RuleIndex:      ruleIndex,
		MessageSha256:  messageSha256,
		Description:    description,
	}
	if err := v.Insert(ctx, s.db, boil.Whitelist(
		models.MessageRuleViolationColumns.FrozenPolicyID,
		models.MessageRuleViolationColumns.RuleIndex,
		models.MessageRuleViolationColumns.MessageSha256,
		models.MessageRuleViolationColumns.Description,
	)); err != nil {
		return nil, fmt.Errorf("insert message rule violation: %w", err)
	}

	return v, nil
}

func (s *Service) GetMessageRuleViolation(ctx context.Context, id int) (*models.MessageRuleViolation, error) {
	v, err := models.FindMessageRuleViolation(ctx, s.db, id)
	if err != nil {
		return nil, fmt.Errorf("find message rule violation: %w", err)
	}
	return v, nil
}

func (s *Service) UpdateMessageRuleViolation(ctx context.Context, id, frozenPolicyID, ruleIndex int, messageSha256 []byte, description string) (*models.MessageRuleViolation, error) {
	v, err := models.FindMessageRuleViolation(ctx, s.db, id)
	if err != nil {
		return nil, fmt.Errorf("find message rule violation: %w", err)
	}

	v.FrozenPolicyID = frozenPolicyID
	v.RuleIndex = ruleIndex
	v.MessageSha256 = messageSha256
	v.Description = description
	v.UpdatedAt = time.Now()
	if _, err := v.Update(ctx, s.db, boil.Whitelist(
		models.MessageRuleViolationColumns.FrozenPolicyID,
		models.MessageRuleViolationColumns.RuleIndex,
		models.MessageRuleViolationColumns.MessageSha256,
		models.MessageRuleViolationColumns.Description,
		models.MessageRuleViolationColumns.UpdatedAt,
	)); err != nil {
		return nil, fmt.Errorf("update message rule violation: %w", err)
	}

	return v, nil
}

func (s *Service) DeleteMessageRuleViolation(ctx context.Context, id int) error {
	n, err := models.MessageRuleViolations(models.MessageRuleViolationWhere.ID.EQ(id)).DeleteAll(ctx, s.db)
	if err != nil {
		return fmt.Errorf("delete message rule violation: %w", err)
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Service) CreateConversationRuleViolation(ctx context.Context, frozenPolicyID, ruleIndex, conversationID int, description string) (*models.ConversationRuleViolation, error) {
	v := &models.ConversationRuleViolation{
		FrozenPolicyID: frozenPolicyID,
		RuleIndex:      ruleIndex,
		ConversationID: conversationID,
		Description:    description,
	}
	if err := v.Insert(ctx, s.db, boil.Whitelist(
		models.ConversationRuleViolationColumns.FrozenPolicyID,
		models.ConversationRuleViolationColumns.RuleIndex,
		models.ConversationRuleViolationColumns.ConversationID,
		models.ConversationRuleViolationColumns.Description,
	)); err != nil {
		return nil, fmt.Errorf("insert conversation rule violation: %w", err)
	}

	return v, nil
}

func (s *Service) GetConversationRuleViolation(ctx context.Context, id int) (*models.ConversationRuleViolation, error) {
	v, err := models.FindConversationRuleViolation(ctx, s.db, id)
	if err != nil {
		return nil, fmt.Errorf("find conversation rule violation: %w", err)
	}
	return v, nil
}

func (s *Service) UpdateConversationRuleViolation(ctx context.Context, id, frozenPolicyID, ruleIndex, conversationID int, description string) (*models.ConversationRuleViolation, error) {
	v, err := models.FindConversationRuleViolation(ctx, s.db, id)
	if err != nil {
		return nil, fmt.Errorf("find conversation rule violation: %w", err)
	}

	v.FrozenPolicyID = frozenPolicyID
	v.RuleIndex = ruleIndex
	v.ConversationID = conversationID
	v.Description = description
	v.UpdatedAt = time.Now()
	if _, err := v.Update(ctx, s.db, boil.Whitelist(
		models.ConversationRuleViolationColumns.FrozenPolicyID,
		models.ConversationRuleViolationColumns.RuleIndex,
		models.ConversationRuleViolationColumns.ConversationID,
		models.ConversationRuleViolationColumns.Description,
		models.ConversationRuleViolationColumns.UpdatedAt,
	)); err != nil {
		return nil, fmt.Errorf("update conversation rule violation: %w", err)
	}

	return v, nil
}

func (s *Service) DeleteConversationRuleViolation(ctx context.Context, id int) error {
	n, err := models.ConversationRuleViolations(models.ConversationRuleViolationWhere.ID.EQ(id)).DeleteAll(ctx, s.db)
	if err != nil {
		return fmt.Errorf("delete conversation rule violation: %w", err)
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
