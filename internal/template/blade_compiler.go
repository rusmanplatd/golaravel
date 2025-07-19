package template

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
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
	// Laravel-style source map implementation that tracks line transformations
	compiledLines := strings.Split(compiledContent, "\n")
	originalLines := strings.Split(template.Content, "\n")

	// Initialize a new line map
	newLineMap := make(map[int]int)

	// Track line transformations using directive markers
	directiveMarkers := c.extractDirectiveMarkers(compiledContent)

	for compiledLine, originalLine := range directiveMarkers {
		// Map the compiled line number to the original line number
		newLineMap[compiledLine] = originalLine

		// Calculate offset for lines between markers
		nextCompiledLine := c.findNextMarkerLine(directiveMarkers, compiledLine)
		nextOriginalLine := c.findNextMarkerLine(reverseMap(directiveMarkers), originalLine)

		if nextCompiledLine > compiledLine && nextOriginalLine > originalLine {
			// Calculate lines between markers
			compiledLinesBetween := nextCompiledLine - compiledLine - 1
			originalLinesBetween := nextOriginalLine - originalLine - 1

			// Calculate line offset
			if compiledLinesBetween > 0 && originalLinesBetween > 0 {
				lineRatio := float64(originalLinesBetween) / float64(compiledLinesBetween)

				// Map intermediate lines
				for i := 1; i <= compiledLinesBetween; i++ {
					mappedLine := originalLine + int(math.Round(float64(i)*lineRatio))
					if mappedLine <= len(originalLines) {
						newLineMap[compiledLine+i] = mappedLine
					}
				}
			}
		}
	}

	// Fill in any unmapped lines using nearest mapped line
	for i := 1; i <= len(compiledLines); i++ {
		if _, exists := newLineMap[i]; !exists {
			newLineMap[i] = c.findNearestMappedLine(newLineMap, i)
		}
	}

	// Update template line map
	template.LineMap = newLineMap
}

// extractDirectiveMarkers finds directive markers in compiled content
func (c *BladeCompiler) extractDirectiveMarkers(content string) map[int]int {
	markers := make(map[int]int)

	// Extract line markers from directive comments
	lineMarkerRegex := regexp.MustCompile(`{{-- line:(\d+) --}}`)
	lines := strings.Split(content, "\n")

	for i, line := range lines {
		matches := lineMarkerRegex.FindStringSubmatch(line)
		if len(matches) > 1 {
			if originalLine, err := strconv.Atoi(matches[1]); err == nil {
				markers[i+1] = originalLine
			}
		}
	}

	return markers
}

// findNextMarkerLine finds the next line with a marker
func (c *BladeCompiler) findNextMarkerLine(markers map[int]int, currentLine int) int {
	nextLine := len(markers) + 1 // Default to beyond the end

	for line := range markers {
		if line > currentLine && line < nextLine {
			nextLine = line
		}
	}

	return nextLine
}

// findNearestMappedLine finds the nearest mapped line
func (c *BladeCompiler) findNearestMappedLine(lineMap map[int]int, line int) int {
	// Try lines before
	for i := line; i >= 1; i-- {
		if originalLine, exists := lineMap[i]; exists {
			return originalLine
		}
	}

	// Try lines after
	maxLine := 0
	for mappedLine := range lineMap {
		if mappedLine > maxLine {
			maxLine = mappedLine
		}
	}

	for i := line + 1; i <= maxLine; i++ {
		if originalLine, exists := lineMap[i]; exists {
			return originalLine
		}
	}

	// Default to line number if no mapping found
	return line
}

