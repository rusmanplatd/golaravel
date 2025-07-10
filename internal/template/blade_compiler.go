package template

import (
	"crypto/md5"
	"fmt"
	"regexp"
	"strings"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// compile compiles a Blade template to Go template syntax
func (c *BladeCompiler) compile(template *BladeTemplate) (string, error) {
	content := template.Content

	// Initialize source map if enabled
	if c.engine.compilerOpts.SourceMaps {
		c.initializeSourceMap(template)
	}

	// Step 0: Handle special blocks first (verbatim, once)
	content = c.handleVerbatimBlocks(content)
	content = c.handleOnceBlocks(content)

	// Step 1: Handle template inheritance - REMOVED as it should be handled at engine level
	// Template inheritance is handled by the engine's buildInheritedTemplate method

	// Step 2: Compile Blade directives (this now also handles echoes within directives)
	content = c.compileDirectives(content)

	// Step 3: Compile Blade components
	content = c.compileComponents(content)

	// Step 4: Compile remaining Blade echo statements (outside of directives)
	content = c.compileEchos(content)

	// Step 5: Compile PHP-style variables to Go template variables
	content = c.compileVariables(content)

	// Step 6: Restore verbatim content
	content = c.restoreVerbatimContent(content)

	// Step 7: Apply compiler optimizations
	if c.engine.compilerOpts.OptimizeOutput {
		content = c.optimizeOutput(content)
	}

	// Step 8: Minify output if enabled
	if c.engine.compilerOpts.MinifyOutput {
		content = c.minifyOutput(content)
	}

	// Step 9: Clean up and format
	content = c.cleanupWhitespace(content)

	// Step 10: Build source map
	if c.engine.compilerOpts.SourceMaps {
		c.buildSourceMap(template, content)
	}

	return content, nil
}

// initializeSourceMap initializes source mapping for the template
func (c *BladeCompiler) initializeSourceMap(template *BladeTemplate) {
	if template.LineMap == nil {
		template.LineMap = make(map[int]int)
	}

	// Initialize with 1:1 mapping
	lines := strings.Split(template.Content, "\n")
	for i := range lines {
		template.LineMap[i+1] = i + 1
	}
}

// buildSourceMap builds the final source map after compilation
func (c *BladeCompiler) buildSourceMap(template *BladeTemplate, compiledContent string) {
	// This is a simplified source map implementation
	// In a real implementation, you'd track line transformations throughout compilation
	compiledLines := strings.Split(compiledContent, "\n")

	// Update line map based on compiled content
	for i := range compiledLines {
		// Simple mapping - in practice, this would be more sophisticated
		if i+1 < len(template.LineMap) {
			template.LineMap[i+1] = i + 1
		}
	}
}

// optimizeOutput applies various optimizations to the compiled template
func (c *BladeCompiler) optimizeOutput(content string) string {
	// Remove redundant template calls
	content = c.removeRedundantCalls(content)

	// Optimize variable access
	content = c.optimizeVariableAccess(content)

	// Combine adjacent static content
	content = c.combineStaticContent(content)

	return content
}

// removeRedundantCalls removes redundant template function calls
func (c *BladeCompiler) removeRedundantCalls(content string) string {
	// Remove duplicate template calls - simplified approach without backreferences
	templateCallRegex := regexp.MustCompile(`\{\{template "[^"]+"\}\}\s*\{\{template "[^"]+"\}\}`)

	// Keep removing duplicates until no more found
	for templateCallRegex.MatchString(content) {
		content = templateCallRegex.ReplaceAllStringFunc(content, func(match string) string {
			// Split and return first occurrence
			calls := strings.Split(match, "}}{{template")
			if len(calls) >= 2 {
				return calls[0] + "}}"
			}
			return match
		})
	}

	return content
}

// optimizeVariableAccess optimizes variable access patterns
func (c *BladeCompiler) optimizeVariableAccess(content string) string {
	// Optimize repeated variable access
	// This is a simplified optimization
	return content
}

// combineStaticContent combines adjacent static content blocks
func (c *BladeCompiler) combineStaticContent(content string) string {
	// Combine adjacent static HTML content
	staticContentRegex := regexp.MustCompile(`>\s*<`)
	content = staticContentRegex.ReplaceAllString(content, "><")

	return content
}

// minifyOutput minifies the template output
func (c *BladeCompiler) minifyOutput(content string) string {
	if !c.engine.compilerOpts.MinifyOutput {
		return content
	}

	// Remove extra whitespace
	content = regexp.MustCompile(`\s+`).ReplaceAllString(content, " ")

	// Remove whitespace around template tags
	content = regexp.MustCompile(`\s*\{\{\s*`).ReplaceAllString(content, "{{")
	content = regexp.MustCompile(`\s*\}\}\s*`).ReplaceAllString(content, "}}")

	// Remove comments if not preserving them
	if !c.engine.compilerOpts.PreserveComments {
		content = regexp.MustCompile(`<!--.*?-->`).ReplaceAllString(content, "")
	}

	return content
}

// registerDirectives registers all Blade directive compilers
func (c *BladeCompiler) registerDirectives() {
	c.directives = map[string]DirectiveCompiler{
		// Control structures
		"if":        c.compileIf,
		"elseif":    c.compileElseIf,
		"else":      c.compileElse,
		"endif":     c.compileEndIf,
		"unless":    c.compileUnless,
		"endunless": c.compileEndUnless,

		// Switch statements
		"switch":    c.compileSwitch,
		"case":      c.compileCase,
		"default":   c.compileDefault,
		"endswitch": c.compileEndSwitch,

		// Loops
		"foreach":    c.compileForeach,
		"endforeach": c.compileEndForeach,
		"for":        c.compileFor,
		"endfor":     c.compileEndFor,
		"while":      c.compileWhile,
		"endwhile":   c.compileEndWhile,
		"forelse":    c.compileForelse,
		"endforelse": c.compileEndForelse,
		"empty":      c.compileEmpty,

		// Loop controls
		"break":    c.compileBreak,
		"continue": c.compileContinue,

		// Template inheritance
		"extends":    c.compileExtends,
		"section":    c.compileSection,
		"endsection": c.compileEndSection,
		"yield":      c.compileYield,
		"parent":     c.compileParent,
		"show":       c.compileShow,
		"stop":       c.compileStop,
		"overwrite":  c.compileOverwrite,

		// Components and slots
		"component":    c.compileComponent,
		"endcomponent": c.compileEndComponent,
		"slot":         c.compileSlot,
		"endslot":      c.compileEndSlot,

		// Includes
		"include":       c.compileInclude,
		"includeIf":     c.compileIncludeIf,
		"includeWhen":   c.compileIncludeWhen,
		"includeUnless": c.compileIncludeUnless,
		"includeFirst":  c.compileIncludeFirst,

		// Authentication
		"auth":     c.compileAuth,
		"endauth":  c.compileEndAuth,
		"guest":    c.compileGuest,
		"endguest": c.compileEndGuest,

		// Environment
		"production":    c.compileProduction,
		"endproduction": c.compileEndProduction,
		"env":           c.compileEnv,
		"endenv":        c.compileEndEnv,

		// Conditionals
		"isset":    c.compileIsset,
		"endisset": c.compileEndIsset,
		"endempty": c.compileEndEmpty,

		// Errors
		"error":    c.compileError,
		"enderror": c.compileEndError,

		// CSRF
		"csrf":   c.compileCSRF,
		"method": c.compileMethod,

		// Stack
		"stack":      c.compileStack,
		"push":       c.compilePush,
		"endpush":    c.compileEndPush,
		"prepend":    c.compilePrepend,
		"endprepend": c.compileEndPrepend,

		// JSON
		"json": c.compileJSON,

		// Authorization
		"can":       c.compileCan,
		"endcan":    c.compileEndCan,
		"cannot":    c.compileCannot,
		"endcannot": c.compileEndCannot,

		// Miscellaneous
		"dd":   c.compileDD,
		"dump": c.compileDump,

		// New Laravel-like directives
		"hasSection":     c.compileHasSection,
		"sectionMissing": c.compileSectionMissing,
		"yieldContent":   c.compileYieldContent,
		"lang":           c.compileLang,
		"choice":         c.compileChoice,
		"class":          c.compileClass,
		"style":          c.compileStyle,
		"selected":       c.compileSelected,
		"checked":        c.compileChecked,
		"disabled":       c.compileDisabled,
		"readonly":       c.compileReadonly,
		"required":       c.compileRequired,
		"old":            c.compileOld,
		"csrf_token":     c.compileCSRFToken,
		"csrf_field":     c.compileCSRFField,
		"method_field":   c.compileMethodField,
		"vite":           c.compileVite,
		"asset":          c.compileAsset,
		"route":          c.compileRoute,
		"url":            c.compileURL,
		"config":         c.compileConfig,
		"envVar":         c.compileEnvVar,
		"session":        c.compileSession,
		"once":           c.compileOnce,
		"endonce":        c.compileEndOnce,
		"php":            c.compilePHP,
		"endphp":         c.compileEndPHP,
		"verbatim":       c.compileVerbatim,
		"endverbatim":    c.compileEndVerbatim,
	}
}

// compileInheritance handles template inheritance
func (c *BladeCompiler) compileInheritance(template *BladeTemplate, content string) string {
	// For templates that extend others, we need to build the inheritance chain
	// This is handled in the engine's buildInheritanceChain method
	return content
}

// compileDirectives compiles all Blade directives
func (c *BladeCompiler) compileDirectives(content string) string {
	// First handle conditional attributes (like class="@if(...) active @endif")
	content = c.compileConditionalAttributes(content)

	// Then handle block directives that need special content processing
	content = c.compileBlockDirectives(content)

	// Then handle all other directives in a specific order for proper precedence
	directiveOrder := []string{
		// Comments first
		"php", "endphp",
		"verbatim", "endverbatim",
		"once", "endonce",

		// Control structures
		"if", "elseif", "else", "endif",
		"unless", "endunless",
		"switch", "case", "default", "endswitch",

		// Loops (only non-block ones, as block ones are already handled)
		"for", "endfor",
		"while", "endwhile",
		"break", "continue",
		"empty", "endempty",

		// Template inheritance - IMPORTANT: These should be processed
		"extends", "section", "endsection", "yield", "parent", "show", "stop", "overwrite",
		"hasSection", "sectionMissing", "yieldContent",

		// Components and slots
		"component", "endcomponent", "slot", "endslot",

		// Includes
		"include", "includeIf", "includeWhen", "includeUnless", "includeFirst",

		// Authentication
		"auth", "endauth", "guest", "endguest",

		// Environment
		"production", "endproduction", "env", "endenv",

		// Conditionals
		"isset", "endisset",

		// Errors
		"error", "enderror",

		// CSRF
		"csrf", "method", "csrf_token", "csrf_field", "method_field",

		// Stack
		"stack", "push", "endpush", "prepend", "endprepend",

		// JSON
		"json",

		// Authorization (process longer names first to avoid partial matches)
		"cannot", "endcannot", "can", "endcan",

		// Form helpers
		"selected", "checked", "disabled", "readonly", "required", "old",

		// Laravel helpers
		"lang", "choice", "class", "style", "vite", "asset", "route", "url", "config", "envVar", "session",

		// Miscellaneous
		"dd", "dump",
	}

	for _, directiveName := range directiveOrder {
		if compiler, exists := c.directives[directiveName]; exists {
			// Skip block directives as they're already handled
			if c.isBlockDirective(directiveName) {
				continue
			}
			content = c.processDirective(content, directiveName, compiler)
		}
	}

	// Process custom directives from DirectiveManager
	if c.engine.directivesMgr != nil {
		content = c.engine.directivesMgr.CompileDirectives(content)
	}

	return content
}

// isBlockDirective checks if a directive is a block directive that needs special handling
func (c *BladeCompiler) isBlockDirective(directiveName string) bool {
	blockDirectives := map[string]bool{
		"foreach":    true,
		"endforeach": true,
		"forelse":    true,
		"endforelse": true,
		"switch":     true,
		"case":       true,
		"default":    true,
		"endswitch":  true,
		"break":      true,
	}
	return blockDirectives[directiveName]
}

// compileBlockDirectives handles block directives like foreach that need content processing
func (c *BladeCompiler) compileBlockDirectives(content string) string {
	// Handle @foreach...@endforeach blocks
	foreachRegex := regexp.MustCompile(`(?s)@foreach\s*\(([^)]+)\)(.*?)@endforeach`)
	content = foreachRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := foreachRegex.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		args := strings.TrimSpace(matches[1])
		blockContent := matches[2]

		// Compile the foreach directive to set up loop variables
		startTag := c.compileForeach(args, "")

		// Now compile echoes, conditional attributes, and other directives within the block content with loop variable context
		blockContent = c.compileConditionalAttributes(blockContent)
		blockContent = c.compileEchos(blockContent)
		blockContent = c.compileSwitchStatementsInBlock(blockContent)

		// Process other directives that might use loop variables (if, unless, etc.)
		blockContent = c.processDirective(blockContent, "if", c.compileIf)
		blockContent = c.processDirective(blockContent, "unless", c.compileUnless)
		blockContent = c.processDirective(blockContent, "isset", c.compileIsset)

		// Recursively process nested block directives (foreach, forelse) within this block
		blockContent = c.compileBlockDirectives(blockContent)

		// Compile the end directive and clear loop variables
		endTag := c.compileEndForeach("", "")

		return startTag + blockContent + endTag
	})

	// Handle @forelse...@endforelse blocks similarly
	forelseRegex := regexp.MustCompile(`(?s)@forelse\s*\(([^)]+)\)(.*?)@endforelse`)
	content = forelseRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := forelseRegex.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		args := strings.TrimSpace(matches[1])
		blockContent := matches[2]

		// Compile the forelse directive to set up loop variables
		startTag := c.compileForelse(args, "")

		// Now compile echoes, conditional attributes, and other directives within the block content with loop variable context
		blockContent = c.compileConditionalAttributes(blockContent)
		blockContent = c.compileEchos(blockContent)
		blockContent = c.compileSwitchStatementsInBlock(blockContent)

		// Process other directives that might use loop variables (if, unless, etc.)
		blockContent = c.processDirective(blockContent, "if", c.compileIf)
		blockContent = c.processDirective(blockContent, "unless", c.compileUnless)
		blockContent = c.processDirective(blockContent, "isset", c.compileIsset)

		// Recursively process nested block directives (foreach, forelse) within this block
		blockContent = c.compileBlockDirectives(blockContent)

		// Compile the end directive and clear loop variables
		endTag := c.compileEndForelse("", "")

		return startTag + blockContent + endTag
	})

	// Handle @switch...@endswitch blocks that are NOT inside loops
	switchRegex := regexp.MustCompile(`(?s)@switch\s*\(([^)]+)\)(.*?)@endswitch`)
	content = switchRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := switchRegex.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		args := strings.TrimSpace(matches[1])
		blockContent := matches[2]

		// Initialize switch context
		c.switchVariable = c.convertPHPVariableToGo(args)
		c.switchCaseHandled = false

		// Process the block content to handle @case, @default, and @break directives
		blockContent = c.compileSwitchBlock(blockContent)

		// Clear switch context
		c.switchVariable = ""
		c.switchCaseHandled = false

		return blockContent + "{{end}}"
	})

	return content
}

