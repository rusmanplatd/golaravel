package template

import (
	"crypto/md5"
	"fmt"
	"regexp"
	"strings"
)

// compile compiles a Blade template to Go template syntax
func (c *BladeCompiler) compile(template *BladeTemplate) (string, error) {
	content := template.Content

	// Step 0: Handle special blocks first (verbatim, once)
	content = c.handleVerbatimBlocks(content)
	content = c.handleOnceBlocks(content)

	// Step 1: Handle template inheritance
	if template.Extends != "" {
		content = c.compileInheritance(template, content)
	}

	// Step 2: Compile Blade directives
	content = c.compileDirectives(content)

	// Step 3: Compile Blade components
	content = c.compileComponents(content)

	// Step 4: Compile Blade echo statements
	content = c.compileEchos(content)

	// Step 5: Compile PHP-style variables to Go template variables
	content = c.compileVariables(content)

	// Step 6: Restore verbatim content
	content = c.restoreVerbatimContent(content)

	// Step 7: Clean up and format
	content = c.cleanupWhitespace(content)

	return content, nil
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

		// Special directives
		"verbatim":    c.compileVerbatim,
		"endverbatim": c.compileEndVerbatim,
		"once":        c.compileOnce,
		"endonce":     c.compileEndOnce,

		// JSON
		"json": c.compileJSON,

		// Comments
		"php":    c.compilePHP,
		"endphp": c.compileEndPHP,

		// Miscellaneous
		"dd":        c.compileDD,
		"dump":      c.compileDump,
		"can":       c.compileCan,
		"endcan":    c.compileEndCan,
		"cannot":    c.compileCannot,
		"endcannot": c.compileEndCannot,
	}
}

// compileInheritance handles template inheritance
func (c *BladeCompiler) compileInheritance(template *BladeTemplate, content string) string {
	// For templates that extend others, we need to build the inheritance chain
	// This is handled in the engine's buildInheritanceChain method
	return content
}

// compileDirectives compiles all Blade directives in the content
func (c *BladeCompiler) compileDirectives(content string) string {
	// Process directives in order of precedence
	directiveOrder := []string{
		// Comments first
		"php", "endphp",

		// Control structures
		"if", "elseif", "else", "endif",
		"unless", "endunless",

		// Loops
		"foreach", "endforeach", "forelse", "endforelse", "empty",
		"for", "endfor",
		"while", "endwhile",
		"break", "continue",

		// Template inheritance
		"extends", "section", "endsection", "yield", "parent", "show", "stop", "overwrite",

		// Includes
		"include", "includeIf", "includeWhen", "includeFirst",

		// Authentication
		"auth", "endauth", "guest", "endguest",

		// Environment
		"production", "endproduction", "env", "endenv",

		// Conditionals
		"isset", "endisset", "empty", "endempty",

		// Errors
		"error", "enderror",

		// CSRF
		"csrf", "method",

		// Stack
		"stack", "push", "endpush", "prepend", "endprepend",

		// JSON
		"json",

		// Authorization
		"can", "endcan", "cannot", "endcannot",

		// Miscellaneous
		"dd", "dump",
	}

	for _, directiveName := range directiveOrder {
		if compiler, exists := c.directives[directiveName]; exists {
			content = c.processDirective(content, directiveName, compiler)
		}
	}

	return content
}

// processDirective processes a specific directive in the content
func (c *BladeCompiler) processDirective(content, directiveName string, compiler DirectiveCompiler) string {
	// Pattern to match @directiveName or @directiveName(args)
	pattern := fmt.Sprintf(`@%s(?:\s*\(([^)]*)\))?`, regexp.QuoteMeta(directiveName))
	re := regexp.MustCompile(pattern)

	return re.ReplaceAllStringFunc(content, func(match string) string {
		// Extract arguments if present
		argPattern := fmt.Sprintf(`@%s\s*\(([^)]*)\)`, regexp.QuoteMeta(directiveName))
		argRe := regexp.MustCompile(argPattern)

		var args string
		if argMatches := argRe.FindStringSubmatch(match); len(argMatches) > 1 {
			args = strings.TrimSpace(argMatches[1])
		}

		// Call the compiler
		return compiler(args, "")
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
	return "{{switch .}}"
}

func (c *BladeCompiler) compileCase(args string, content string) string {
	condition := c.convertPHPConditionToGo(args)
	return fmt.Sprintf("{{case %s}}", condition)
}

func (c *BladeCompiler) compileDefault(args string, content string) string {
	return "{{default}}"
}

func (c *BladeCompiler) compileEndSwitch(args string, content string) string {
	return "{{end}}"
}

// Loop compilers

func (c *BladeCompiler) compileForeach(args string, content string) string {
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
					return fmt.Sprintf("{{range $%s, $%s := %s}}", key, value, collection)
				}
			} else {
				// Simple iteration: $items as $item
				value := strings.TrimSpace(strings.TrimPrefix(variable, "$"))
				return fmt.Sprintf("{{range $%s := %s}}", value, collection)
			}
		}
	}
	return "{{range .}}"
}

