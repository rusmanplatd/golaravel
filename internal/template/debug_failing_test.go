package template

import (
	"testing"
)

func TestDebugFailingTemplateCompilation(t *testing.T) {
	engine := NewBladeEngine("", nil, false)

	// Use the exact template from the failing test but simpler
	template := `<li class="@if($task.Completed) completed @endif">
    {{ $task.Title }}
    @unless($task.Completed)
        <button class="btn-complete">Mark Complete</button>
    @endunless
</li>`

	t.Logf("Original template:\n%s", template)

	err := engine.AddTemplate("debug-failing", template)
	if err != nil {
		t.Fatalf("Failed to add template: %v", err)
	}

	// Get the compiled template
	bladeTemplate := engine.templates["debug-failing"]
	if bladeTemplate != nil {
		t.Logf("Blade template compiled code length: %d", len(bladeTemplate.CompiledCode))
		if bladeTemplate.CompiledCode != "" {
			t.Logf("Compiled code:\n%s", bladeTemplate.CompiledCode)
		}
	}

	// Try to render it
	data := map[string]interface{}{
		"task": map[string]interface{}{
			"Title":     "Test Task",
			"Completed": true,
		},
	}

	result, err := engine.Render("debug-failing", data)
	if err != nil {
		t.Logf("Render error: %v", err)
	} else {
		t.Logf("Render result: %q", result)
	}

	// Test with false value
	data2 := map[string]interface{}{
		"task": map[string]interface{}{
			"Title":     "Test Task 2",
			"Completed": false,
		},
	}

	result2, err2 := engine.Render("debug-failing", data2)
	if err2 != nil {
		t.Logf("Render error (false): %v", err2)
	} else {
		t.Logf("Render result (false): %q", result2)
	}
}

func TestDebugInlineDirective(t *testing.T) {
	engine := NewBladeEngine("", nil, false)

	// Test just the inline directive
	template := `<div class="@if($completed) active @endif">Test</div>`

	t.Logf("Original template: %s", template)

	err := engine.AddTemplate("inline-test", template)
	if err != nil {
		t.Fatalf("Failed to add template: %v", err)
	}

	// Check compiled code
	bladeTemplate := engine.templates["inline-test"]
	if bladeTemplate != nil {
		t.Logf("Compiled code: %s", bladeTemplate.CompiledCode)
	}

	// Test rendering
	data := map[string]interface{}{
		"completed": true,
	}

	result, err := engine.Render("inline-test", data)
	if err != nil {
		t.Logf("Render error: %v", err)
	} else {
		t.Logf("Render result: %q", result)
	}
}

func TestDebugManualInlineCompilation(t *testing.T) {
	engine := NewBladeEngine("", nil, false)
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	// Test the inline directive compilation step by step
	template := `<div class="@if($completed) active @endif">Test</div>`

	t.Logf("Original: %s", template)

	// Step by step compilation
	content := template

	// Step 1: Handle verbatim blocks
	content = compiler.handleVerbatimBlocks(content)
	t.Logf("After verbatim: %s", content)

	// Step 2: Handle once blocks
	content = compiler.handleOnceBlocks(content)
	t.Logf("After once: %s", content)

	// Step 3: Compile directives
	content = compiler.compileDirectives(content)
	t.Logf("After directives: %s", content)

	// Step 4: Compile components
	content = compiler.compileComponents(content)
	t.Logf("After components: %s", content)

	// Step 5: Compile echoes
	content = compiler.compileEchos(content)
	t.Logf("After echoes: %s", content)

	// Step 6: Compile variables
	content = compiler.compileVariables(content)
	t.Logf("After variables: %s", content)

	// Step 7: Restore verbatim
	content = compiler.restoreVerbatimContent(content)
	t.Logf("After restore: %s", content)

	// Step 8: Cleanup whitespace
	content = compiler.cleanupWhitespace(content)
	t.Logf("Final: %s", content)
}

func TestDebugForceCompilation(t *testing.T) {
	engine := NewBladeEngine("", nil, false)

	// Test just the inline directive
	template := `<div class="@if($completed) active @endif">Test</div>`

	t.Logf("Original template: %s", template)

	err := engine.AddTemplate("force-test", template)
	if err != nil {
		t.Fatalf("Failed to add template: %v", err)
	}

	// Check compiled code before rendering
	bladeTemplate := engine.templates["force-test"]
	if bladeTemplate != nil {
		t.Logf("Compiled code before render: %s", bladeTemplate.CompiledCode)
	}

	// Force compilation by getting the compiled template
	compiledTemplate, err := engine.getCompiledTemplate("force-test")
	if err != nil {
		t.Fatalf("Failed to get compiled template: %v", err)
	}

	t.Logf("Compiled template exists: %v", compiledTemplate != nil)

	// Check compiled code after getting compiled template
	if bladeTemplate != nil {
		t.Logf("Compiled code after getCompiledTemplate: %s", bladeTemplate.CompiledCode)
	}

	// Test rendering
	data := map[string]interface{}{
		"completed": true,
	}

	result, err := engine.Render("force-test", data)
	if err != nil {
		t.Logf("Render error: %v", err)
	} else {
		t.Logf("Render result: %q", result)
	}

	// Check compiled code after rendering
	if bladeTemplate != nil {
		t.Logf("Compiled code after render: %s", bladeTemplate.CompiledCode)
	}
}