// reverseMap reverses a map's keys and values
func reverseMap(m map[int]int) map[int]int {
	reversed := make(map[int]int)
	for k, v := range m {
		reversed[v] = k
	}
	return reversed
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
		"empty":      c.compileEmptyCondition, // Use standalone empty condition, not forelse empty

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
		"for":        true,
		"endfor":     true,
		"while":      true,
		"endwhile":   true,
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

		// Handle @empty directive within forelse as {{else}}
		blockContent = strings.ReplaceAll(blockContent, "@empty", "{{else}}")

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

	// Handle @for...@endfor blocks
	forRegex := regexp.MustCompile(`(?s)@for\s*\(([^)]+)\)(.*?)@endfor`)
	content = forRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := forRegex.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		args := strings.TrimSpace(matches[1])
		blockContent := matches[2]

		// Parse the for loop arguments to set up loop variables manually
		parts := strings.Split(args, ";")
		if len(parts) == 3 {
			start := strings.TrimSpace(parts[0])
			if strings.Contains(start, "=") {
				startParts := strings.Split(start, "=")
				if len(startParts) == 2 {
					loopVar := strings.TrimSpace(startParts[0])
					varName := strings.TrimPrefix(loopVar, "$")

					// Set up loop variables for the block content processing
					newVariables := map[string]string{
						loopVar: varName,
					}
					c.pushLoopVariables(newVariables)
				}
			}
		}

		// Compile the for directive to get the start tag
		startTag := c.compileFor(args, "")

		// Now compile echoes, conditional attributes, and other directives within the block content with loop variable context
		blockContent = c.compileConditionalAttributes(blockContent)
		blockContent = c.compileEchos(blockContent)
		blockContent = c.compileSwitchStatementsInBlock(blockContent)

		// Process other directives that might use loop variables (if, unless, etc.)
		blockContent = c.processDirective(blockContent, "if", c.compileIf)
		blockContent = c.processDirective(blockContent, "unless", c.compileUnless)
		blockContent = c.processDirective(blockContent, "isset", c.compileIsset)

		// Recursively process nested block directives within this block
		blockContent = c.compileBlockDirectives(blockContent)

		// Compile the end directive and clear loop variables
		endTag := c.compileEndFor("", "")

		return startTag + blockContent + endTag
	})

	// Handle @while...@endwhile blocks
	whileRegex := regexp.MustCompile(`(?s)@while\s*\(([^)]+)\)(.*?)@endwhile`)
	content = whileRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := whileRegex.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		args := strings.TrimSpace(matches[1])
		blockContent := matches[2]

		// Compile the while directive - simplified to conditional block
		startTag := c.compileWhile(args, "")

		// Now compile echoes, conditional attributes, and other directives within the block content
		blockContent = c.compileConditionalAttributes(blockContent)
		blockContent = c.compileEchos(blockContent)
		blockContent = c.compileSwitchStatementsInBlock(blockContent)

		// Process other directives
		blockContent = c.processDirective(blockContent, "if", c.compileIf)
		blockContent = c.processDirective(blockContent, "unless", c.compileUnless)
		blockContent = c.processDirective(blockContent, "isset", c.compileIsset)

		// Recursively process nested block directives within this block
		blockContent = c.compileBlockDirectives(blockContent)

		// Compile the end directive
		endTag := c.compileEndWhile("", "")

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
					keyVar:   keyVar,
					valueVar: valueVar,
				}

				return fmt.Sprintf("{{range %s, %s := %s}}", keyVar, valueVar, goArrayVar)
			}
		} else {
			// Simple $item syntax - use simple range where current item is accessible as .
			itemVar := strings.TrimPrefix(itemPart, "$")

			// Store loop variable for context-aware conversion using stack
			newVariables := map[string]string{
				itemVar: itemVar,
			}
			c.pushLoopVariables(newVariables)

			return fmt.Sprintf("{{range %s := %s}}", itemVar, goArrayVar)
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
				// Extract loop variable name
				loopVar := strings.TrimSpace(startParts[0])
				startValue := strings.TrimSpace(startParts[1])

				conditionParts := strings.Split(condition, "<")
				if len(conditionParts) == 2 {
					endValue := strings.TrimSpace(conditionParts[1])
					endValue = c.convertPHPVariableToGo(endValue)

					// Loop variables are now set up in compileBlockDirectives
					varName := strings.TrimPrefix(loopVar, "$")

					// Store loop variable for context-aware conversion
					c.loopVariables = map[string]string{
						varName: varName,
					}

					return fmt.Sprintf("{{range %s := seq %s %s}}", varName, startValue, endValue)
				}
			}
		}
	}

	// Fallback to simple range
	return "{{range seq 0 10}}"
}

