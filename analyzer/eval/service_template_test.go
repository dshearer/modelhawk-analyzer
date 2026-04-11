package eval

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEvalMessageUserMsgTemplate_RendersRulesAndMessage(t *testing.T) {
	t.Parallel()

	var b strings.Builder
	err := evalMessageUserMsgTemplate().Execute(&b, map[string]any{
		"Rules": []string{
			"Messages must always mention cats.",
			"Messages must never mention dogs.",
		},
		"Message": "I have a pet cat named Whiskers.",
	})
	require.NoError(t, err)

	expected := `BEGIN_RULES
1. Messages must always mention cats.
2. Messages must never mention dogs.
END_RULES

BEGIN_MESSAGE
I have a pet cat named Whiskers.
END_MESSAGE
`
	assert.Equal(t, expected, b.String())
}

func TestEvalMessageUserMsgTemplate_RendersEmptyRules(t *testing.T) {
	t.Parallel()

	var b strings.Builder
	err := evalMessageUserMsgTemplate().Execute(&b, map[string]any{
		"Rules":   []string{},
		"Message": "hello",
	})
	require.NoError(t, err)

	expected := `BEGIN_RULES
END_RULES

BEGIN_MESSAGE
hello
END_MESSAGE
`
	assert.Equal(t, expected, b.String())
}

func TestEvalMessageUserMsgTemplate_IsSingleton(t *testing.T) {
	t.Parallel()

	first := evalMessageUserMsgTemplate()
	second := evalMessageUserMsgTemplate()

	assert.Same(t, first, second)
}

func TestResponseSchema_IsObjectWithResultsArray(t *testing.T) {
	t.Parallel()

	var schema map[string]any
	err := json.Unmarshal(responseSchemaBytes(), &schema)
	require.NoError(t, err)

	assert.Equal(t, "object", schema["type"])

	props, ok := schema["properties"].(map[string]any)
	require.True(t, ok)

	results, ok := props["results"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "array", results["type"])
}
