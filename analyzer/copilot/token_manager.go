package copilot

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dylan/modelhawk-analyzer/analyzer/copilot/auth"
)

// ResolveOptions controls how runtime credentials are resolved.
type ResolveOptions struct {
	GitHubToken     string
	AllowDeviceFlow bool
	Stdin           io.Reader
	Stdout          io.Writer
}

// TokenManager resolves and persists runtime Copilot tokens.
type TokenManager struct {
	db           *sql.DB
	httpClient   *http.Client
	safetyWindow time.Duration
}

// NewTokenManager builds a token manager with sane defaults.
func NewTokenManager(db *sql.DB, httpClient *http.Client) *TokenManager {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &TokenManager{
		db:           db,
		httpClient:   httpClient,
		safetyWindow: 5 * time.Minute,
	}
}

// Resolve returns a usable runtime token, refreshing or logging in when needed.
func (m *TokenManager) Resolve(ctx context.Context, opts ResolveOptions) (*StoredToken, error) {
	if m.db == nil {
		return nil, fmt.Errorf("token manager requires a database handle")
	}

	cached, err := LoadToken(ctx, m.db)
	if err != nil {
		return nil, err
	}
	if cached != nil && cached.IsUsable(time.Now(), m.safetyWindow) {
		cached.Source = "db-cache"
		return cached, nil
	}

	githubToken := strings.TrimSpace(opts.GitHubToken)
	if githubToken == "" && opts.AllowDeviceFlow {
		githubToken, err = auth.DeviceLogin(ctx, m.httpClient, opts.Stdin, opts.Stdout)
		if err != nil {
			return nil, err
		}
	}
	if githubToken == "" {
		return nil, fmt.Errorf("no github token provided and device flow disabled")
	}

	exchanged, err := auth.ExchangeGitHubToken(ctx, m.httpClient, githubToken)
	if err != nil {
		return nil, err
	}

	stored := &StoredToken{
		RuntimeToken: exchanged.Token,
		BaseURL:      exchanged.BaseURL,
		Source:       exchanged.Source,
		ExpiresAt:    exchanged.ExpiresAt,
	}
	if err := SaveToken(ctx, m.db, stored); err != nil {
		return nil, err
	}
	return stored, nil
}