func (c *BladeCompiler) compileEndFor(args string, content string) string {
	// Loop variables are now managed in compileBlockDirectives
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
						key:   key,
						value: value,
					}

					return fmt.Sprintf("{{range %s, %s := %s}}", key, value, collection)
				}
			} else {
				// Simple iteration: $items as $item
				value := strings.TrimSpace(strings.TrimPrefix(variable, "$"))

				// Store loop variable for context-aware conversion using stack
				newVariables := map[string]string{
					value: value,
				}
				c.pushLoopVariables(newVariables)

				return fmt.Sprintf("{{range %s := %s}}", value, collection)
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
	// Handle nested components by processing multiple passes
	// This is a simplified approach since Go doesn't support negative lookahead
	maxPasses := 10 // Prevent infinite loops
	for pass := 0; pass < maxPasses; pass++ {
		// Find components and process them
		componentRegex := regexp.MustCompile(`(?s)<x-([a-zA-Z0-9\-\.]+)([^>]*)>([^<]*)</x-[a-zA-Z0-9\-\.]+>`)
		if !componentRegex.MatchString(content) {
			break
		}

		content = componentRegex.ReplaceAllStringFunc(content, func(match string) string {
			return c.processComponent(match, false)
		})
	}

	// Handle remaining components with content
	componentRegex := regexp.MustCompile(`(?s)<x-([a-zA-Z0-9\-\.]+)([^>]*)>(.*?)</x-[a-zA-Z0-9\-\.]+>`)
	content = componentRegex.ReplaceAllStringFunc(content, func(match string) string {
		return c.processComponent(match, false)
	})

	// Handle self-closing components
	selfClosingRegex := regexp.MustCompile(`<x-([a-zA-Z0-9\-\.]+)([^>]*)/?>`)
	content = selfClosingRegex.ReplaceAllStringFunc(content, func(match string) string {
		return c.processComponent(match, true)
	})

	return content
}

// processComponent processes a single component match
func (c *BladeCompiler) processComponent(match string, selfClosing bool) string {
	var componentName, attributes, slot string

	if selfClosing {
		selfClosingRegex := regexp.MustCompile(`<x-([a-zA-Z0-9\-\.]+)([^>]*)/?>`)
		matches := selfClosingRegex.FindStringSubmatch(match)
		if len(matches) < 3 {
			return match
		}
		componentName = matches[1]
		attributes = matches[2]
		slot = ""
	} else {
		componentRegex := regexp.MustCompile(`(?s)<x-([a-zA-Z0-9\-\.]+)([^>]*)>(.*?)</x-[a-zA-Z0-9\-\.]+>`)
		matches := componentRegex.FindStringSubmatch(match)
		if len(matches) < 4 {
			return match
		}
		componentName = matches[1]
		attributes = matches[2]
		slot = matches[3]
	}

	// Convert component name to template name
	templateName := c.getComponentTemplateName(componentName)

	// Parse attributes with enhanced support
	attrData := c.parseEnhancedComponentAttributes(attributes)

	// Handle slot content with support for named slots
	slotData := c.processSlotContent(slot)

	// Build component template call
	return c.buildComponentCall(templateName, attrData, slotData)
}

// getComponentTemplateName converts component name to template name
func (c *BladeCompiler) getComponentTemplateName(componentName string) string {
	// Convert kebab-case to dot notation for template names
	templateName := "components." + strings.ReplaceAll(componentName, "-", ".")

	// Check for various template naming conventions
	possibleNames := []string{
		templateName,
		templateName + ".blade",
		"components." + strings.ReplaceAll(componentName, "-", "_"),
		"components." + strings.ReplaceAll(componentName, "-", "_") + ".blade",
	}

	for _, name := range possibleNames {
		if c.engine.HasTemplate(name) {
			return name
		}
	}

	// Default to the first option
	return possibleNames[0]
}