// compileSwitchStatementsInBlock handles switch statements within foreach/forelse blocks
func (c *BladeCompiler) compileSwitchStatementsInBlock(content string) string {
	// Handle @switch...@endswitch blocks within loop contexts
	switchRegex := regexp.MustCompile(`(?s)@switch\s*\(([^)]+)\)(.*?)@endswitch`)
	return switchRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := switchRegex.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		args := strings.TrimSpace(matches[1])
		blockContent := matches[2]

		// Initialize switch context - this will use current loop variable context
		c.switchVariable = c.convertPHPVariableToGo(args)
		c.switchCaseHandled = false

		// Process the block content to handle @case, @default, and @break directives
		blockContent = c.compileSwitchBlock(blockContent)

		// Clear switch context
		c.switchVariable = ""
		c.switchCaseHandled = false

		return blockContent + "{{end}}"
	})
}

// compileSwitchBlock processes the content within a switch statement
func (c *BladeCompiler) compileSwitchBlock(content string) string {
	// First, handle @case directives
	caseRegex := regexp.MustCompile(`@case\s*\(([^)]+)\)`)
	content = caseRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := caseRegex.FindStringSubmatch(match)
		if len(matches) != 2 {
			return match
		}

		args := strings.TrimSpace(matches[1])
		condition := c.convertPHPVariableToGo(args)

		if !c.switchCaseHandled {
			c.switchCaseHandled = true
			return fmt.Sprintf("{{if eq %s %s}}", c.switchVariable, condition)
		} else {
			return fmt.Sprintf("{{else if eq %s %s}}", c.switchVariable, condition)
		}
	})

	// Handle @default directive
	defaultRegex := regexp.MustCompile(`@default`)
	content = defaultRegex.ReplaceAllStringFunc(content, func(match string) string {
		if c.switchCaseHandled {
			return "{{else}}"
		} else {
			return "{{/* DEFAULT_WITHOUT_CASES */}}"
		}
	})

	// Remove @break directives (Go templates don't support break)
	breakRegex := regexp.MustCompile(`@break`)
	content = breakRegex.ReplaceAllString(content, "")

	// Compile echoes and other directives within the switch block
	content = c.compileEchos(content)

	return content
}