func (c *BladeCompiler) compileEndForeach(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileFor(args string, content string) string {
	// Convert PHP for loop to Go template range
	// This is a simplified implementation
	return "{{/* @for not directly supported, use @foreach instead */}}"
}

func (c *BladeCompiler) compileEndFor(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileWhile(args string, content string) string {
	// Go templates don't have while loops, convert to range with condition
	condition := c.convertPHPConditionToGo(args)
	return fmt.Sprintf("{{/* @while %s - use @foreach with condition instead */}}", condition)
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
					return fmt.Sprintf("{{range $%s, $%s := %s}}", key, value, collection)
				}
			} else {
				// Simple iteration: $items as $item
				value := strings.TrimSpace(strings.TrimPrefix(variable, "$"))
				return fmt.Sprintf("{{range $%s := %s}}", value, collection)
			}
		}
	}
	return "{{range .}}"
}

func (c *BladeCompiler) compileEndForelse(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileEmpty(args string, content string) string {
	return "{{else}}"
}

func (c *BladeCompiler) compileBreak(args string, content string) string {
	return "{{break}}"
}

func (c *BladeCompiler) compileContinue(args string, content string) string {
	return "{{continue}}"
}

// Template inheritance compilers

func (c *BladeCompiler) compileExtends(args string, content string) string {
	// @extends is handled during template loading
	return ""
}

func (c *BladeCompiler) compileSection(args string, content string) string {
	sectionName := strings.Trim(args, `"'`)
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
		return "{{if .auth}}"
	}
	guard := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{if .auth_%s}}", guard)
}

func (c *BladeCompiler) compileEndAuth(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileGuest(args string, content string) string {
	if args == "" {
		return "{{if not .auth}}"
	}
	guard := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{if not .auth_%s}}", guard)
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
	return fmt.Sprintf("{{if or %s}}", strings.Join(conditions, " "))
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
	return fmt.Sprintf("{{push %s}}", stackName)
}

func (c *BladeCompiler) compileEndPush(args string, content string) string {
	return "{{endpush}}"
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
	permission := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{if .can_%s}}", permission)
}

func (c *BladeCompiler) compileEndCan(args string, content string) string {
	return "{{end}}"
}

func (c *BladeCompiler) compileCannot(args string, content string) string {
	permission := strings.Trim(args, `"'`)
	return fmt.Sprintf("{{if not .can_%s}}", permission)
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

		// Convert component name to template name - check for .blade suffix first
		templateName := "components." + strings.ReplaceAll(componentName, "-", "_")

		// Check if the engine has a .blade version of the template
		if c.engine.HasTemplate(templateName + ".blade") {
			templateName = templateName + ".blade"
		}

		// Parse attributes (simplified)
		attrMap := c.parseComponentAttributes(attributes)

		// Build component data
		var dataParams []string
		for key, value := range attrMap {
			dataParams = append(dataParams, fmt.Sprintf(`"%s": %s`, key, value))
		}

		if slot != "" {
			dataParams = append(dataParams, fmt.Sprintf(`"slot": "%s"`, strings.TrimSpace(slot)))
		}

		if len(dataParams) > 0 {
			return fmt.Sprintf(`{{template "%s" (dict %s)}}`, templateName, strings.Join(dataParams, " "))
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

		// Convert component name to template name - check for .blade suffix first
		templateName := "components." + strings.ReplaceAll(componentName, "-", "_")

		// Check if the engine has a .blade version of the template
		if c.engine.HasTemplate(templateName + ".blade") {
			templateName = templateName + ".blade"
		}

		// Parse attributes (simplified)
		attrMap := c.parseComponentAttributes(attributes)

		// Build component data
		var dataParams []string
		for key, value := range attrMap {
			dataParams = append(dataParams, fmt.Sprintf(`"%s": %s`, key, value))
		}

		if len(dataParams) > 0 {
			return fmt.Sprintf(`{{template "%s" (dict %s)}}`, templateName, strings.Join(dataParams, " "))
		}

		return fmt.Sprintf(`{{template "%s" .}}`, templateName)
	})

	return content
}

