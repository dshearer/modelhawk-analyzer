package copilot

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConversationSetOutputSchema_ValidatesAndSetsFormat(t *testing.T) {
	t.Parallel()

	conv := NewConversation()
	err := conv.SetOutputSchema("result", json.RawMessage(`{"type":"object"}`), true)
	require.NoError(t, err)
	require.NotNil(t, conv.ResponseFormat)
	require.NotNil(t, conv.ResponseFormat.JSONSchema)
	assert.Equal(t, "json_schema", conv.ResponseFormat.Type)
	assert.Equal(t, "result", conv.ResponseFormat.JSONSchema.Name)
	assert.True(t, conv.ResponseFormat.JSONSchema.Strict)
	assert.JSONEq(t, `{"type":"object"}`, string(conv.ResponseFormat.JSONSchema.Schema))

	conv.ClearOutputSchema()
	assert.Nil(t, conv.ResponseFormat)
}

func TestConversationSetOutputSchema_RejectsInvalidInputs(t *testing.T) {
	t.Parallel()

	conv := NewConversation()

	err := conv.SetOutputSchema("", json.RawMessage(`{"type":"object"}`), true)
	require.Error(t, err)
	assert.ErrorContains(t, err, "name is required")

	err = conv.SetOutputSchema("x", nil, true)
	require.Error(t, err)
	assert.ErrorContains(t, err, "JSON is required")

	err = conv.SetOutputSchema("x", json.RawMessage(`[]`), true)
	require.Error(t, err)
	assert.ErrorContains(t, err, "must be a JSON object")

	err = conv.SetOutputSchema("x", json.RawMessage(`{"type":"object"`), true)
	require.Error(t, err)
	assert.ErrorContains(t, err, "must be valid JSON")
}