// processDirective processes a specific directive in the content
func (c *BladeCompiler) processDirective(content, directiveName string, compiler DirectiveCompiler) string {
	// Pattern to match @directiveName or @directiveName(args)
	// Improved regex that handles balanced parentheses and various argument formats
	pattern := fmt.Sprintf(`@%s(?:\s*\(([^()]*(?:\([^()]*\)[^()]*)*)\))?`, regexp.QuoteMeta(directiveName))
	re := regexp.MustCompile(pattern)

	return re.ReplaceAllStringFunc(content, func(match string) string {
		var args string

		// Use the capture group from the regex
		submatch := re.FindStringSubmatch(match)
		if len(submatch) > 1 && submatch[1] != "" {
			args = strings.TrimSpace(submatch[1])
		}

		// Call the compiler
		compiled := compiler(args, "")

		// Debug logging for troubleshooting
		if c.engine.debug && c.engine.logger != nil {
			c.engine.logger.Debug("Compiled directive",
				logger.String("directive", directiveName),
				logger.String("args", args),
				logger.String("original", match),
				logger.String("compiled", compiled))
		}

		return compiled
	})
}

// Control structure compilers

func (c *BladeCompiler) compileIf(args string, content string) string {
	if args == "" {
		return "{{if .}}"
	}
	condition := c.convertPHPConditionToGo(args)
	return fmt.Sprintf("{{if %s}}", condition)
}

func (c *BladeCompiler) compileElseIf(args string, content string) string {
	if args == "" {
		return "{{else if .}}"
	}
	condition := c.convertPHPConditionToGo(args)
	return fmt.Sprintf("{{else if %s}}", condition)
}

func (c *BladeCompiler) compileElse(args string, content string) string {
	return "{{else}}"
}