// parseEnhancedComponentAttributes parses component attributes with enhanced support
func (c *BladeCompiler) parseEnhancedComponentAttributes(attributes string) map[string]interface{} {
	attrData := make(map[string]interface{})

	if strings.TrimSpace(attributes) == "" {
		return attrData
	}

	// Handle different attribute types in order of precedence

	// 1. Vue-style bindings with expressions: :attr="complex.expression"
	bindingRegex := regexp.MustCompile(`:([a-zA-Z0-9\-_]+)=["']([^"']*)["']`)
	bindingMatches := bindingRegex.FindAllStringSubmatch(attributes, -1)
	for _, match := range bindingMatches {
		if len(match) >= 3 {
			key := match[1]
			value := match[2]
			attrData[key] = c.convertPHPVariableToGo(value)
		}
	}

	// 2. Regular attributes with quoted values: attr="value"
	attrRegex := regexp.MustCompile(`([a-zA-Z0-9\-_]+)=["']([^"']*)["']`)
	attrMatches := attrRegex.FindAllStringSubmatch(attributes, -1)
	for _, match := range attrMatches {
		if len(match) >= 3 {
			key := match[1]
			value := match[2]

			// Skip if already processed as binding
			if _, exists := attrData[key]; exists {
				continue
			}

			// Handle PHP variables in regular attributes
			if strings.HasPrefix(value, "$") {
				attrData[key] = c.convertPHPVariableToGo(value)
			} else {
				attrData[key] = fmt.Sprintf(`"%s"`, value)
			}
		}
	}

	// 3. Boolean attributes: disabled, readonly, etc.
	booleanAttrs := []string{"disabled", "readonly", "required", "checked", "selected", "hidden", "multiple"}
	for _, attr := range booleanAttrs {
		if strings.Contains(attributes, attr) && !strings.Contains(attributes, attr+"=") {
			attrData[attr] = "true"
		}
	}

	// 4. Special attribute handling for common patterns
	// Handle class attribute with conditional logic
	if classMatch := regexp.MustCompile(`class=["']([^"']*)["']`).FindStringSubmatch(attributes); len(classMatch) > 1 {
		classValue := classMatch[1]
		if strings.Contains(classValue, "{{") || strings.Contains(classValue, "@") {
			// This is a dynamic class, process it
			attrData["class"] = c.processConditionalClass(classValue)
		}
	}

	return attrData
}

// processConditionalClass processes conditional class attributes
func (c *BladeCompiler) processConditionalClass(classValue string) string {
	// Handle @if/@endif in class attributes
	if strings.Contains(classValue, "@if") {
		return c.compileConditionalClassAttribute(classValue)
	}

	// Handle ternary operators in class attributes
	if strings.Contains(classValue, "?") && strings.Contains(classValue, ":") {
		return c.compileTernaryInClass(classValue)
	}

	// Default: return as quoted string
	return fmt.Sprintf(`"%s"`, classValue)
}

// compileTernaryInClass compiles ternary operators in class attributes
func (c *BladeCompiler) compileTernaryInClass(classValue string) string {
	// Simple ternary pattern: condition ? 'true-class' : 'false-class'
	ternaryRegex := regexp.MustCompile(`([^?]+)\?\s*['"]([^'"]*)['"]\s*:\s*['"]([^'"]*)['"]\s*`)
	if matches := ternaryRegex.FindStringSubmatch(classValue); len(matches) >= 4 {
		condition := strings.TrimSpace(matches[1])
		trueClass := matches[2]
		falseClass := matches[3]

		condition = c.convertPHPConditionToGo(condition)
		return fmt.Sprintf(`(conditionalClass %s "%s" "%s")`, condition, trueClass, falseClass)
	}

	return fmt.Sprintf(`"%s"`, classValue)
}

// processSlotContent processes slot content with support for named slots
func (c *BladeCompiler) processSlotContent(slot string) map[string]string {
	slotData := make(map[string]string)

	if strings.TrimSpace(slot) == "" {
		return slotData
	}

	// Check for named slots: <x-slot name="header">content</x-slot>
	namedSlotRegex := regexp.MustCompile(`(?s)<x-slot\s+name=["']([^"']+)["'][^>]*>(.*?)</x-slot>`)
	namedSlotMatches := namedSlotRegex.FindAllStringSubmatch(slot, -1)

	for _, match := range namedSlotMatches {
		if len(match) >= 3 {
			slotName := match[1]
			slotContent := strings.TrimSpace(match[2])
			slotData[slotName] = slotContent
		}
	}

	// Remove named slots from main slot content
	mainSlot := slot
	for _, match := range namedSlotMatches {
		mainSlot = strings.Replace(mainSlot, match[0], "", 1)
	}

	// Set main slot content if there's anything left
	mainSlot = strings.TrimSpace(mainSlot)
	if mainSlot != "" {
		slotData["slot"] = mainSlot
	}

	return slotData
}

