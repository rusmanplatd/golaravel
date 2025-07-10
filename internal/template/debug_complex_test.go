package template

import (
	"fmt"
	"html/template"
	"testing"
)

func TestDebugComplexTemplate(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test a simple auth directive first
	simpleTemplate := `@auth
<p>You are authenticated</p>
@endauth`

	fmt.Printf("Simple template: %s\n", simpleTemplate)

	err := engine.AddTemplate("simple-auth", simpleTemplate)
	if err != nil {
		fmt.Printf("Add template error: %v\n", err)
		return
	}

	// Check what the compiled template looks like
	bladeTemplate := engine.templates["simple-auth"]
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	compiled, err := compiler.compile(bladeTemplate)
	if err != nil {
		fmt.Printf("Compile error: %v\n", err)
		return
	}
	fmt.Printf("Compiled template: %s\n", compiled)

	// Try to render it
	result, err := engine.Render("simple-auth", map[string]interface{}{})
	if err != nil {
		fmt.Printf("Render error: %v\n", err)
	} else {
		fmt.Printf("Render result: %s\n", result)
	}
}

func TestDebugForelseDirective(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test @forelse directive
	forelseTemplate := `@forelse(.Items as $item)
<li>{{ $item }}</li>
@empty
<p>No items</p>
@endforelse`

	fmt.Printf("Forelse template: %s\n", forelseTemplate)

	err := engine.AddTemplate("forelse-test", forelseTemplate)
	if err != nil {
		fmt.Printf("Add template error: %v\n", err)
		return
	}

	// Check what the compiled template looks like
	bladeTemplate := engine.templates["forelse-test"]
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	compiled, err := compiler.compile(bladeTemplate)
	if err != nil {
		fmt.Printf("Compile error: %v\n", err)
		return
	}
	fmt.Printf("Compiled template: %s\n", compiled)

	// Try to render it with empty data
	result, err := engine.Render("forelse-test", map[string]interface{}{})
	if err != nil {
		fmt.Printf("Render error: %v\n", err)
	} else {
		fmt.Printf("Render result: %s\n", result)
	}
}

func TestDebugSwitchDirective(t *testing.T) {
	engine, _ := createTestEngine(t)

	// Test @switch directive
	switchTemplate := `@switch(.Status)
@case('active')
<span class="badge badge-success">Active</span>
@break
@case('pending')
<span class="badge badge-warning">Pending</span>
@break
@default
<span class="badge badge-secondary">Unknown</span>
@endswitch`

	fmt.Printf("Switch template: %s\n", switchTemplate)

	err := engine.AddTemplate("switch-test", switchTemplate)
	if err != nil {
		fmt.Printf("Add template error: %v\n", err)
		return
	}

	// Check what the compiled template looks like
	bladeTemplate := engine.templates["switch-test"]
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	compiled, err := compiler.compile(bladeTemplate)
	if err != nil {
		fmt.Printf("Compile error: %v\n", err)
		return
	}
	fmt.Printf("Compiled template: %s\n", compiled)

	// Test the compiled template directly with Go template engine
	goTemplate := template.New("test").Funcs(engine.functions)
	_, parseErr := goTemplate.Parse(compiled)
	if parseErr != nil {
		fmt.Printf("Go template parse error: %v\n", parseErr)
	} else {
		fmt.Printf("Go template parsed successfully\n")
	}

	// Try to render it
	result, err := engine.Render("switch-test", map[string]interface{}{"Status": "active"})
	if err != nil {
		fmt.Printf("Render error: %v\n", err)
	} else {
		fmt.Printf("Render result: %s\n", result)
	}
}

func TestDebugSwitchDirectiveStep(t *testing.T) {
	engine, _ := createTestEngine(t)
	compiler := &BladeCompiler{engine: engine}
	compiler.registerDirectives()

	// Test each directive individually
	fmt.Printf("@switch(.Status): %q\n", compiler.compileSwitch(".Status", ""))
	fmt.Printf("@case('active'): %q\n", compiler.compileCase("'active'", ""))
	fmt.Printf("@break: %q\n", compiler.compileBreak("", ""))
	fmt.Printf("@default: %q\n", compiler.compileDefault("", ""))
	fmt.Printf("@endswitch: %q\n", compiler.compileEndSwitch("", ""))
}