func (c *BladeCompiler) compileEndIf(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileUnless(args string, content string) string {
	if args == "" {
		return "{{if not .}}"
	}
	condition := c.convertPHPConditionToGo(args)
	return fmt.Sprintf("{{if not (%s)}}", condition)
}

func (c *BladeCompiler) compileEndUnless(args string, content string) string {
	return "{{end}}"
}

// Switch compilers

func (c *BladeCompiler) compileSwitch(args string, content string) string {
	// Store the switch variable for case comparisons
	c.switchVariable = c.convertPHPVariableToGo(args)
	c.switchCaseHandled = false
	return "" // No output needed for switch start
}

func (c *BladeCompiler) compileCase(args string, content string) string {
	if c.switchVariable == "" {
		return "{{/* INVALID_CASE */}}"
	}

	condition := c.convertPHPVariableToGo(args)

	if !c.switchCaseHandled {
		c.switchCaseHandled = true
		return fmt.Sprintf("{{if eq %s %s}}", c.switchVariable, condition)
	} else {
		return fmt.Sprintf("{{else if eq %s %s}}", c.switchVariable, condition)
	}
}

func (c *BladeCompiler) compileDefault(args string, content string) string {
	if c.switchCaseHandled {
		return "{{else}}"
	} else {
		return "{{/* DEFAULT_WITHOUT_CASES */}}"
	}
}

func (c *BladeCompiler) compileEndSwitch(args string, content string) string {
	// Clear switch context
	c.switchVariable = ""
	c.switchCaseHandled = false
	return "{{end}}"
}

// Loop compilers

func (c *BladeCompiler) compileForeach(args string, content string) string {
	if args == "" {
		return "{{range .}}"
	}

	// Parse @foreach($array as $item) or @foreach($array as $key => $value)
	args = strings.TrimSpace(args)

	// Handle different foreach patterns
	if strings.Contains(args, " as ") {
		parts := strings.Split(args, " as ")
		if len(parts) != 2 {
			return "{{/* Invalid foreach syntax */}}"
		}

		arrayVar := strings.TrimSpace(parts[0])
		itemPart := strings.TrimSpace(parts[1])

		// Convert array variable from PHP to Go
		goArrayVar := c.convertPHPVariableToGo(arrayVar)

		// Handle key => value syntax
		if strings.Contains(itemPart, " => ") {
			keyValueParts := strings.Split(itemPart, " => ")
			if len(keyValueParts) == 2 {
				keyVar := strings.TrimSpace(keyValueParts[0])
				valueVar := strings.TrimSpace(keyValueParts[1])

				// Remove $ from variables
				keyVar = strings.TrimPrefix(keyVar, "$")
				valueVar = strings.TrimPrefix(valueVar, "$")

				// Store loop variables for context-aware conversion
				c.loopVariables = map[string]string{
					"$" + keyVar:   "$" + keyVar,
					"$" + valueVar: "$" + valueVar,
				}

				return fmt.Sprintf("{{range $%s, $%s := %s}}", keyVar, valueVar, goArrayVar)
			}
		} else {
			// Simple $item syntax - use simple range where current item is accessible as .
			itemVar := strings.TrimPrefix(itemPart, "$")

			// Store loop variable for context-aware conversion using stack
			newVariables := map[string]string{
				"$" + itemVar: ".",
			}
			c.pushLoopVariables(newVariables)

			return fmt.Sprintf("{{range %s}}", goArrayVar)
		}
	}

	return "{{/* Invalid foreach syntax */}}"
}

func (c *BladeCompiler) compileEndForeach(args string, content string) string {
	// Pop loop variables when exiting foreach
	c.popLoopVariables()
	return "{{end}}"
}

func (c *BladeCompiler) compileFor(args string, content string) string {
	// Convert PHP for loop to Go template range
	// Parse: $i = 0; $i < 10; $i++
	if args == "" {
		return "{{range seq 0 10}}"
	}

	// Try to parse PHP for loop syntax
	parts := strings.Split(args, ";")
	if len(parts) == 3 {
		// Extract start, condition, and increment
		start := strings.TrimSpace(parts[0])
		condition := strings.TrimSpace(parts[1])
		_ = strings.TrimSpace(parts[2]) // increment - not used in Go template conversion

		// Simple parsing for common patterns like $i = 0; $i < 10; $i++
		if strings.Contains(start, "=") && strings.Contains(condition, "<") {
			startParts := strings.Split(start, "=")
			if len(startParts) == 2 {
				startValue := strings.TrimSpace(startParts[1])

				conditionParts := strings.Split(condition, "<")
				if len(conditionParts) == 2 {
					endValue := strings.TrimSpace(conditionParts[1])
					return fmt.Sprintf("{{range seq %s %s}}", startValue, endValue)
				}
			}
		}
	}

	// Fallback to simple range
	return "{{range seq 0 10}}"
}

func (c *BladeCompiler) compileEndFor(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileWhile(args string, content string) string {
	// Go templates don't have while loops, convert to conditional range
	if args == "" {
		return "{{if .}}"
	}

	condition := c.convertPHPConditionToGo(args)
	// Use a conditional approach since Go templates don't have while loops
	return fmt.Sprintf("{{if %s}}{{/* while loop - check condition in template */}}", condition)
}

func (c *BladeCompiler) compileEndWhile(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileForelse(args string, content string) string {
	// Parse $items as $item or $items as $key => $value
	if strings.Contains(args, " as ") {
		parts := strings.Split(args, " as ")
		if len(parts) == 2 {
			collection := strings.TrimSpace(parts[0])
			variable := strings.TrimSpace(parts[1])

			collection = c.convertPHPVariableToGo(collection)

			if strings.Contains(variable, " => ") {
				// Key-value iteration: $items as $key => $value
				keyValue := strings.Split(variable, " => ")
				if len(keyValue) == 2 {
					key := strings.TrimSpace(strings.TrimPrefix(keyValue[0], "$"))
					value := strings.TrimSpace(strings.TrimPrefix(keyValue[1], "$"))

					// Store loop variables for context-aware conversion
					c.loopVariables = map[string]string{
						"$" + key:   "$" + key,
						"$" + value: "$" + value,
					}

					return fmt.Sprintf("{{range $%s, $%s := %s}}", key, value, collection)
				}
			} else {
				// Simple iteration: $items as $item
				value := strings.TrimSpace(strings.TrimPrefix(variable, "$"))

				// Store loop variable for context-aware conversion using stack
				newVariables := map[string]string{
					"$" + value: ".",
				}
				c.pushLoopVariables(newVariables)

				return fmt.Sprintf("{{range %s}}", collection)
			}
		}
	}
	return "{{range .}}"
}

func (c *BladeCompiler) compileEndForelse(args string, content string) string {
	// Clear loop variables when exiting forelse
	c.loopVariables = nil
	return "{{end}}"
}

func (c *BladeCompiler) compileEmpty(args string, content string) string {
	return "{{else}}"
}

func (c *BladeCompiler) compileBreak(args string, content string) string {
	// Go templates don't have break statements, so remove them entirely
	return ""
}

func (c *BladeCompiler) compileContinue(args string, content string) string {
	// Go templates don't have continue statements, so remove them entirely
	return ""
}

// Template inheritance compilers

func (c *BladeCompiler) compileExtends(args string, content string) string {
	// @extends is handled during template loading and inheritance building
	// Return a placeholder that can be processed by the engine
	if args == "" {
		return "{{/* LAYOUT_PLACEHOLDER */}}"
	}
	layoutName := strings.Trim(args, `"' `)
	return fmt.Sprintf("{{/* LAYOUT_%s */}}", layoutName)
}

func (c *BladeCompiler) compileSection(args string, content string) string {
	// Parse section arguments - can be @section('name') or @section('name', 'content')
	if args == "" {
		return ""
	}

	// Handle both quoted and unquoted section names
	sectionName := strings.Trim(args, `"' `)

	// Check if it's an inline section: @section('name', 'content')
	if strings.Contains(args, ",") {
		parts := strings.SplitN(args, ",", 2)
		if len(parts) == 2 {
			sectionName = strings.Trim(parts[0], `"' `)
			sectionContent := strings.Trim(parts[1], `"' `)
			// For inline sections, return the content directly
			return fmt.Sprintf(`{{define "%s"}}%s{{end}}`, sectionName, sectionContent)
		}
	}

	// For block sections, return the opening define
	return fmt.Sprintf(`{{define "%s"}}`, sectionName)
}

func (c *BladeCompiler) compileEndSection(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileYield(args string, content string) string {
	sectionName := strings.Trim(args, `"'`)
	return fmt.Sprintf(`{{template "%s" .}}`, sectionName)
}

func (c *BladeCompiler) compileParent(args string, content string) string {
	// @parent is handled during inheritance building
	// For now, we'll leave a placeholder that can be processed later
	return "{{/* PARENT_PLACEHOLDER */}}"
}

func (c *BladeCompiler) compileShow(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileStop(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileOverwrite(args string, content string) string {
	return "{{end}}"
}

// Component compilers

func (c *BladeCompiler) compileComponent(args string, content string) string {
	componentName := strings.Trim(args, `"' `)
	return fmt.Sprintf(`{{component "%s" .}}`, componentName)
}

func (c *BladeCompiler) compileEndComponent(args string, content string) string {
	return "{{endcomponent}}"
}

func (c *BladeCompiler) compileSlot(args string, content string) string {
	slotName := strings.Trim(args, `"' `)
	return fmt.Sprintf(`{{slot "%s" .}}`, slotName)
}

func (c *BladeCompiler) compileEndSlot(args string, content string) string {
	return "{{endslot}}"
}

// Include compilers

func (c *BladeCompiler) compileInclude(args string, content string) string {
	parts := strings.Split(args, ",")
	templateName := strings.Trim(parts[0], `"' `)

	if len(parts) > 1 {
		// Include with data
		data := strings.TrimSpace(parts[1])
		return fmt.Sprintf(`{{template "%s" %s}}`, templateName, c.convertPHPVariableToGo(data))
	}

	return fmt.Sprintf(`{{template "%s" .}}`, templateName)
}

func (c *BladeCompiler) compileIncludeIf(args string, content string) string {
	parts := strings.Split(args, ",")
	if len(parts) >= 2 {
		condition := strings.TrimSpace(parts[0])
		templateName := strings.Trim(parts[1], `"' `)

		goCondition := c.convertPHPConditionToGo(condition)
		return fmt.Sprintf(`{{if %s}}{{template "%s" .}}{{end}}`, goCondition, templateName)
	}
	return ""
}

func (c *BladeCompiler) compileIncludeWhen(args string, content string) string {
	return c.compileIncludeIf(args, content)
}

func (c *BladeCompiler) compileIncludeUnless(args string, content string) string {
	parts := strings.Split(args, ",")
	if len(parts) >= 2 {
		condition := strings.TrimSpace(parts[0])
		templateName := strings.Trim(parts[1], `"' `)

		goCondition := c.convertPHPConditionToGo(condition)
		return fmt.Sprintf(`{{if not %s}}{{template "%s" .}}{{end}}`, goCondition, templateName)
	}
	return ""
}

func (c *BladeCompiler) compileIncludeFirst(args string, content string) string {
	// Simplified implementation - just include the first template
	templates := strings.Split(args, ",")
	if len(templates) > 0 {
		templateName := strings.Trim(templates[0], `"' `)
		return fmt.Sprintf(`{{template "%s" .}}`, templateName)
	}
	return ""
}

// Authentication compilers

func (c *BladeCompiler) compileAuth(args string, content string) string {
	if args == "" {
		return "{{if auth}}"
	}
	guard := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{if auth \"%s\"}}", guard)
}

func (c *BladeCompiler) compileEndAuth(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileGuest(args string, content string) string {
	if args == "" {
		return "{{if guest}}"
	}
	guard := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{if guest \"%s\"}}", guard)
}

func (c *BladeCompiler) compileEndGuest(args string, content string) string {
	return "{{end}}"
}

// Environment compilers

func (c *BladeCompiler) compileProduction(args string, content string) string {
	return `{{if eq .env "production"}}`
}

func (c *BladeCompiler) compileEndProduction(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileEnv(args string, content string) string {
	environments := strings.Split(args, ",")
	var conditions []string
	for _, env := range environments {
		env = strings.Trim(env, `"' `)
		conditions = append(conditions, fmt.Sprintf(`eq .env "%s"`, env))
	}

	if len(conditions) == 1 {
		return fmt.Sprintf("{{if %s}}", conditions[0])
	} else {
		return fmt.Sprintf("{{if or %s}}", strings.Join(conditions, " "))
	}
}

func (c *BladeCompiler) compileEndEnv(args string, content string) string {
	return "{{end}}"
}

// Conditional compilers

func (c *BladeCompiler) compileIsset(args string, content string) string {
	variable := c.convertPHPVariableToGo(args)
	return fmt.Sprintf("{{if %s}}", variable)
}

func (c *BladeCompiler) compileEndIsset(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileEmptyCondition(args string, content string) string {
	if args == "" {
		return "{{if not .}}"
	}
	variable := c.convertPHPVariableToGo(args)
	return fmt.Sprintf("{{if not %s}}", variable)
}

func (c *BladeCompiler) compileEndEmpty(args string, content string) string {
	return "{{end}}"
}

// Error compilers

func (c *BladeCompiler) compileError(args string, content string) string {
	if args == "" {
		return "{{if .errors}}"
	}
	field := strings.Trim(args, `"'`)
	// Use index function to safely access errors map
	return fmt.Sprintf("{{if index .errors \"%s\"}}", field)
}

func (c *BladeCompiler) compileEndError(args string, content string) string {
	return "{{end}}"
}

// CSRF compilers

func (c *BladeCompiler) compileCSRF(args string, content string) string {
	return `{{csrf_field}}`
}

func (c *BladeCompiler) compileMethod(args string, content string) string {
	method := strings.Trim(args, `"'`)
	return fmt.Sprintf(`{{method_field "%s"}}`, method)
}

// Stack compilers

func (c *BladeCompiler) compileStack(args string, content string) string {
	stackName := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{stack %s}}", stackName)
}

func (c *BladeCompiler) compilePush(args string, content string) string {
	stackName := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{/* PUSH_%s */}}", stackName)
}

func (c *BladeCompiler) compileEndPush(args string, content string) string {
	return "{{/* ENDPUSH */}}"
}

func (c *BladeCompiler) compilePrepend(args string, content string) string {
	stackName := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{prepend %s}}", stackName)
}

func (c *BladeCompiler) compileEndPrepend(args string, content string) string {
	return "{{endprepend}}"
}

// Special directives

func (c *BladeCompiler) compileVerbatim(args string, content string) string {
	return "{{verbatim}}"
}

func (c *BladeCompiler) compileEndVerbatim(args string, content string) string {
	return "{{endverbatim}}"
}

func (c *BladeCompiler) compileOnce(args string, content string) string {
	return "{{once}}"
}

func (c *BladeCompiler) compileEndOnce(args string, content string) string {
	return "{{endonce}}"
}

// JSON compiler

func (c *BladeCompiler) compileJSON(args string, content string) string {
	variable := c.convertPHPVariableToGo(args)
	return fmt.Sprintf("{{%s | json}}", variable)
}

// PHP compilers

func (c *BladeCompiler) compilePHP(args string, content string) string {
	return "{{/* @php"
}

func (c *BladeCompiler) compileEndPHP(args string, content string) string {
	return "@endphp */}}"
}

// Authorization compilers

func (c *BladeCompiler) compileCan(args string, content string) string {
	if args == "" {
		return "{{if can}}"
	}

	// Parse permission and optional resource
	parts := strings.Split(args, ",")
	permission := strings.Trim(parts[0], `"' `)

	if len(parts) > 1 {
		resource := c.convertPHPVariableToGo(strings.TrimSpace(parts[1]))
		return fmt.Sprintf("{{if can \"%s\" %s}}", permission, resource)
	}

	return fmt.Sprintf("{{if can \"%s\"}}", permission)
}

func (c *BladeCompiler) compileEndCan(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileCannot(args string, content string) string {
	if args == "" {
		return "{{if cannot}}"
	}

	// Parse permission and optional resource
	parts := strings.Split(args, ",")
	permission := strings.Trim(parts[0], `"' `)

	if len(parts) > 1 {
		resource := c.convertPHPVariableToGo(strings.TrimSpace(parts[1]))
		return fmt.Sprintf("{{if cannot \"%s\" %s}}", permission, resource)
	}

	return fmt.Sprintf("{{if cannot \"%s\"}}", permission)
}

func (c *BladeCompiler) compileEndCannot(args string, content string) string {
	return "{{end}}"
}

// Miscellaneous compilers

func (c *BladeCompiler) compileDD(args string, content string) string {
	if args == "" {
		return "{{dd .}}"
	}
	variable := c.convertPHPVariableToGo(args)
	return fmt.Sprintf("{{dd %s}}", variable)
}

func (c *BladeCompiler) compileDump(args string, content string) string {
	if args == "" {
		return "{{dump .}}"
	}
	variable := c.convertPHPVariableToGo(args)
	return fmt.Sprintf("{{dump %s}}", variable)
}

// compileComponents compiles Blade component syntax
func (c *BladeCompiler) compileComponents(content string) string {
	// Match <x-component-name attributes>content</x-component-name>
	componentRegex := regexp.MustCompile(`(?s)<x-([a-zA-Z0-9\-\.]+)([^>]*)>(.*?)</x-[a-zA-Z0-9\-\.]+>`)

	content = componentRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := componentRegex.FindStringSubmatch(match)
		if len(matches) < 4 {
			return match
		}

		componentName := matches[1]
		attributes := matches[2]
		slot := matches[3]

		// Convert component name to template name
		templateName := "components." + strings.ReplaceAll(componentName, "-", "_")

		// Check if the engine has a .blade version of the template
		if c.engine.HasTemplate(templateName + ".blade") {
			templateName = templateName + ".blade"
		}

		// Parse attributes preserving order
		keys, attrMap := c.parseComponentAttributesOrdered(attributes)

		// Build component data with preserved order
		var dataParams []string
		for _, key := range keys {
			// Keep attribute key as-is for dict function
			dataParams = append(dataParams, fmt.Sprintf(`"%s" %s`, key, attrMap[key]))
		}

		if slot != "" {
			// Clean up slot content
			slot = strings.TrimSpace(slot)
			dataParams = append(dataParams, fmt.Sprintf(`"slot" "%s"`, slot))
		}

		if len(dataParams) > 0 {
			return fmt.Sprintf(`{{template "%s" (componentDict %s)}}`, templateName, strings.Join(dataParams, " "))
		}

		return fmt.Sprintf(`{{template "%s" .}}`, templateName)
	})

	// Match self-closing components <x-component-name attributes />
	selfClosingRegex := regexp.MustCompile(`<x-([a-zA-Z0-9\-\.]+)([^>]*)/?>`)

	content = selfClosingRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := selfClosingRegex.FindStringSubmatch(match)
		if len(matches) < 3 {
			return match
		}

		componentName := matches[1]
		attributes := matches[2]

		// Convert component name to template name
		templateName := "components." + strings.ReplaceAll(componentName, "-", "_")

		// Check if the engine has a .blade version of the template
		if c.engine.HasTemplate(templateName + ".blade") {
			templateName = templateName + ".blade"
		}

		// Parse attributes preserving order
		keys, attrMap := c.parseComponentAttributesOrdered(attributes)

		// Build component data with preserved order
		var dataParams []string
		for _, key := range keys {
			// Keep attribute key as-is for componentDict function
			dataParams = append(dataParams, fmt.Sprintf(`"%s" %s`, key, attrMap[key]))
		}

		if len(dataParams) > 0 {
			return fmt.Sprintf(`{{template "%s" (componentDict %s)}}`, templateName, strings.Join(dataParams, " "))
		}

		return fmt.Sprintf(`{{template "%s" .}}`, templateName)
	})

	return content
}

// parseComponentAttributes parses component attributes
func (c *BladeCompiler) parseComponentAttributes(attributes string) map[string]string {
	attrMap := make(map[string]string)

	// Simple attribute parsing for quoted values
	attrRegex := regexp.MustCompile(`([a-zA-Z0-9\-]+)=["']([^"']*)["']`)
	matches := attrRegex.FindAllStringSubmatch(attributes, -1)

	for _, match := range matches {
		if len(match) >= 3 {
			key := match[1]
			value := match[2]

			// Convert PHP variables to Go template variables
			if strings.HasPrefix(value, "$") {
				value = c.convertPHPVariableToGo(value)
			} else {
				// Quote string literals properly
				value = fmt.Sprintf(`"%s"`, value)
			}
			attrMap[key] = value
		}
	}

	// Handle :attribute="$variable" syntax (Vue-style binding)
	bindingRegex := regexp.MustCompile(`:([a-zA-Z0-9\-]+)=["']([^"']*)["']`)
	bindingMatches := bindingRegex.FindAllStringSubmatch(attributes, -1)

	for _, match := range bindingMatches {
		if len(match) >= 3 {
			key := match[1]
			value := match[2]

			// Convert PHP variables to Go template variables
			value = c.convertPHPVariableToGo(value)
			attrMap[key] = value
		}
	}

	// Handle simple attributes without values (e.g., disabled, readonly)
	simpleAttrRegex := regexp.MustCompile(`\b([a-zA-Z0-9\-]+)(?:\s|$|>)`)
	simpleMatches := simpleAttrRegex.FindAllStringSubmatch(attributes, -1)

	for _, match := range simpleMatches {
		if len(match) >= 2 {
			key := match[1]
			// Skip if already processed as key=value
			if _, exists := attrMap[key]; !exists {
				// Check if it's not a reserved word or already processed
				if key != "x" && !strings.Contains(attributes, key+"=") {
					attrMap[key] = "true"
				}
			}
		}
	}

	return attrMap
}

// parseComponentAttributesOrdered parses component attributes preserving order
func (c *BladeCompiler) parseComponentAttributesOrdered(attributes string) ([]string, map[string]string) {
	attrMap := make(map[string]string)
	var keys []string

	// Handle :attribute="$variable" syntax (Vue-style binding) FIRST to avoid conflicts
	bindingRegex := regexp.MustCompile(`:([a-zA-Z0-9\-]+)=["']([^"']*)["']`)
	bindingMatches := bindingRegex.FindAllStringSubmatch(attributes, -1)

	for _, match := range bindingMatches {
		if len(match) >= 3 {
			key := match[1]
			value := match[2]

			// Convert PHP variables to Go template variables
			value = c.convertPHPVariableToGo(value)
			attrMap[key] = value
			keys = append(keys, key)
		}
	}

	// Simple attribute parsing for quoted values (exclude Vue-style bindings)
	attrRegex := regexp.MustCompile(`(?::)?\b([a-zA-Z0-9\-]+)=["']([^"']*)["']`)
	matches := attrRegex.FindAllStringSubmatch(attributes, -1)

	for _, match := range matches {
		if len(match) >= 3 {
			key := match[1]
			value := match[2]

			// Skip if this is a Vue-style binding (already processed)
			if strings.HasPrefix(match[0], ":") {
				continue
			}

			// Skip if already processed
			if _, exists := attrMap[key]; exists {
				continue
			}

			// Convert PHP variables to Go template variables
			if strings.HasPrefix(value, "$") {
				value = c.convertPHPVariableToGo(value)
			} else {
				// Quote string literals properly
				value = fmt.Sprintf(`"%s"`, value)
			}
			attrMap[key] = value
			keys = append(keys, key)
		}
	}

	// Handle simple attributes without values (e.g., disabled, readonly)
	simpleAttrRegex := regexp.MustCompile(`\b([a-zA-Z0-9\-]+)(?:\s|$|>)`)
	simpleMatches := simpleAttrRegex.FindAllStringSubmatch(attributes, -1)

	for _, match := range simpleMatches {
		if len(match) >= 2 {
			key := match[1]
			// Skip if already processed as key=value
			if _, exists := attrMap[key]; !exists {
				// Check if it's not a reserved word or already processed
				if key != "x" && !strings.Contains(attributes, key+"=") && !strings.Contains(attributes, ":"+key+"=") {
					attrMap[key] = "true"
					keys = append(keys, key)
				}
			}
		}
	}

	return keys, attrMap
}

// compileEchos compiles Blade echo statements
func (c *BladeCompiler) compileEchos(content string) string {
	// Handle escaped echo statements {{ }} but avoid Go template syntax
	escapedEchoRegex := regexp.MustCompile(`\{\{\s*(.+?)\s*\}\}`)
	content = escapedEchoRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := escapedEchoRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			expression := strings.TrimSpace(matches[1])

			// Skip Go template control structures and functions
			if c.isGoTemplateExpression(expression) {
				return match // Return unchanged
			}

			// Handle null coalescing operator (??)
			if strings.Contains(expression, "??") {
				return c.compileNullCoalescing(expression, true)
			}

			// Handle ternary operator (? :)
			if strings.Contains(expression, "?") && strings.Contains(expression, ":") {
				return c.compileTernary(expression, true)
			}

			// Handle method calls
			if strings.Contains(expression, "->") {
				return fmt.Sprintf("{{ %s }}", c.convertPHPMethodCallToGo(expression))
			}

			// Handle regular variables
			converted := c.convertPHPVariableToGo(expression)
			return fmt.Sprintf("{{ %s }}", converted)
		}
		return match
	})

	// Handle unescaped echo statements {!! !!}
	unescapedEchoRegex := regexp.MustCompile(`\{!!\s*(.+?)\s*!!\}`)
	content = unescapedEchoRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := unescapedEchoRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			expression := strings.TrimSpace(matches[1])

			// Handle null coalescing operator (??)
			if strings.Contains(expression, "??") {
				return c.compileNullCoalescing(expression, false)
			}

			// Handle ternary operator (? :)
			if strings.Contains(expression, "?") && strings.Contains(expression, ":") {
				return c.compileTernary(expression, false)
			}

			// Handle method calls
			if strings.Contains(expression, "->") {
				converted := c.convertPHPMethodCallToGo(expression)
				return fmt.Sprintf("{{ %s | safeHTML }}", converted)
			}

			// Handle regular variables
			converted := c.convertPHPVariableToGo(expression)
			return fmt.Sprintf("{{ %s | safeHTML }}", converted)
		}
		return match
	})

	return content
}