// buildComponentCall builds the final component template call
func (c *BladeCompiler) buildComponentCall(templateName string, attrData map[string]interface{}, slotData map[string]string) string {
	var dataParams []string

	// Add attributes
	for key, value := range attrData {
		dataParams = append(dataParams, fmt.Sprintf(`"%s" %v`, key, value))
	}

	// Add slot data
	for key, value := range slotData {
		dataParams = append(dataParams, fmt.Sprintf(`"%s" "%s"`, key, value))
	}

	if len(dataParams) > 0 {
		return fmt.Sprintf(`{{template "%s" (componentDict %s)}}`, templateName, strings.Join(dataParams, " "))
	}

	return fmt.Sprintf(`{{template "%s" .}}`, templateName)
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

// compileEchos compiles Blade echo statements
func (c *BladeCompiler) compileEchos(content string) string {
	// Handle raw echo statements {!! ... !!}
	rawEchoRegex := regexp.MustCompile(`\{!!\s*(.+?)\s*!!\}`)
	content = rawEchoRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := rawEchoRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			expression := strings.TrimSpace(matches[1])
			return c.compileEcho(expression, false)
		}
		return match
	})

	// Handle escaped echo statements {{ ... }}
	escapedEchoRegex := regexp.MustCompile(`\{\{\s*(.+?)\s*\}\}`)
	content = escapedEchoRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := escapedEchoRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			expression := strings.TrimSpace(matches[1])
			// Skip if this is already a Go template expression
			if c.isGoTemplateExpression(expression) {
				return match
			}
			return c.compileEcho(expression, true)
		}
		return match
	})

	return content
}

// compileEcho compiles a single echo expression
func (c *BladeCompiler) compileEcho(expression string, escaped bool) string {
	// Handle null coalescing operator ??
	if strings.Contains(expression, "??") {
		return c.compileNullCoalescing(expression, escaped)
	}

	// Handle ternary operator
	if strings.Contains(expression, "?") && strings.Contains(expression, ":") {
		return c.compileTernary(expression, escaped)
	}

	// Convert PHP variable to Go template variable
	goExpression := c.convertPHPVariableToGo(expression)

	if escaped {
		return fmt.Sprintf("{{ %s }}", goExpression)
	}
	return fmt.Sprintf("{{ %s | safeHTML }}", goExpression)
}

// isGoTemplateExpression checks if an expression is already a Go template expression
func (c *BladeCompiler) isGoTemplateExpression(expression string) bool {
	// Check for common Go template patterns
	goPatterns := []string{
		"range", "if", "else", "end", "with", "template", "define", "block",
		"len", "index", "printf", "print", "println", "and", "or", "not",
		"eq", "ne", "lt", "le", "gt", "ge", "call", "html", "js", "urlquery",
	}

	for _, pattern := range goPatterns {
		if strings.Contains(expression, pattern) {
			return true
		}
	}

	// Check if it starts with a dot (Go template variable access)
	if strings.HasPrefix(strings.TrimSpace(expression), ".") {
		return true
	}

	return false
}

// compileNullCoalescing compiles null coalescing operator ??
func (c *BladeCompiler) compileNullCoalescing(expression string, escaped bool) string {
	parts := strings.Split(expression, "??")
	if len(parts) != 2 {
		return expression
	}

	variable := strings.TrimSpace(parts[0])
	defaultValue := strings.TrimSpace(parts[1])

	goVariable := c.convertPHPVariableToGo(variable)
	goDefault := c.convertPHPVariableToGo(defaultValue)

	if escaped {
		return fmt.Sprintf("{{default %s %s}}", goDefault, goVariable)
	}
	return fmt.Sprintf("{{default %s %s | safeHTML}}", goDefault, goVariable)
}

