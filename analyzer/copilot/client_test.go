package copilot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if got := resp.Choices[0].Message.Content; got != "hello" {
		t.Fatalf("unexpected content: %q", got)
	}
	if len(calls) != 2 {
		t.Fatalf("expected 2 calls, got %d (%v)", len(calls), calls)
	}
	if calls[0] != "/chat/completions" || calls[1] != "/v1/chat/completions" {
		t.Fatalf("unexpected path order: %v", calls)
	}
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
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "/v1/chat/completions") {
		t.Fatalf("expected final attempted path in error, got: %s", msg)
	}
	if !strings.Contains(msg, "http 400") {
		t.Fatalf("expected status code in error, got: %s", msg)
	}
	if !strings.Contains(msg, "invalid request") {
		t.Fatalf("expected body detail in error, got: %s", msg)
	}
}