// isGoTemplateExpression checks if an expression is already Go template syntax
func (c *BladeCompiler) isGoTemplateExpression(expression string) bool {
	// List of Go template keywords and functions that should not be processed
	goTemplateKeywords := []string{
		"if", "else", "end", "range", "with", "template", "define", "block",
		"default", "index", "len", "not", "and", "or", "eq", "ne", "lt", "le", "gt", "ge",
		"printf", "print", "println", "html", "js", "urlquery", "call",
		// Custom functions we've added
		"csrf_field", "csrf_token", "method_field", "safeHTML", "componentDict",
		"money", "selected", "checked", "disabled", "class", "style", "auth", "guest",
		"stack", "can", "cannot", "config", "session", "old", "errors", "json",
	}

	// Check if expression starts with any Go template keyword
	for _, keyword := range goTemplateKeywords {
		if strings.HasPrefix(expression, keyword) {
			// Check if it's followed by a space or is the complete expression
			if len(expression) == len(keyword) ||
				(len(expression) > len(keyword) && (expression[len(keyword)] == ' ' || expression[len(keyword)] == '\t')) {
				return true
			}
		}
	}

	// Check for Go template variable access patterns (starts with .)
	// But exclude expressions with operators like ??, ?:, etc.
	if strings.HasPrefix(expression, ".") && !strings.Contains(expression, "$") {
		// Don't treat expressions with operators as Go template expressions
		if strings.Contains(expression, "??") ||
			strings.Contains(expression, "?") ||
			strings.Contains(expression, "||") ||
			strings.Contains(expression, "&&") {
			return false
		}
		return true
	}

	// Check for function calls without PHP syntax
	if strings.Contains(expression, "(") && strings.Contains(expression, ")") && !strings.Contains(expression, "$") && !strings.Contains(expression, "->") {
		return true
	}

	return false
}