// parseComponentAttributes parses component attributes
func (c *BladeCompiler) parseComponentAttributes(attributes string) map[string]string {
	attrMap := make(map[string]string)

	// Simple attribute parsing (can be enhanced)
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
				value = fmt.Sprintf(`"%s"`, value)
			}

			attrMap[key] = value
		}
	}

	return attrMap
}

// compileEchos compiles Blade echo statements
func (c *BladeCompiler) compileEchos(content string) string {
	// Unescaped echo: {!! $variable !!}
	unescapedRegex := regexp.MustCompile(`\{!!\s*([^}]+)\s*!!\}`)
	content = unescapedRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := unescapedRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			variable := strings.TrimSpace(matches[1])
			goVar := c.convertPHPVariableToGo(variable)
			return fmt.Sprintf("{{%s | safeHTML}}", goVar)
		}
		return match
	})

	// Escaped echo: {{ $variable }}
	escapedRegex := regexp.MustCompile(`\{\{\s*([^}]+)\s*\}\}`)
	content = escapedRegex.ReplaceAllStringFunc(content, func(match string) string {
		matches := escapedRegex.FindStringSubmatch(match)
		if len(matches) > 1 {
			variable := strings.TrimSpace(matches[1])

			// Skip if it's already a Go template directive
			if strings.HasPrefix(variable, "if ") || strings.HasPrefix(variable, "range ") ||
				strings.HasPrefix(variable, "end") || strings.HasPrefix(variable, "else") ||
				strings.HasPrefix(variable, "template ") || strings.HasPrefix(variable, "define ") ||
				strings.HasPrefix(variable, "block ") || strings.HasPrefix(variable, "with ") {
				return match
			}

			goVar := c.convertPHPVariableToGo(variable)
			return fmt.Sprintf("{{%s}}", goVar)
		}
		return match
	})

	return content
}

// compileVariables converts PHP-style variables to Go template variables
func (c *BladeCompiler) compileVariables(content string) string {
	// This is handled in convertPHPVariableToGo
	return content
}

// convertPHPVariableToGo converts PHP variables to Go template variables
func (c *BladeCompiler) convertPHPVariableToGo(phpVar string) string {
	phpVar = strings.TrimSpace(phpVar)

	// Handle function calls and complex expressions
	if strings.Contains(phpVar, "(") {
		return c.convertPHPExpressionToGo(phpVar)
	}

	// Simple variable: $variable -> .variable
	if strings.HasPrefix(phpVar, "$") {
		varName := strings.TrimPrefix(phpVar, "$")

		// Handle array access: $array['key'] -> .array.key
		if strings.Contains(varName, "[") {
			return c.convertArrayAccess(varName)
		}

		// Handle object property: $object->property -> .object.property
		if strings.Contains(varName, "->") {
			return c.convertObjectProperty(varName)
		}

		return "." + varName
	}

	// String literals
	if strings.HasPrefix(phpVar, `"`) || strings.HasPrefix(phpVar, `'`) {
		return phpVar
	}

	// Numbers
	if regexp.MustCompile(`^\d+(\.\d+)?$`).MatchString(phpVar) {
		return phpVar
	}

	// Boolean literals
	if phpVar == "true" || phpVar == "false" {
		return phpVar
	}

	// If it doesn't start with $, assume it's already a Go template variable
	return phpVar
}

// convertPHPConditionToGo converts PHP conditions to Go template conditions
func (c *BladeCompiler) convertPHPConditionToGo(condition string) string {
	condition = strings.TrimSpace(condition)

	// Convert variables first (before operator replacement)
	varRegex := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*(?:->[a-zA-Z_][a-zA-Z0-9_]*)*)`)
	condition = varRegex.ReplaceAllStringFunc(condition, func(match string) string {
		return c.convertPHPVariableToGo(match)
	})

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

	// Trim whitespace around template directives
	content = regexp.MustCompile(`\s*\{\{\s*`).ReplaceAllString(content, "{{")
	content = regexp.MustCompile(`\s*\}\}\s*`).ReplaceAllString(content, "}}")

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
