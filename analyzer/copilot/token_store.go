package copilot

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const singletonTokenID = 1

// StoredToken is the persisted Copilot runtime token record.
type StoredToken struct {
	RuntimeToken string
	BaseURL      string
	Source       string
	ExpiresAt    time.Time
	UpdatedAt    time.Time
}

// IsUsable reports whether the token is valid past a safety margin.
func (t *StoredToken) IsUsable(now time.Time, safetyWindow time.Duration) bool {
	if t == nil {
		return false
	}
	if t.RuntimeToken == "" || t.BaseURL == "" {
		return false
	}
	return t.ExpiresAt.After(now.Add(safetyWindow))
}

// LoadToken reads the singleton runtime token row. It returns (nil, nil) when absent.
func LoadToken(ctx context.Context, db *sql.DB) (*StoredToken, error) {
	const q = `
		SELECT runtime_token, base_url, source, expires_at, updated_at
		FROM copilot_runtime_tokens
		WHERE id = $1`

	row := db.QueryRowContext(ctx, q, singletonTokenID)
	var t StoredToken
	if err := row.Scan(&t.RuntimeToken, &t.BaseURL, &t.Source, &t.ExpiresAt, &t.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

// SaveToken upserts the singleton token row.
func SaveToken(ctx context.Context, db *sql.DB, t *StoredToken) error {
	const q = `
		INSERT INTO copilot_runtime_tokens (id, runtime_token, base_url, source, expires_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (id)
		DO UPDATE SET
			runtime_token = EXCLUDED.runtime_token,
			base_url = EXCLUDED.base_url,
			source = EXCLUDED.source,
			expires_at = EXCLUDED.expires_at,
			updated_at = NOW()`

	_, err := db.ExecContext(ctx, q, singletonTokenID, t.RuntimeToken, t.BaseURL, t.Source, t.ExpiresAt)
	return err
}
