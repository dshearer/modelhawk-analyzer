package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	TokenExchangeURL         = "https://api.github.com/copilot_internal/v2/token"
	DefaultCopilotAPIBaseURL = "https://api.individual.githubcopilot.com"
)

var proxyEndpointPattern = regexp.MustCompile(`(?:^|;)\s*proxy-ep=([^;\s]+)`)

// ExchangedToken is a GitHub-token-exchanged Copilot runtime credential.
type ExchangedToken struct {
	Token     string
	ExpiresAt time.Time
	BaseURL   string
	Source    string
}

// ExchangeGitHubToken swaps a GitHub token for a Copilot runtime token.
func ExchangeGitHubToken(ctx context.Context, client *http.Client, githubToken string) (*ExchangedToken, error) {
	if strings.TrimSpace(githubToken) == "" {
		return nil, fmt.Errorf("github token is required")
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, TokenExchangeURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+githubToken)
	req.Header.Set("Editor-Version", "vscode/1.96.2")
	req.Header.Set("User-Agent", "GitHubCopilotChat/0.26.7")
	req.Header.Set("X-Github-Api-Version", "2025-04-01")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("copilot token exchange failed: http %d", resp.StatusCode)
	}

	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	runtimeToken, _ := payload["token"].(string)
	if strings.TrimSpace(runtimeToken) == "" {
		return nil, fmt.Errorf("copilot token exchange response missing token")
	}

	expiresAt, err := parseExpiresAt(payload["expires_at"])
	if err != nil {
		return nil, err
	}

	return &ExchangedToken{
		Token:     runtimeToken,
		ExpiresAt: expiresAt,
		BaseURL:   DeriveCopilotAPIBaseURL(runtimeToken),
		Source:    "fetched:" + TokenExchangeURL,
	}, nil
}

func parseExpiresAt(v any) (time.Time, error) {
	const epochMillisecondThreshold = 100_000_000_000

	var n int64
	switch x := v.(type) {
	case float64:
		n = int64(x)
	case int64:
		n = x
	case int:
		n = int64(x)
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		if err != nil {
			return time.Time{}, fmt.Errorf("copilot token response has invalid expires_at")
		}
		n = parsed
	default:
		return time.Time{}, fmt.Errorf("copilot token response missing expires_at")
	}

	if n < epochMillisecondThreshold {
		return time.Unix(n, 0), nil
	}
	return time.UnixMilli(n), nil
}

// DeriveCopilotAPIBaseURL infers base URL from proxy-ep token metadata.
func DeriveCopilotAPIBaseURL(token string) string {
	match := proxyEndpointPattern.FindStringSubmatch(token)
	if len(match) < 2 {
		return DefaultCopilotAPIBaseURL
	}
	proxyEP := strings.TrimSpace(match[1])
	if proxyEP == "" {
		return DefaultCopilotAPIBaseURL
	}

	urlText := proxyEP
	if !strings.HasPrefix(strings.ToLower(urlText), "http://") && !strings.HasPrefix(strings.ToLower(urlText), "https://") {
		urlText = "https://" + urlText
	}
	u, err := url.Parse(urlText)
	if err != nil || u.Hostname() == "" {
		return DefaultCopilotAPIBaseURL
	}
	host := strings.ToLower(u.Hostname())
	host = strings.TrimPrefix(host, "proxy.")
	return "https://api." + host
}
