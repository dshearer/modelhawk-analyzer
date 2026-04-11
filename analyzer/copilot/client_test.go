package copilot

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient_Defaults(t *testing.T) {
	t.Parallel()

	client := NewClient((*sql.DB)(nil))
	require.NotNil(t, client)
	require.NotNil(t, client.httpClient)
	assert.Equal(t, 60*time.Second, client.httpClient.Timeout)
	assert.Equal(t, "gpt-4o", client.model)
}

func TestNewClient_OptionsOverrideDefaults(t *testing.T) {
	t.Parallel()

	hc := &http.Client{Timeout: 5 * time.Second}
	resolveOpts := ResolveOptions{GitHubToken: "token-1", AllowDeviceFlow: true}
	client := NewClient((*sql.DB)(nil), WithHTTPClient(hc), WithModel("gpt-4.1"), WithResolveOptions(resolveOpts))

	assert.Same(t, hc, client.httpClient)
	assert.Equal(t, "gpt-4.1", client.model)
	assert.Equal(t, resolveOpts, client.resolveOpts)
}

func TestClientChat_FallsBackToV1Path(t *testing.T) {
	t.Parallel()

	calls := make([]string, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		switch r.URL.Path {
		case "/chat/completions":
			http.Error(w, `{"error":"bad path"}`, http.StatusNotFound)
		case "/v1/chat/completions":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(ChatResponse{
				ID:    "resp_1",
				Model: "gpt-4o",
				Choices: []struct {
					Index   int     `json:"index"`
					Message Message `json:"message"`
					Reason  string  `json:"finish_reason"`
				}{
					{Index: 0, Message: Message{Role: "assistant", Content: "hello"}, Reason: "stop"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		model:      "gpt-4o",
		resolveToken: func(context.Context, ResolveOptions) (*StoredToken, error) {
			return &StoredToken{RuntimeToken: "rtok", BaseURL: server.URL}, nil
		},
	}

	conv := NewConversation()
	conv.AddUserMessage("hi")

	resp, err := client.Chat(context.Background(), conv)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Len(t, resp.Choices, 1)
	assert.Equal(t, "hello", resp.Choices[0].Message.Content)
	require.Len(t, calls, 2)
	assert.Equal(t, []string{"/chat/completions", "/v1/chat/completions"}, calls)
}

func TestClientChat_ReturnsDetailedErrorWhenBothFail(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
	}))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		model:      "gpt-4o",
		resolveToken: func(context.Context, ResolveOptions) (*StoredToken, error) {
			return &StoredToken{RuntimeToken: "rtok", BaseURL: server.URL}, nil
		},
	}

	conv := NewConversation()
	conv.AddUserMessage("hi")

	_, err := client.Chat(context.Background(), conv)
	require.Error(t, err)
	assert.ErrorContains(t, err, "/chat/completions")
	assert.ErrorContains(t, err, "http 400")
	assert.ErrorContains(t, err, "invalid request")
}

func TestClientChat_DoesNotRetryOnNonPathErrors(t *testing.T) {
	t.Parallel()

	calls := make([]string, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
	}))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		model:      "gpt-4o",
		resolveToken: func(context.Context, ResolveOptions) (*StoredToken, error) {
			return &StoredToken{RuntimeToken: "rtok", BaseURL: server.URL}, nil
		},
	}

	conv := NewConversation()
	conv.AddUserMessage("hi")

	_, err := client.Chat(context.Background(), conv)
	require.Error(t, err)
	assert.Len(t, calls, 1)
	assert.Equal(t, "/chat/completions", calls[0])
}

func TestClientChat_BaseURLAlreadyVersioned(t *testing.T) {
	t.Parallel()

	calls := make([]string, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		require.Equal(t, "/v1/chat/completions", r.URL.Path)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ChatResponse{
			ID:    "resp_1",
			Model: "gpt-4o",
			Choices: []struct {
				Index   int     `json:"index"`
				Message Message `json:"message"`
				Reason  string  `json:"finish_reason"`
			}{
				{Index: 0, Message: Message{Role: "assistant", Content: "ok"}, Reason: "stop"},
			},
		})
	}))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		model:      "gpt-4o",
		resolveToken: func(context.Context, ResolveOptions) (*StoredToken, error) {
			return &StoredToken{RuntimeToken: "rtok", BaseURL: server.URL + "/v1"}, nil
		},
	}

	conv := NewConversation()
	conv.AddUserMessage("hi")

	resp, err := client.Chat(context.Background(), conv)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "ok", resp.Choices[0].Message.Content)
	require.Len(t, calls, 1)
}

func TestClientChat_IncludesOutputSchemaResponseFormat(t *testing.T) {
	t.Parallel()

	type capturedRequest struct {
		ResponseFormat struct {
			Type       string `json:"type"`
			JSONSchema struct {
				Name   string          `json:"name"`
				Strict bool            `json:"strict"`
				Schema json.RawMessage `json:"schema"`
			} `json:"json_schema"`
		} `json:"response_format"`
	}

	var captured capturedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/chat/completions", r.URL.Path)
		require.NoError(t, json.NewDecoder(r.Body).Decode(&captured))

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ChatResponse{
			ID:    "resp_1",
			Model: "gpt-4o",
			Choices: []struct {
				Index   int     `json:"index"`
				Message Message `json:"message"`
				Reason  string  `json:"finish_reason"`
			}{
				{Index: 0, Message: Message{Role: "assistant", Content: "ok"}, Reason: "stop"},
			},
		})
	}))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		model:      "gpt-4o",
		resolveToken: func(context.Context, ResolveOptions) (*StoredToken, error) {
			return &StoredToken{RuntimeToken: "rtok", BaseURL: server.URL}, nil
		},
	}

	conv := NewConversation()
	conv.AddUserMessage("hi")
	err := conv.SetOutputSchema("answer", json.RawMessage(`{"type":"object","properties":{"x":{"type":"string"}},"required":["x"]}`), true)
	require.NoError(t, err)

	resp, err := client.Chat(context.Background(), conv)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, "json_schema", captured.ResponseFormat.Type)
	assert.Equal(t, "answer", captured.ResponseFormat.JSONSchema.Name)
	assert.True(t, captured.ResponseFormat.JSONSchema.Strict)
	assert.JSONEq(t, `{"type":"object","properties":{"x":{"type":"string"}},"required":["x"]}`,
		string(captured.ResponseFormat.JSONSchema.Schema))
}

func TestClientChat_UsesClientResolveOptions(t *testing.T) {
	t.Parallel()

	expected := ResolveOptions{GitHubToken: "ghu_abc", AllowDeviceFlow: true}
	var got ResolveOptions

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ChatResponse{
			ID:    "resp_1",
			Model: "gpt-4o",
			Choices: []struct {
				Index   int     `json:"index"`
				Message Message `json:"message"`
				Reason  string  `json:"finish_reason"`
			}{
				{Index: 0, Message: Message{Role: "assistant", Content: "ok"}, Reason: "stop"},
			},
		})
	}))
	defer server.Close()

	client := &Client{
		httpClient:  server.Client(),
		model:       "gpt-4o",
		resolveOpts: expected,
		resolveToken: func(_ context.Context, opts ResolveOptions) (*StoredToken, error) {
			got = opts
			return &StoredToken{RuntimeToken: "rtok", BaseURL: server.URL}, nil
		},
	}

	conv := NewConversation()
	conv.AddUserMessage("hi")

	_, err := client.Chat(context.Background(), conv)
	require.NoError(t, err)
	assert.Equal(t, expected, got)
}
