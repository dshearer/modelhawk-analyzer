package copilot

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client calls Copilot's OpenAI-compatible chat endpoint.
type Client struct {
	tokens       *TokenManager
	httpClient   *http.Client
	model        string
	resolveOpts  ResolveOptions
	resolveToken func(context.Context, ResolveOptions) (*StoredToken, error)
}

// ClientOption configures optional NewClient behavior.
type ClientOption func(*Client)

// WithHTTPClient overrides the default HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithModel overrides the default model.
func WithModel(model string) ClientOption {
	return func(c *Client) {
		if strings.TrimSpace(model) != "" {
			c.model = model
		}
	}
}

// WithResolveOptions sets default token resolve options used for all chat requests.
func WithResolveOptions(opts ResolveOptions) ClientOption {
	return func(c *Client) {
		c.resolveOpts = opts
	}
}

// NewClient creates a chat client.
func NewClient(db *sql.DB, opts ...ClientOption) *Client {
	client := &Client{
		httpClient: &http.Client{Timeout: 60 * time.Second},
		model:      "gpt-4o",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(client)
		}
	}
	mgr := NewTokenManager(db, client.httpClient)
	client.tokens = mgr
	client.resolveToken = mgr.Resolve
	return client
}

// Chat sends the full conversation to Copilot and returns one response payload.
func (c *Client) Chat(ctx context.Context, conv *Conversation) (*ChatResponse, error) {
	if conv == nil || len(conv.Messages) == 0 {
		return nil, fmt.Errorf("conversation is empty")
	}

	resolve := c.resolveToken
	if resolve == nil {
		if c.tokens == nil {
			return nil, fmt.Errorf("copilot client has no token resolver")
		}
		resolve = c.tokens.Resolve
	}

	tok, err := resolve(ctx, c.resolveOpts)
	if err != nil {
		return nil, err
	}

	reqBody := ChatRequest{
		Model:          c.model,
		Messages:       conv.Messages,
		ResponseFormat: conv.ResponseFormat,
		Stream:         false,
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	baseURL := strings.TrimSpace(tok.BaseURL)
	chatEndpoints, err := buildChatEndpointCandidates(baseURL)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for _, endpoint := range chatEndpoints {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+tok.RuntimeToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "GitHubCopilotChat/0.26.7")
		req.Header.Set("Editor-Version", "vscode/1.96.2")
		req.Header.Set("X-Github-Api-Version", "2025-04-01")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		respBytes, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = fmt.Errorf("copilot chat failed on %s: http %d: %s", endpoint, resp.StatusCode, strings.TrimSpace(string(respBytes)))
			// Retry only when this looks like an endpoint path mismatch.
			if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusMethodNotAllowed {
				return nil, lastErr
			}
			continue
		}

		var parsed ChatResponse
		if err := json.Unmarshal(respBytes, &parsed); err != nil {
			lastErr = fmt.Errorf("copilot chat decode failed on %s: %w", endpoint, err)
			continue
		}
		return &parsed, nil
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("copilot chat failed")
	}
	return nil, lastErr
}

func buildChatEndpointCandidates(base string) ([]string, error) {
	if base == "" {
		return nil, fmt.Errorf("copilot token base URL is empty")
	}

	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid copilot token base URL %q", base)
	}

	basePath := strings.TrimRight(u.Path, "/")
	paths := []string{"/chat/completions", "/v1/chat/completions"}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(paths))

	for _, p := range paths {
		if strings.HasSuffix(basePath, "/v1") && strings.HasPrefix(p, "/v1/") {
			continue
		}

		candidate := *u
		if basePath == "" {
			candidate.Path = p
		} else {
			candidate.Path = basePath + p
		}

		endpoint := candidate.String()
		if _, ok := seen[endpoint]; ok {
			continue
		}
		seen[endpoint] = struct{}{}
		out = append(out, endpoint)
	}

	if len(out) == 0 {
		candidate := *u
		candidate.Path = basePath + "/chat/completions"
		out = append(out, candidate.String())
	}

	return out, nil
}

// SimpleChat is a one-shot helper for prompt -> first assistant message.
func (c *Client) SimpleChat(ctx context.Context, prompt string) (string, error) {
	conv := NewConversation()
	conv.AddUserMessage(prompt)

	resp, err := c.Chat(ctx, conv)
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("chat response has no choices")
	}
	return resp.Choices[0].Message.Content, nil
}