// compileTernary compiles ternary operator
func (c *BladeCompiler) compileTernary(expression string, escaped bool) string {
	// Simple ternary pattern: condition ? true_value : false_value
	ternaryRegex := regexp.MustCompile(`([^?]+)\?\s*([^:]+)\s*:\s*(.+)`)
	matches := ternaryRegex.FindStringSubmatch(expression)
	if len(matches) != 4 {
		return expression
	}

	condition := strings.TrimSpace(matches[1])
	trueValue := strings.TrimSpace(matches[2])
	falseValue := strings.TrimSpace(matches[3])

	goCondition := c.convertPHPConditionToGo(condition)
	goTrueValue := c.convertPHPVariableToGo(trueValue)
	goFalseValue := c.convertPHPVariableToGo(falseValue)

	if escaped {
		return fmt.Sprintf("{{if %s}}%s{{else}}%s{{end}}", goCondition, goTrueValue, goFalseValue)
	}
	return fmt.Sprintf("{{if %s}}%s{{else}}%s{{end}}", goCondition, goTrueValue+" | safeHTML", goFalseValue+" | safeHTML")
}

// compileVariables compiles PHP-style variables to Go template variables
func (c *BladeCompiler) compileVariables(content string) string {
	// This is handled in compileEchos and other methods
	return content
}

// convertPHPVariableToGo converts PHP variables to Go template variables
func (c *BladeCompiler) convertPHPVariableToGo(phpVar string) string {
	phpVar = strings.TrimSpace(phpVar)

	// Handle quoted strings
	if strings.HasPrefix(phpVar, `"`) && strings.HasSuffix(phpVar, `"`) {
		return phpVar
	}
	if strings.HasPrefix(phpVar, `'`) && strings.HasSuffix(phpVar, `'`) {
		return strings.Replace(phpVar, `'`, `"`, -1)
	}

	// Handle numbers
	if matched, _ := regexp.MatchString(`^\d+(\.\d+)?$`, phpVar); matched {
		return phpVar
	}

	// Handle booleans
	if phpVar == "true" || phpVar == "false" {
		return phpVar
	}

	// Handle null
	if phpVar == "null" {
		return "nil"
	}

	// Handle PHP variables
	if strings.HasPrefix(phpVar, "$") {
		return c.convertPHPVariableAccess(phpVar)
	}

	// Handle method calls
	if strings.Contains(phpVar, "->") {
		return c.convertPHPMethodCallToGo(phpVar)
	}

	// Handle array access
	if strings.Contains(phpVar, "[") && strings.Contains(phpVar, "]") {
		return c.convertArrayAccess(phpVar)
	}

	// Default: return as is
	return phpVar
}

// convertPHPVariableAccess converts PHP variable access to Go template access
func (c *BladeCompiler) convertPHPVariableAccess(varName string) string {
	// Handle loop variables first
	if c.loopVariables != nil {
		if goVar, exists := c.loopVariables[varName]; exists {
			return goVar
		}
	}

	// Convert to PascalCase for Go template access
	return "." + ToPascalCase(varName)
}

// convertPHPMethodCallToGo converts PHP method calls to Go template calls
func (c *BladeCompiler) convertPHPMethodCallToGo(phpCall string) string {
	// Handle $object->method() calls
	methodRegex := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)->([a-zA-Z_][a-zA-Z0-9_]*)\(\)`)
	if matches := methodRegex.FindStringSubmatch(phpCall); len(matches) >= 3 {
		objectName := matches[1]
		methodName := matches[2]
		return fmt.Sprintf(".%s.%s", ToPascalCase(objectName), ToPascalCase(methodName))
	}

	// Handle $object->property access
	propertyRegex := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)->([a-zA-Z_][a-zA-Z0-9_]*)`)
	if matches := propertyRegex.FindStringSubmatch(phpCall); len(matches) >= 3 {
		objectName := matches[1]
		propertyName := matches[2]
		return fmt.Sprintf(".%s.%s", ToPascalCase(objectName), ToPascalCase(propertyName))
	}

	return phpCall
}

