package policies

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/dylan/modelhawk-analyzer/analyzer/mherrors"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
)

type MessagePolicy = models.MessagePolicy

type ConversationPolicy = models.ConversationPolicy

type MessagePolicySlice = models.MessagePolicySlice

type ConversationPolicySlice = models.ConversationPolicySlice

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

func validatePolicyInput(policy string) (string, error) {
	trimmed := strings.TrimSpace(policy)
	if trimmed == "" {
		return "", mherrors.ErrInvalidInput
	}
	return trimmed, nil
}

func (s *Service) CountMessagePolicies(ctx context.Context) (int64, error) {
	count, err := models.MessagePolicies().Count(ctx, s.db)
	if err != nil {
		return 0, fmt.Errorf("failed to count message policies: %w", err)
	}
	return count, nil
}

func (s *Service) CountConversationPolicies(ctx context.Context) (int64, error) {
	count, err := models.ConversationPolicies().Count(ctx, s.db)
	if err != nil {
		return 0, fmt.Errorf("failed to count conversation policies: %w", err)
	}
	return count, nil
}

func (s *Service) GetAllMessagePolicies(ctx context.Context, limit, offset int) (MessagePolicySlice, error) {
	items, err := models.MessagePolicies(
		qm.OrderBy(models.MessagePolicyColumns.UpdatedAt+" DESC"),
		qm.Limit(limit),
		qm.Offset(offset),
	).All(ctx, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to get message policies: %w", err)
	}
	if items == nil {
		items = MessagePolicySlice{}
	}
	return items, nil
}

func (s *Service) GetAllConversationPolicies(ctx context.Context, limit, offset int) (ConversationPolicySlice, error) {
	items, err := models.ConversationPolicies(
		qm.OrderBy(models.ConversationPolicyColumns.UpdatedAt+" DESC"),
		qm.Limit(limit),
		qm.Offset(offset),
	).All(ctx, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation policies: %w", err)
	}
	if items == nil {
		items = ConversationPolicySlice{}
	}
	return items, nil
}

func (s *Service) GetMessagePolicy(ctx context.Context, id int) (*MessagePolicy, error) {
	item, err := models.FindMessagePolicy(ctx, s.db, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, mherrors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get message policy: %w", err)
	}
	return item, nil
}

func (s *Service) GetConversationPolicy(ctx context.Context, id int) (*ConversationPolicy, error) {
	item, err := models.FindConversationPolicy(ctx, s.db, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, mherrors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get conversation policy: %w", err)
	}
	return item, nil
}

func (s *Service) CreateMessagePolicy(ctx context.Context, policy string) (*MessagePolicy, error) {
	validatedPolicy, err := validatePolicyInput(policy)
	if err != nil {
		return nil, err
	}

	item := &MessagePolicy{
		Policy: validatedPolicy,
	}
	if err := item.Insert(ctx, s.db, boil.Infer()); err != nil {
		return nil, fmt.Errorf("failed to create message policy: %w", err)
	}
	return item, nil
}

func (s *Service) CreateConversationPolicy(ctx context.Context, policy string) (*ConversationPolicy, error) {
	validatedPolicy, err := validatePolicyInput(policy)
	if err != nil {
		return nil, err
	}

	item := &ConversationPolicy{
		Policy: validatedPolicy,
	}
	if err := item.Insert(ctx, s.db, boil.Infer()); err != nil {
		return nil, fmt.Errorf("failed to create conversation policy: %w", err)
	}
	return item, nil
}

func (s *Service) UpdateMessagePolicy(ctx context.Context, id int, policy string) (*MessagePolicy, error) {
	validatedPolicy, err := validatePolicyInput(policy)
	if err != nil {
		return nil, err
	}

	item, err := models.FindMessagePolicy(ctx, s.db, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, mherrors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get message policy: %w", err)
	}

	item.Policy = validatedPolicy
	if _, err := item.Update(ctx, s.db, boil.Infer()); err != nil {
		return nil, fmt.Errorf("failed to update message policy: %w", err)
	}

	return item, nil
}

func (s *Service) UpdateConversationPolicy(ctx context.Context, id int, policy string) (*ConversationPolicy, error) {
	validatedPolicy, err := validatePolicyInput(policy)
	if err != nil {
		return nil, err
	}

	item, err := models.FindConversationPolicy(ctx, s.db, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, mherrors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get conversation policy: %w", err)
	}

	item.Policy = validatedPolicy
	if _, err := item.Update(ctx, s.db, boil.Infer()); err != nil {
		return nil, fmt.Errorf("failed to update conversation policy: %w", err)
	}

	return item, nil
}

func (s *Service) DeleteMessagePolicy(ctx context.Context, id int) error {
	rowsAffected, err := models.MessagePolicies(models.MessagePolicyWhere.ID.EQ(id)).DeleteAll(ctx, s.db)
	if err != nil {
		return fmt.Errorf("failed to delete message policy: %w", err)
	}
	if rowsAffected == 0 {
		return mherrors.ErrNotFound
	}
	return nil
}

func (s *Service) DeleteConversationPolicy(ctx context.Context, id int) error {
	rowsAffected, err := models.ConversationPolicies(models.ConversationPolicyWhere.ID.EQ(id)).DeleteAll(ctx, s.db)
	if err != nil {
		return fmt.Errorf("failed to delete conversation policy: %w", err)
	}
	if rowsAffected == 0 {
		return mherrors.ErrNotFound
	}
	return nil
}
