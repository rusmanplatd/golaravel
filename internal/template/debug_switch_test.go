package template

import (
	"testing"
)

func TestDebugSwitchIssue(t *testing.T) {
	engine := NewBladeEngine("", nil, false)

	// Simple switch test
	simpleSwitch := `@switch($status)
@case('active')
Active
@break
@case('inactive')
Inactive
@break
@default
Unknown
@endswitch`

	t.Logf("Original template:\n%s", simpleSwitch)

	err := engine.AddTemplate("simple-switch", simpleSwitch)
	if err != nil {
		t.Fatalf("Failed to add template: %v", err)
	}

	// Get the compiled template to inspect it
	compiled, exists := engine.templates["simple-switch"]
	if !exists {
		t.Fatal("Template not found in templates")
	}

	t.Logf("Compiled template:\n%s", compiled.CompiledCode)

	// Test data
	data := map[string]interface{}{
		"status": "active",
	}

	result, err := engine.Render("simple-switch", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	t.Logf("Render result:\n%s", result)
}

func TestDebugSwitchStep(t *testing.T) {
	engine := NewBladeEngine("", nil, false)

	// Test each part of the switch statement individually
	tests := []struct {
		name     string
		template string
	}{
		{"switch-only", "@switch($status)"},
		{"case-only", "@case('active')"},
		{"break-only", "@break"},
		{"default-only", "@default"},
		{"endswitch-only", "@endswitch"},
		{"simple-switch", "@switch($status)\n@case('active')\nActive\n@endswitch"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := engine.AddTemplate(test.name, test.template)
			if err != nil {
				t.Fatalf("Failed to add template %s: %v", test.name, err)
			}

			compiled, exists := engine.templates[test.name]
			if !exists {
				t.Fatal("Template not found")
			}

			t.Logf("Template: %s", test.template)
			t.Logf("Compiled: %s", compiled.CompiledCode)
		})
	}
}

func TestDebugSwitchWithDotNotation(t *testing.T) {
	engine := NewBladeEngine("", nil, false)

	// Switch with dot notation like in the failing test
	dotSwitch := `@switch($project.Status)
@case('active')
Active
@break
@case('inactive')
Inactive
@break
@default
Unknown
@endswitch`

	err := engine.AddTemplate("dot-switch", dotSwitch)
	if err != nil {
		t.Fatalf("Failed to add template: %v", err)
	}

	// Get the compiled template to inspect it
	compiled, exists := engine.templates["dot-switch"]
	if !exists {
		t.Fatal("Template not found in templates")
	}

	t.Logf("Original template:\n%s", dotSwitch)
	t.Logf("Compiled template:\n%s", compiled.CompiledCode)

	// Test data
	data := map[string]interface{}{
		"project": map[string]interface{}{
			"Status": "active",
		},
	}

	result, err := engine.Render("dot-switch", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	t.Logf("Render result:\n%s", result)
}
