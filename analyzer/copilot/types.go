package copilot

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Message represents a single item in a chat conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Conversation is a helper container for message history.
type Conversation struct {
	Messages       []Message
	ResponseFormat *ChatResponseFormat
}

// NewConversation creates an empty conversation.
func NewConversation() *Conversation {
	return &Conversation{Messages: make([]Message, 0)}
}

// AddSystemMessage appends a system message.
func (c *Conversation) AddSystemMessage(content string) {
	c.Messages = append(c.Messages, Message{Role: "system", Content: content})
}

// AddUserMessage appends a user message.
func (c *Conversation) AddUserMessage(content string) {
	c.Messages = append(c.Messages, Message{Role: "user", Content: content})
}

// AddAssistantMessage appends an assistant message.
func (c *Conversation) AddAssistantMessage(content string) {
	c.Messages = append(c.Messages, Message{Role: "assistant", Content: content})
}

// SetOutputSchema configures a JSON schema-constrained response format.
func (c *Conversation) SetOutputSchema(name string, schema json.RawMessage, strict bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("output schema name is required")
	}
	if len(schema) == 0 {
		return fmt.Errorf("output schema JSON is required")
	}

	var parsed any
	if err := json.Unmarshal(schema, &parsed); err != nil {
		return fmt.Errorf("output schema must be valid JSON: %w", err)
	}
	if _, ok := parsed.(map[string]any); !ok {
		return fmt.Errorf("output schema must be a JSON object")
	}

	c.ResponseFormat = &ChatResponseFormat{
		Type: "json_schema",
		JSONSchema: &ChatResponseJSONSchema{
			Name:   name,
			Strict: strict,
			Schema: schema,
		},
	}
	return nil
}

// ClearOutputSchema removes any configured output schema.
func (c *Conversation) ClearOutputSchema() {
	c.ResponseFormat = nil
}

// ChatResponseFormat controls structured output behavior.
type ChatResponseFormat struct {
	Type       string                  `json:"type"`
	JSONSchema *ChatResponseJSONSchema `json:"json_schema,omitempty"`
}

// ChatResponseJSONSchema defines a JSON schema payload for structured output.
type ChatResponseJSONSchema struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict,omitempty"`
	Schema json.RawMessage `json:"schema"`
}

// ChatRequest is the payload sent to the Copilot OpenAI-compatible endpoint.
type ChatRequest struct {
	Model          string              `json:"model"`
	Messages       []Message           `json:"messages"`
	ResponseFormat *ChatResponseFormat `json:"response_format,omitempty"`
	Stream         bool                `json:"stream,omitempty"`
}

// ChatResponse is the normalized response from the endpoint.
type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int     `json:"index"`
		Message Message `json:"message"`
		Reason  string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}