// compileNullCoalescing compiles null coalescing operator (??)
func (c *BladeCompiler) compileNullCoalescing(expression string, escaped bool) string {
	parts := strings.Split(expression, "??")
	if len(parts) != 2 {
		return expression
	}

	left := strings.TrimSpace(parts[0])
	right := strings.TrimSpace(parts[1])

	leftConverted := c.convertPHPVariableToGo(left)
	rightConverted := c.convertPHPVariableToGo(right)

	// Use Go template's default function for null coalescing
	if escaped {
		return fmt.Sprintf("{{default %s %s}}", rightConverted, leftConverted)
	}
	return fmt.Sprintf("{{default %s %s | safeHTML}}", rightConverted, leftConverted)
}

// compileTernary compiles ternary operator (? :)
func (c *BladeCompiler) compileTernary(expression string, escaped bool) string {
	// Find the first ? and the corresponding :
	questionIndex := strings.Index(expression, "?")
	if questionIndex == -1 {
		return expression
	}

	// Find the colon that matches this question mark
	colonIndex := strings.Index(expression[questionIndex:], ":")
	if colonIndex == -1 {
		return expression
	}
	colonIndex += questionIndex

	condition := strings.TrimSpace(expression[:questionIndex])
	trueValue := strings.TrimSpace(expression[questionIndex+1 : colonIndex])
	falseValue := strings.TrimSpace(expression[colonIndex+1:])

	conditionConverted := c.convertPHPConditionToGo(condition)
	trueConverted := c.convertPHPVariableToGo(trueValue)
	falseConverted := c.convertPHPVariableToGo(falseValue)

	if escaped {
		return fmt.Sprintf("{{if %s}}{{%s}}{{else}}{{%s}}{{end}}", conditionConverted, trueConverted, falseConverted)
	}
	return fmt.Sprintf("{{if %s}}{{%s | safeHTML}}{{else}}{{%s | safeHTML}}{{end}}", conditionConverted, trueConverted, falseConverted)
}

// compileVariables converts PHP-style variables to Go template variables
func (c *BladeCompiler) compileVariables(content string) string {
	// This is handled in convertPHPVariableToGo
	return content
}

// Enhanced PHP to Go variable conversion with better handling
func (c *BladeCompiler) convertPHPVariableToGo(phpVar string) string {
	if phpVar == "" {
		return ""
	}

	// Remove leading and trailing whitespace
	phpVar = strings.TrimSpace(phpVar)

	// Handle quoted strings - convert single quotes to double quotes for Go templates
	if strings.HasPrefix(phpVar, `"`) && strings.HasSuffix(phpVar, `"`) {
		return phpVar // Already double quoted
	}
	if strings.HasPrefix(phpVar, `'`) && strings.HasSuffix(phpVar, `'`) {
		// Convert single quotes to double quotes for Go templates
		content := phpVar[1 : len(phpVar)-1] // Remove surrounding quotes
		// Escape any existing double quotes in the content
		content = strings.ReplaceAll(content, `"`, `\"`)
		return `"` + content + `"`
	}

	// Handle numbers - return as is
	if matched, _ := regexp.MatchString(`^\d+(\.\d+)?$`, phpVar); matched {
		return phpVar
	}

	// Handle booleans
	switch strings.ToLower(phpVar) {
	case "true":
		return "true"
	case "false":
		return "false"
	case "null":
		return "nil"
	}

	// Check if we're in a loop context and this is a loop variable
	if c.loopVariables != nil {
		if replacement, exists := c.loopVariables[phpVar]; exists {
			return replacement
		}

		// Check if this is a property access on a loop variable (e.g., $post.Title)
		if strings.HasPrefix(phpVar, "$") && strings.Contains(phpVar, ".") {
			parts := strings.SplitN(phpVar, ".", 2)
			if len(parts) == 2 {
				baseVar := parts[0]
				property := parts[1]
				if replacement, exists := c.loopVariables[baseVar]; exists {
					// Convert property to PascalCase
					propertyPascal := ToPascalCase(property)
					if replacement == "." {
						// For simple range loops, access property directly on current item
						return "." + propertyPascal
					} else {
						// For key-value loops, use the replacement variable
						return replacement + "." + propertyPascal
					}
				}
			}
		}
	}

	// Handle PHP variables ($variable)
	if strings.HasPrefix(phpVar, "$") {
		// Remove the $ prefix
		varName := phpVar[1:]

		// Handle array access like $user['name'] or $user["name"]
		if strings.Contains(varName, "[") && strings.Contains(varName, "]") {
			arrayRegex := regexp.MustCompile(`^([^[]+)\[['"]?([^'"\]]+)['"]?\]`)
			matches := arrayRegex.FindStringSubmatch(varName)
			if len(matches) == 3 {
				arrayName := matches[1]
				indexName := matches[2]
				return fmt.Sprintf(".%s.%s", ToPascalCase(arrayName), ToPascalCase(indexName))
			}
		}

		// Handle object property access like $user->name
		if strings.Contains(varName, "->") {
			parts := strings.Split(varName, "->")
			result := "." + ToPascalCase(parts[0])
			for i := 1; i < len(parts); i++ {
				// Remove parentheses for method calls
				part := strings.TrimSuffix(parts[i], "()")
				result += "." + ToPascalCase(part)
			}
			return result
		}

		// Simple variable - convert to Go template format
		return "." + ToPascalCase(varName)
	}

	// Handle direct property access (without $)
	if strings.Contains(phpVar, "->") {
		parts := strings.Split(phpVar, "->")
		result := "." + ToPascalCase(parts[0])
		for i := 1; i < len(parts); i++ {
			part := strings.TrimSuffix(parts[i], "()")
			result += "." + ToPascalCase(part)
		}
		return result
	}

	// If it doesn't start with $ and isn't a quoted string or number,
	// treat it as a property access
	if !strings.HasPrefix(phpVar, ".") && !strings.Contains(phpVar, " ") {
		return "." + ToPascalCase(phpVar)
	}

	// Return as is if no conversion needed
	return phpVar
}