// convertPHPConditionToGo converts PHP conditions to Go template conditions
func (c *BladeCompiler) convertPHPConditionToGo(condition string) string {
	condition = strings.TrimSpace(condition)

	// Handle common PHP operators
	condition = strings.ReplaceAll(condition, "&&", " and ")
	condition = strings.ReplaceAll(condition, "||", " or ")
	condition = strings.ReplaceAll(condition, "!", "not ")

	// Handle comparison operators
	condition = strings.ReplaceAll(condition, "==", " eq ")
	condition = strings.ReplaceAll(condition, "!=", " ne ")
	condition = strings.ReplaceAll(condition, "<=", " le ")
	condition = strings.ReplaceAll(condition, ">=", " ge ")
	condition = strings.ReplaceAll(condition, "<", " lt ")
	condition = strings.ReplaceAll(condition, ">", " gt ")

	// Handle modulo operator - do this before comparison operators
	condition = regexp.MustCompile(`(\S+)\s*%\s*(\S+)`).ReplaceAllStringFunc(condition, func(match string) string {
		parts := regexp.MustCompile(`(\S+)\s*%\s*(\S+)`).FindStringSubmatch(match)
		if len(parts) == 3 {
			left := c.convertPHPVariableToGo(parts[1])
			right := c.convertPHPVariableToGo(parts[2])
			return fmt.Sprintf("mod %s %s", left, right)
		}
		return match
	})

	// Convert PHP variables
	varRegex := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)`)
	condition = varRegex.ReplaceAllStringFunc(condition, func(match string) string {
		return c.convertPHPVariableToGo(match)
	})

	return condition
}

// convertArrayAccess converts PHP array access to Go template access
func (c *BladeCompiler) convertArrayAccess(varName string) string {
	// Handle $array['key'] syntax
	arrayRegex := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)\[['"]([^'"]+)['"]\]`)
	if matches := arrayRegex.FindStringSubmatch(varName); len(matches) >= 3 {
		arrayName := matches[1]
		key := matches[2]
		return fmt.Sprintf(".%s.%s", ToPascalCase(arrayName), ToPascalCase(key))
	}

	return varName
}

// handleVerbatimBlocks handles @verbatim blocks
func (c *BladeCompiler) handleVerbatimBlocks(content string) string {
	c.verbatimPlaceholders = make(map[string]string)

	verbatimRegex := regexp.MustCompile(`(?s)@verbatim\s*(.*?)\s*@endverbatim`)
	counter := 0

	content = verbatimRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := verbatimRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			placeholder := fmt.Sprintf("__VERBATIM_PLACEHOLDER_%d__", counter)
			c.verbatimPlaceholders[placeholder] = matches[1]
			counter++
			return placeholder
		}
		return match
	})

	return content
}

// handleOnceBlocks handles @once blocks
func (c *BladeCompiler) handleOnceBlocks(content string) string {
	onceRegex := regexp.MustCompile(`(?s)@once\s*(.*?)\s*@endonce`)
	content = onceRegex.ReplaceAllString(content, `{{define "once_block"}}$1{{end}}{{template "once_block" .}}`)
	return content
}

// restoreVerbatimContent restores verbatim content
func (c *BladeCompiler) restoreVerbatimContent(content string) string {
	for placeholder, originalContent := range c.verbatimPlaceholders {
		content = strings.ReplaceAll(content, placeholder, originalContent)
	}
	return content
}

// cleanupWhitespace cleans up extra whitespace
func (c *BladeCompiler) cleanupWhitespace(content string) string {
	// Remove extra newlines
	content = regexp.MustCompile(`\n\s*\n`).ReplaceAllString(content, "\n")

	// Only clean up spaces INSIDE template tags, not around them
	content = regexp.MustCompile(`\{\{\s+`).ReplaceAllString(content, "{{")
	content = regexp.MustCompile(`\s+\}\}`).ReplaceAllString(content, "}}")

	return content
}

// compileHasSection compiles @hasSection directive
func (c *BladeCompiler) compileHasSection(args string, content string) string {
	return fmt.Sprintf("{{if hasSection %s}}", args)
}

// compileSectionMissing compiles @sectionMissing directive
func (c *BladeCompiler) compileSectionMissing(args string, content string) string {
	return fmt.Sprintf("{{if not (hasSection %s)}}", args)
}

