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
	"github.com/dylan/modelhawk-analyzer/analyzer/convs"
	"github.com/dylan/modelhawk-analyzer/analyzer/copilot"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
	"github.com/dylan/modelhawk-analyzer/analyzer/responses"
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

	// internal state
	copilotClient *copilot.Client
	convSvc       *convs.Service
	respSvc       *responses.Service
}

func NewService(logger *log.Logger, db *sql.DB) *Service {
	return &Service{
		logger:        logger,
		db:            db,
		copilotClient: copilot.NewClient(db),
		convSvc:       convs.NewService(logger, db),
		respSvc:       responses.NewService(logger, db),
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