// Enhanced PHP to Go variable conversion
func (c *BladeCompiler) convertPHPMethodCallToGo(phpCall string) string {
	phpCall = strings.TrimSpace(phpCall)

	// Handle chained calls like $user->profile->getName() (check this first)
	chainRe := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)->([a-zA-Z_][a-zA-Z0-9_]*)->([a-zA-Z_][a-zA-Z0-9_]*)\(\)`)
	if matches := chainRe.FindStringSubmatch(phpCall); len(matches) == 4 {
		varName := strings.Title(matches[1])
		firstProp := strings.Title(matches[2])
		secondMethod := strings.Title(matches[3])
		return fmt.Sprintf(".%s.%s.%s", varName, firstProp, secondMethod)
	}

	// Handle method calls like $user->getName()
	methodRe := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)->([a-zA-Z_][a-zA-Z0-9_]*)\(\)`)
	if matches := methodRe.FindStringSubmatch(phpCall); len(matches) == 3 {
		varName := strings.Title(matches[1])
		methodName := strings.Title(matches[2])
		return fmt.Sprintf(".%s.%s", varName, methodName)
	}

	// Handle property access like $user->name
	propRe := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)->([a-zA-Z_][a-zA-Z0-9_]*)`)
	if matches := propRe.FindStringSubmatch(phpCall); len(matches) == 3 {
		varName := strings.Title(matches[1])
		propName := strings.Title(matches[2])
		return fmt.Sprintf(".%s.%s", varName, propName)
	}

	// Fallback - return as is
	return phpCall
}

// convertPHPConditionToGo converts PHP conditions to Go template conditions
func (c *BladeCompiler) convertPHPConditionToGo(condition string) string {
	condition = strings.TrimSpace(condition)

	// Handle method calls like $user->isActive()
	if strings.Contains(condition, "->") && strings.Contains(condition, "()") {
		return c.convertPHPMethodCallToGo(condition)
	}

	// Handle simple variables
	if strings.HasPrefix(condition, "$") && !strings.Contains(condition, " ") {
		return c.convertPHPVariableToGo(condition)
	}

	// Handle logical operators
	condition = strings.ReplaceAll(condition, "&&", " and ")
	condition = strings.ReplaceAll(condition, "||", " or ")
	condition = strings.ReplaceAll(condition, "!", " not ")

	// Handle comparison operators (in order of specificity)
	condition = strings.ReplaceAll(condition, "===", " eq ")
	condition = strings.ReplaceAll(condition, "!==", " ne ")
	condition = strings.ReplaceAll(condition, "==", " eq ")
	condition = strings.ReplaceAll(condition, "!=", " ne ")
	condition = strings.ReplaceAll(condition, "<=", " le ")
	condition = strings.ReplaceAll(condition, ">=", " ge ")
	condition = strings.ReplaceAll(condition, "<", " lt ")
	condition = strings.ReplaceAll(condition, ">", " gt ")

	// Convert variables after operators
	varRegex := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*(?:->[a-zA-Z_][a-zA-Z0-9_]*)*)`)
	condition = varRegex.ReplaceAllStringFunc(condition, func(match string) string {
		return c.convertPHPVariableToGo(match)
	})

	return condition
}

// convertPHPExpressionToGo converts PHP function calls and expressions
func (c *BladeCompiler) convertPHPExpressionToGo(expr string) string {
	expr = strings.TrimSpace(expr)

	// Handle common Laravel helper functions
	helperMap := map[string]string{
		"old":        "old",
		"csrf_token": "csrf_token",
		"asset":      "asset",
		"url":        "url",
		"route":      "route",
		"config":     "config",
		"env":        "env",
		"auth":       "auth",
		"session":    "session",
	}

	for phpFunc, goFunc := range helperMap {
		if strings.HasPrefix(expr, phpFunc+"(") {
			// Extract arguments
			argsStart := strings.Index(expr, "(") + 1
			argsEnd := strings.LastIndex(expr, ")")
			if argsStart > 0 && argsEnd > argsStart {
				args := expr[argsStart:argsEnd]
				// Convert arguments
				goArgs := c.convertPHPArgumentsToGo(args)
				return fmt.Sprintf("%s %s", goFunc, goArgs)
			}
		}
	}

	// Convert variables in the expression
	varRegex := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)`)
	expr = varRegex.ReplaceAllString(expr, ".$1")

	return expr
}

// convertPHPArgumentsToGo converts PHP function arguments to Go template arguments
func (c *BladeCompiler) convertPHPArgumentsToGo(args string) string {
	if args == "" {
		return ""
	}

	// Simple conversion - split by comma and convert each argument
	argList := strings.Split(args, ",")
	var goArgs []string

	for _, arg := range argList {
		arg = strings.TrimSpace(arg)
		goArg := c.convertPHPVariableToGo(arg)
		goArgs = append(goArgs, goArg)
	}

	return strings.Join(goArgs, " ")
}

// convertArrayAccess converts PHP array access to Go template syntax
func (c *BladeCompiler) convertArrayAccess(varName string) string {
	// $array['key'] -> .array.key
	if strings.Contains(varName, "[") {
		parts := strings.Split(varName, "[")
		if len(parts) > 1 {
			arrayName := parts[0]
			key := strings.TrimSuffix(parts[1], "]")
			key = strings.Trim(key, `"'`)
			return fmt.Sprintf(".%s.%s", arrayName, key)
		}
	}
	return "." + varName
}

// convertObjectProperty converts PHP object property access to Go template syntax
func (c *BladeCompiler) convertObjectProperty(varName string) string {
	// $object->property -> .object.property
	if strings.Contains(varName, "->") {
		parts := strings.Split(varName, "->")
		return "." + strings.Join(parts, ".")
	}
	return "." + varName
}

// cleanupWhitespace cleans up extra whitespace in the compiled template
func (c *BladeCompiler) cleanupWhitespace(content string) string {
	// Remove extra blank lines
	content = regexp.MustCompile(`\n\s*\n\s*\n`).ReplaceAllString(content, "\n\n")

	// Don't modify template directive spacing - preserve as is for tests
	return content
}

// Additional missing compiler functions

// Handle @verbatim blocks specially - they need to preserve content as-is
func (c *BladeCompiler) handleVerbatimBlocks(content string) string {
	// Find @verbatim...@endverbatim blocks and preserve their content
	verbatimRegex := regexp.MustCompile(`(?s)@verbatim\s*(.*?)\s*@endverbatim`)

	// Replace verbatim blocks with placeholders
	placeholders := make(map[string]string)
	placeholderIndex := 0

	content = verbatimRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := verbatimRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			placeholder := fmt.Sprintf("__VERBATIM_PLACEHOLDER_%d__", placeholderIndex)
			placeholders[placeholder] = matches[1]
			placeholderIndex++
			return placeholder
		}
		return match
	})

	// Store placeholders for later restoration
	c.verbatimPlaceholders = placeholders

	return content
}

// Restore verbatim content after compilation
func (c *BladeCompiler) restoreVerbatimContent(content string) string {
	if c.verbatimPlaceholders == nil {
		return content
	}

	for placeholder, originalContent := range c.verbatimPlaceholders {
		content = strings.ReplaceAll(content, placeholder, originalContent)
	}

	return content
}

// Handle @once blocks - execute only once per request
func (c *BladeCompiler) handleOnceBlocks(content string) string {
	onceRegex := regexp.MustCompile(`(?s)@once\s*(.*?)\s*@endonce`)

	return onceRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := onceRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			onceContent := matches[1]
			// Generate a unique key for this once block
			onceKey := fmt.Sprintf("once_%x", md5.Sum([]byte(onceContent)))
			return fmt.Sprintf(`{{if not (index .once_executed "%s")}}%s{{end}}`, onceKey, onceContent)
		}
		return match
	})
}

// New directive compilers

func (c *BladeCompiler) compileHasSection(args string, content string) string {
	sectionName := strings.Trim(args, `"'`)
	return fmt.Sprintf(`{{if hasSection "%s"}}`, sectionName)
}

func (c *BladeCompiler) compileSectionMissing(args string, content string) string {
	sectionName := strings.Trim(args, `"'`)
	return fmt.Sprintf(`{{if not (hasSection "%s")}}`, sectionName)
}