// compileYieldContent compiles @yieldContent directive
func (c *BladeCompiler) compileYieldContent(args string, content string) string {
	return fmt.Sprintf("{{yieldContent %s}}", args)
}

// ToPascalCase converts a string to PascalCase
func ToPascalCase(s string) string {
	// Handle empty string
	if s == "" {
		return s
	}

	// Split by common delimiters
	parts := regexp.MustCompile(`[_\-\s]+`).Split(s, -1)

	var result strings.Builder
	for _, part := range parts {
		if len(part) > 0 {
			result.WriteString(strings.ToUpper(part[:1]) + strings.ToLower(part[1:]))
		}
	}

	return result.String()
}

// compileLang compiles @lang directive
func (c *BladeCompiler) compileLang(args string, content string) string {
	return fmt.Sprintf("{{lang %s}}", args)
}

// compileChoice compiles @choice directive
func (c *BladeCompiler) compileChoice(args string, content string) string {
	return fmt.Sprintf("{{choice %s}}", args)
}

// compileClass compiles @class directive
func (c *BladeCompiler) compileClass(args string, content string) string {
	return fmt.Sprintf("{{class %s}}", args)
}

// compileStyle compiles @style directive
func (c *BladeCompiler) compileStyle(args string, content string) string {
	return fmt.Sprintf("{{style %s}}", args)
}

// compileSelected compiles @selected directive
func (c *BladeCompiler) compileSelected(args string, content string) string {
	return fmt.Sprintf("{{if %s}}selected{{end}}", args)
}

// compileChecked compiles @checked directive
func (c *BladeCompiler) compileChecked(args string, content string) string {
	return fmt.Sprintf("{{if %s}}checked{{end}}", args)
}

// compileDisabled compiles @disabled directive
func (c *BladeCompiler) compileDisabled(args string, content string) string {
	return fmt.Sprintf("{{if %s}}disabled{{end}}", args)
}

// compileReadonly compiles @readonly directive
func (c *BladeCompiler) compileReadonly(args string, content string) string {
	return fmt.Sprintf("{{if %s}}readonly{{end}}", args)
}

// compileRequired compiles @required directive
func (c *BladeCompiler) compileRequired(args string, content string) string {
	return fmt.Sprintf("{{if %s}}required{{end}}", args)
}

// compileOld compiles @old directive
func (c *BladeCompiler) compileOld(args string, content string) string {
	return fmt.Sprintf("{{old %s}}", args)
}

// compileCSRFToken compiles @csrf_token directive
func (c *BladeCompiler) compileCSRFToken(args string, content string) string {
	return "{{csrf_token}}"
}

// compileCSRFField compiles @csrf_field directive
func (c *BladeCompiler) compileCSRFField(args string, content string) string {
	return "{{csrf_field}}"
}

// compileMethodField compiles @method_field directive
func (c *BladeCompiler) compileMethodField(args string, content string) string {
	return fmt.Sprintf("{{method_field %s}}", args)
}

// compileVite compiles @vite directive
func (c *BladeCompiler) compileVite(args string, content string) string {
	return fmt.Sprintf("{{vite %s}}", args)
}

// compileAsset compiles @asset directive
func (c *BladeCompiler) compileAsset(args string, content string) string {
	return fmt.Sprintf("{{asset %s}}", args)
}

// compileRoute compiles @route directive
func (c *BladeCompiler) compileRoute(args string, content string) string {
	return fmt.Sprintf("{{route %s}}", args)
}

// compileURL compiles @url directive
func (c *BladeCompiler) compileURL(args string, content string) string {
	return fmt.Sprintf("{{url %s}}", args)
}

// compileConfig compiles @config directive
func (c *BladeCompiler) compileConfig(args string, content string) string {
	return fmt.Sprintf("{{config %s}}", args)
}

// compileEnvVar compiles @envVar directive
func (c *BladeCompiler) compileEnvVar(args string, content string) string {
	return fmt.Sprintf("{{env %s}}", args)
}

// compileSession compiles @session directive
func (c *BladeCompiler) compileSession(args string, content string) string {
	return fmt.Sprintf("{{session %s}}", args)
}
