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
	client := NewClient((*sql.DB)(nil), WithHTTPClient(hc), WithModel("gpt-4.1"))

	assert.Same(t, hc, client.httpClient)
	assert.Equal(t, "gpt-4.1", client.model)
}

func TestClientChat_FallsBackToV1Path(t *testing.T) {
	t.Parallel()

	calls := make([]string, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		switch r.URL.Path {
		case "/chat/completions":
			http.Error(w, `{"error":"bad path"}`, http.StatusBadRequest)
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

	resp, err := client.Chat(context.Background(), ResolveOptions{}, conv)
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

	_, err := client.Chat(context.Background(), ResolveOptions{}, conv)
	require.Error(t, err)
	assert.ErrorContains(t, err, "/v1/chat/completions")
	assert.ErrorContains(t, err, "http 400")
	assert.ErrorContains(t, err, "invalid request")
}
