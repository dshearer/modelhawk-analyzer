package policies

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/aarondl/null/v8"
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

type ViolationFilter struct {
	ViolationType string
	PolicyNames   []string
	RuleIndex     int
}

type ViolationListItem struct {
	ID                    int        `json:"id"`
	Type                  string     `json:"type"`
	FrozenPolicyID        int        `json:"frozen_policy_id"`
	PolicyName            string     `json:"policy_name"`
	RuleIndex             int        `json:"rule_index"`
	Description           string     `json:"description"`
	MessageSHA256         *string    `json:"message_sha256,omitempty"`
	MessageApp            *string    `json:"message_app,omitempty"`
	MessageSentAt         *time.Time `json:"message_sent_at,omitempty"`
	MessageContent        *string    `json:"message_content,omitempty"`
	ConversationID        *int       `json:"conversation_id,omitempty"`
	ConversationApp       *string    `json:"conversation_app,omitempty"`
	ConversationUpdatedAt *time.Time `json:"conversation_updated_at,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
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

func normalizePolicyNames(raw []string) []string {
	if len(raw) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(raw))
	result := make([]string, 0, len(raw))
	for _, name := range raw {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}

	return result
}

func buildViolationWhereClause(
	ruleAlias, policyAlias, rowType, violationType string,
	policyNames []string,
	ruleIndex int,
	addArg func(any) string,
) string {
	where := " WHERE 1=1"

	if len(policyNames) > 0 {
		placeholders := make([]string, 0, len(policyNames))
		for _, name := range policyNames {
			placeholders = append(placeholders, addArg(name))
		}
		where += " AND " + policyAlias + "." + models.FrozenPolicyColumns.PolicyName + " IN (" + strings.Join(placeholders, ", ") + ")"
	}

	if violationType != "" && violationType != rowType {
		where += " AND FALSE"
	}

	if ruleIndex >= 0 {
		where += " AND " + ruleAlias + "." + models.MessageRuleViolationColumns.RuleIndex + " = " + addArg(ruleIndex)
	}

	return where
}

func (s *Service) ListViolationPolicyNames(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(
		ctx,
		"SELECT DISTINCT fp."+models.FrozenPolicyColumns.PolicyName+" FROM "+models.TableNames.FrozenPolicy+" fp"+
			" JOIN ("+
			" SELECT "+models.MessageRuleViolationColumns.FrozenPolicyID+" AS frozen_policy_id FROM "+models.TableNames.MessageRuleViolation+
			" UNION"+
			" SELECT "+models.ConversationRuleViolationColumns.FrozenPolicyID+" AS frozen_policy_id FROM "+models.TableNames.ConversationRuleViolation+
			") v ON v.frozen_policy_id = fp."+models.FrozenPolicyColumns.ID+
			" ORDER BY fp."+models.FrozenPolicyColumns.PolicyName,
	)
	if err != nil {
		return nil, fmt.Errorf("list violation policy names: %w", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan violation policy name: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate violation policy names: %w", err)
	}
	if names == nil {
		names = []string{}
	}

	return names, nil
}

func (s *Service) ListViolations(ctx context.Context, page, perPage int, filter ViolationFilter) ([]ViolationListItem, int64, error) {
	policyNames := normalizePolicyNames(filter.PolicyNames)
	ruleIndex := filter.RuleIndex
	if ruleIndex < -1 {
		ruleIndex = -1
	}
	offset := (page - 1) * perPage

	countArgs := make([]any, 0, len(policyNames)+1)
	addCountArg := func(v any) string {
		countArgs = append(countArgs, v)
		return "$" + strconv.Itoa(len(countArgs))
	}
	countMessageWhere := buildViolationWhereClause("mrv", "fp", "message", filter.ViolationType, policyNames, ruleIndex, addCountArg)
	countConversationWhere := buildViolationWhereClause("crv", "fp", "conversation", filter.ViolationType, policyNames, ruleIndex, addCountArg)

	countQuery := `
SELECT
  (
    SELECT COUNT(*)
    FROM ` + models.TableNames.MessageRuleViolation + ` mrv
    JOIN ` + models.TableNames.FrozenPolicy + ` fp ON fp.id = mrv.frozen_policy_id
		` + countMessageWhere + `
  )
  +
  (
    SELECT COUNT(*)
    FROM ` + models.TableNames.ConversationRuleViolation + ` crv
    JOIN ` + models.TableNames.FrozenPolicy + ` fp ON fp.id = crv.frozen_policy_id
		` + countConversationWhere + `
  )
`

	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count violations: %w", err)
	}

	listArgs := make([]any, 0, len(policyNames)+3)
	addListArg := func(v any) string {
		listArgs = append(listArgs, v)
		return "$" + strconv.Itoa(len(listArgs))
	}
	listMessageWhere := buildViolationWhereClause("mrv", "fp", "message", filter.ViolationType, policyNames, ruleIndex, addListArg)
	listConversationWhere := buildViolationWhereClause("crv", "fp", "conversation", filter.ViolationType, policyNames, ruleIndex, addListArg)

	limitPlaceholder := addListArg(perPage)
	offsetPlaceholder := addListArg(offset)

	listQuery := `
SELECT
  id,
  violation_type,
  frozen_policy_id,
  policy_name,
  rule_index,
  description,
  message_sha256,
	message_app,
	message_sent_at,
	message_content,
  conversation_id,
	conversation_app,
	conversation_updated_at,
  created_at,
  updated_at
FROM (
  SELECT
    mrv.id,
    'message' AS violation_type,
    mrv.frozen_policy_id,
    fp.policy_name,
    mrv.rule_index,
    mrv.description,
    encode(mrv.message_sha256, 'hex') AS message_sha256,
		m.app AS message_app,
		m.sent_at AS message_sent_at,
		m.content::text AS message_content,
    NULL::int AS conversation_id,
		NULL::text AS conversation_app,
		NULL::timestamptz AS conversation_updated_at,
    mrv.created_at,
    mrv.updated_at
  FROM ` + models.TableNames.MessageRuleViolation + ` mrv
	LEFT JOIN ` + models.TableNames.Messages + ` m ON m.id = mrv.message_id
  JOIN ` + models.TableNames.FrozenPolicy + ` fp ON fp.id = mrv.frozen_policy_id
	` + listMessageWhere + `

  UNION ALL

  SELECT
    crv.id,
    'conversation' AS violation_type,
    crv.frozen_policy_id,
    fp.policy_name,
    crv.rule_index,
    crv.description,
    NULL::text AS message_sha256,
		NULL::text AS message_app,
		NULL::timestamptz AS message_sent_at,
		NULL::text AS message_content,
    crv.conversation_id,
		c.app AS conversation_app,
		c.updated_at AS conversation_updated_at,
    crv.created_at,
    crv.updated_at
  FROM ` + models.TableNames.ConversationRuleViolation + ` crv
	JOIN ` + models.TableNames.Conversations + ` c ON c.id = crv.conversation_id
  JOIN ` + models.TableNames.FrozenPolicy + ` fp ON fp.id = crv.frozen_policy_id
	` + listConversationWhere + `
) v
ORDER BY created_at DESC, id DESC
LIMIT ` + limitPlaceholder + ` OFFSET ` + offsetPlaceholder + `
`

	rows, err := s.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list violations: %w", err)
	}
	defer rows.Close()

	items := make([]ViolationListItem, 0, perPage)
	for rows.Next() {
		var item ViolationListItem
		var messageSHA sql.NullString
		var messageApp sql.NullString
		var messageSentAt sql.NullTime
		var messageContent sql.NullString
		var conversationID sql.NullInt64
		var conversationApp sql.NullString
		var conversationUpdatedAt sql.NullTime

		if err := rows.Scan(
			&item.ID,
			&item.Type,
			&item.FrozenPolicyID,
			&item.PolicyName,
			&item.RuleIndex,
			&item.Description,
			&messageSHA,
			&messageApp,
			&messageSentAt,
			&messageContent,
			&conversationID,
			&conversationApp,
			&conversationUpdatedAt,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan violation row: %w", err)
		}

		if messageSHA.Valid {
			v := messageSHA.String
			item.MessageSHA256 = &v
		}
		if messageApp.Valid {
			v := messageApp.String
			item.MessageApp = &v
		}
		if messageSentAt.Valid {
			v := messageSentAt.Time
			item.MessageSentAt = &v
		}
		if messageContent.Valid {
			v := messageContent.String
			item.MessageContent = &v
		}
		if conversationID.Valid {
			v := int(conversationID.Int64)
			item.ConversationID = &v
		}
		if conversationApp.Valid {
			v := conversationApp.String
			item.ConversationApp = &v
		}
		if conversationUpdatedAt.Valid {
			v := conversationUpdatedAt.Time
			item.ConversationUpdatedAt = &v
		}

		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate violation rows: %w", err)
	}

	return items, total, nil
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
	messageID, err := s.lookupMessageIDBySHA(ctx, messageSha256)
	if err != nil {
		return nil, fmt.Errorf("lookup message id: %w", err)
	}
	if !messageID.Valid {
		return nil, fmt.Errorf("message id not found")
	}

	v := &models.MessageRuleViolation{
		FrozenPolicyID: frozenPolicyID,
		RuleIndex:      ruleIndex,
		MessageSha256:  messageSha256,
		Description:    description,
		MessageID:      null.Int64From(messageID.Int64),
	}
	if err := v.Insert(ctx, s.db, boil.Whitelist(
		models.MessageRuleViolationColumns.FrozenPolicyID,
		models.MessageRuleViolationColumns.RuleIndex,
		models.MessageRuleViolationColumns.MessageSha256,
		models.MessageRuleViolationColumns.Description,
		models.MessageRuleViolationColumns.MessageID,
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

	messageID, err := s.lookupMessageIDBySHA(ctx, messageSha256)
	if err != nil {
		return nil, fmt.Errorf("lookup message id: %w", err)
	}
	if !messageID.Valid {
		return nil, fmt.Errorf("message id not found")
	}

	v.FrozenPolicyID = frozenPolicyID
	v.RuleIndex = ruleIndex
	v.MessageSha256 = messageSha256
	v.Description = description
	v.MessageID = null.Int64From(messageID.Int64)
	v.UpdatedAt = time.Now()
	if _, err := v.Update(ctx, s.db, boil.Whitelist(
		models.MessageRuleViolationColumns.FrozenPolicyID,
		models.MessageRuleViolationColumns.RuleIndex,
		models.MessageRuleViolationColumns.MessageSha256,
		models.MessageRuleViolationColumns.Description,
		models.MessageRuleViolationColumns.MessageID,
		models.MessageRuleViolationColumns.UpdatedAt,
	)); err != nil {
		return nil, fmt.Errorf("update message rule violation: %w", err)
	}

	return v, nil
}

func (s *Service) lookupMessageIDBySHA(ctx context.Context, messageSHA []byte) (sql.NullInt64, error) {
	if len(messageSHA) == 0 {
		return sql.NullInt64{}, nil
	}

	var id sql.NullInt64
	err := s.db.QueryRowContext(
		ctx,
		"SELECT id FROM "+models.TableNames.Messages+" WHERE "+models.MessageColumns.Sha256+" = $1",
		messageSHA,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.NullInt64{}, nil
		}
		return sql.NullInt64{}, err
	}

	return id, nil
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

// ViolationRef identifies a single violation by its type and ID.
type ViolationRef struct {
	Type string
	ID   int
}

// DeleteViolations deletes a batch of message and/or conversation rule violations.
func (s *Service) DeleteViolations(ctx context.Context, refs []ViolationRef) error {
	var messageIDs, conversationIDs []int
	for _, ref := range refs {
		switch ref.Type {
		case "message":
			messageIDs = append(messageIDs, ref.ID)
		case "conversation":
			conversationIDs = append(conversationIDs, ref.ID)
		}
	}

	if len(messageIDs) > 0 {
		if _, err := models.MessageRuleViolations(
			models.MessageRuleViolationWhere.ID.IN(messageIDs),
		).DeleteAll(ctx, s.db); err != nil {
			return fmt.Errorf("delete message rule violations: %w", err)
		}
	}

	if len(conversationIDs) > 0 {
		if _, err := models.ConversationRuleViolations(
			models.ConversationRuleViolationWhere.ID.IN(conversationIDs),
		).DeleteAll(ctx, s.db); err != nil {
			return fmt.Errorf("delete conversation rule violations: %w", err)
		}
	}

	return nil
}