func (c *BladeCompiler) compileYieldContent(args string, content string) string {
	parts := strings.Split(args, ",")
	sectionName := strings.Trim(parts[0], `"' `)

	if len(parts) > 1 {
		defaultContent := strings.Trim(parts[1], `"' `)
		return fmt.Sprintf(`{{yieldContent "%s" "%s"}}`, sectionName, defaultContent)
	}

	return fmt.Sprintf(`{{yieldContent "%s"}}`, sectionName)
}

func (c *BladeCompiler) compileLang(args string, content string) string {
	return fmt.Sprintf(`{{lang %s}}`, args)
}

func (c *BladeCompiler) compileChoice(args string, content string) string {
	return fmt.Sprintf(`{{choice %s}}`, args)
}

func (c *BladeCompiler) compileClass(args string, content string) string {
	return fmt.Sprintf(`{{class %s}}`, args)
}

func (c *BladeCompiler) compileStyle(args string, content string) string {
	return fmt.Sprintf(`{{style %s}}`, args)
}

func (c *BladeCompiler) compileSelected(args string, content string) string {
	return fmt.Sprintf(`{{selected %s}}`, c.convertPHPVariableToGo(args))
}

func (c *BladeCompiler) compileChecked(args string, content string) string {
	return fmt.Sprintf(`{{checked %s}}`, c.convertPHPVariableToGo(args))
}

func (c *BladeCompiler) compileDisabled(args string, content string) string {
	return fmt.Sprintf(`{{disabled %s}}`, c.convertPHPVariableToGo(args))
}

func (c *BladeCompiler) compileReadonly(args string, content string) string {
	return fmt.Sprintf(`{{readonly %s}}`, c.convertPHPVariableToGo(args))
}

func (c *BladeCompiler) compileRequired(args string, content string) string {
	return fmt.Sprintf(`{{required %s}}`, c.convertPHPVariableToGo(args))
}

func (c *BladeCompiler) compileOld(args string, content string) string {
	return fmt.Sprintf(`{{old %s}}`, args)
}

func (c *BladeCompiler) compileCSRFToken(args string, content string) string {
	return "{{csrf_token}}"
}

func (c *BladeCompiler) compileCSRFField(args string, content string) string {
	return "{{csrf_field}}"
}

func (c *BladeCompiler) compileMethodField(args string, content string) string {
	method := strings.Trim(args, `"'`)
	return fmt.Sprintf(`{{method_field "%s"}}`, method)
}

func (c *BladeCompiler) compileVite(args string, content string) string {
	return fmt.Sprintf(`{{vite %s}}`, args)
}

func (c *BladeCompiler) compileAsset(args string, content string) string {
	return fmt.Sprintf(`{{asset %s}}`, args)
}

func (c *BladeCompiler) compileRoute(args string, content string) string {
	return fmt.Sprintf(`{{route %s}}`, args)
}

func (c *BladeCompiler) compileURL(args string, content string) string {
	return fmt.Sprintf(`{{url %s}}`, args)
}

func (c *BladeCompiler) compileConfig(args string, content string) string {
	return fmt.Sprintf(`{{config %s}}`, args)
}

func (c *BladeCompiler) compileEnvVar(args string, content string) string {
	return fmt.Sprintf(`{{env %s}}`, args)
}

func (c *BladeCompiler) compileSession(args string, content string) string {
	return fmt.Sprintf(`{{session %s}}`, args)
}

func (c *BladeCompiler) compileEcho(content string) string {
	// Handle null coalescing operator (??)
	if strings.Contains(content, "??") {
		parts := strings.Split(content, "??")
		if len(parts) >= 2 {
			left := strings.TrimSpace(parts[0])
			right := strings.TrimSpace(parts[1])
			leftVar := c.convertPHPVariableToGo(left)
			rightVar := c.convertPHPVariableToGo(right)
			return fmt.Sprintf("{{if %s}}{{%s}}{{else}}{{%s}}{{end}}", leftVar, leftVar, rightVar)
		}
	}

	// Handle ternary operator (? :)
	if strings.Contains(content, "?") && strings.Contains(content, ":") {
		re := regexp.MustCompile(`(.+?)\s*\?\s*(.+?)\s*:\s*(.+)`)
		matches := re.FindStringSubmatch(content)
		if len(matches) == 4 {
			condition := strings.TrimSpace(matches[1])
			trueValue := strings.TrimSpace(matches[2])
			falseValue := strings.TrimSpace(matches[3])

			condVar := c.convertPHPVariableToGo(condition)
			trueVar := c.convertPHPVariableToGo(trueValue)
			falseVar := c.convertPHPVariableToGo(falseValue)

			return fmt.Sprintf("{{if %s}}{{%s}}{{else}}{{%s}}{{end}}", condVar, trueVar, falseVar)
		}
	}

	// Handle method calls like $user->getName()
	if strings.Contains(content, "->") && strings.Contains(content, "(") {
		converted := c.convertPHPMethodCallToGo(content)
		return fmt.Sprintf("{{%s}}", converted)
	}

	// Handle simple variables and expressions
	converted := c.convertPHPVariableToGo(content)

	// Add dot notation for Go templates if it's a simple variable
	if strings.HasPrefix(content, "$") && !strings.Contains(converted, ".") && !strings.Contains(converted, " ") {
		converted = "." + converted
	}

	return fmt.Sprintf("{{%s}}", converted)
}

// ToPascalCase converts a string to PascalCase
func ToPascalCase(s string) string {
	if s == "" {
		return s
	}

	// Split by common separators (dash, underscore, space)
	words := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_' || r == ' '
	})

	var result strings.Builder
	for _, word := range words {
		if len(word) > 0 {
			result.WriteString(strings.ToUpper(word[:1]))
			if len(word) > 1 {
				result.WriteString(strings.ToLower(word[1:]))
			}
		}
	}

	return result.String()
}

// compileConditionalAttributes handles @if directives inside HTML attributes
func (c *BladeCompiler) compileConditionalAttributes(content string) string {
	// Pattern to match HTML attributes that contain @if directives
	// This matches: attribute="@if(condition) class1 @endif" or attribute="@if(condition) class1 @else class2 @endif"
	attrPattern := regexp.MustCompile(`(\w+)="([^"]*@if\([^)]+\)[^"]*@endif[^"]*)"`)

	content = attrPattern.ReplaceAllStringFunc(content, func(match string) string {
		matches := attrPattern.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		attrName := matches[1]
		attrValue := matches[2]

		// Only handle class attributes for now (can be extended for other attributes)
		if attrName == "class" {
			return c.compileConditionalClassAttribute(attrValue)
		}

		return match
	})

	return content
}

// compileConditionalClassAttribute converts @if directives in class attributes to use the conditionalClass function
func (c *BladeCompiler) compileConditionalClassAttribute(attrValue string) string {
	// Pattern to match @if(condition) class1 @endif or @if(condition) class1 @else class2 @endif
	ifPattern := regexp.MustCompile(`@if\s*\(([^)]+)\)\s*([^@]+?)(?:\s*@else\s*([^@]+?))?\s*@endif`)

	matches := ifPattern.FindStringSubmatch(attrValue)
	if len(matches) < 3 {
		return fmt.Sprintf(`class="%s"`, attrValue) // Return as-is if pattern doesn't match
	}

	condition := strings.TrimSpace(matches[1])
	trueClass := strings.TrimSpace(matches[2])
	falseClass := ""
	if len(matches) > 3 && matches[3] != "" {
		falseClass = strings.TrimSpace(matches[3])
	}

	// Convert PHP condition to Go
	goCondition := c.convertPHPConditionToGo(condition)

	// Build the conditionalClass function call
	if falseClass != "" {
		// Handle @if...@else...@endif case - use two conditionalClass calls
		return fmt.Sprintf(`class="{{conditionalClass %s "%s"}}{{conditionalClass (not %s) "%s"}}"`,
			goCondition, trueClass, goCondition, falseClass)
	} else {
		// Handle @if...@endif case - use single conditionalClass call
		return fmt.Sprintf(`class="{{conditionalClass %s "%s"}}"`, goCondition, trueClass)
	}
}

// pushLoopVariables pushes current loop variables onto the stack and sets new ones
func (c *BladeCompiler) pushLoopVariables(newVariables map[string]string) {
	// Push current loop variables onto the stack
	if c.loopVariables != nil {
		c.loopVariablesStack = append(c.loopVariablesStack, c.loopVariables)
	}
	// Set new loop variables
	c.loopVariables = newVariables
}

// popLoopVariables pops loop variables from the stack
func (c *BladeCompiler) popLoopVariables() {
	if len(c.loopVariablesStack) > 0 {
		// Pop the last entry from the stack
		c.loopVariables = c.loopVariablesStack[len(c.loopVariablesStack)-1]
		c.loopVariablesStack = c.loopVariablesStack[:len(c.loopVariablesStack)-1]
	} else {
		// No more entries in the stack, clear loop variables
		c.loopVariables = nil
	}
}
