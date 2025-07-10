package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDebugConditionalAttribute(t *testing.T) {
	engine, _ := createTestEngine(t)

	template := `<div class="@if($completed) active @endif">Test</div>`

	require.NoError(t, engine.AddTemplate("test", template))

	// Get the compiled template to debug
	_, err := engine.getCompiledTemplate("test")
	require.NoError(t, err)

	// Get the blade template to check compiled code
	bladeTemplate := engine.templates["test"]

	t.Logf("Original Template: %s", template)
	t.Logf("Compiled Code: %s", bladeTemplate.CompiledCode)

	// Test with condition true
	data := map[string]interface{}{
		"Completed": true,
	}

	result, err := engine.Render("test", data)
	require.NoError(t, err)

	t.Logf("Result (true): %s", result)

	assert.Contains(t, result, "active")
	assert.Contains(t, result, "Test")

	// Test with condition false
	data = map[string]interface{}{
		"Completed": false,
	}

	result, err = engine.Render("test", data)
	require.NoError(t, err)

	t.Logf("Result (false): %s", result)

	assert.NotContains(t, result, "active")
	assert.Contains(t, result, "Test")
	assert.Contains(t, result, `class=""`)
}
