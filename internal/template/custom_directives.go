package template

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// DirectiveHandler defines the function signature for custom directives
type DirectiveHandler func(args string) string

// DirectiveManager manages custom HTML template directives
type DirectiveManager struct {
	mu         sync.RWMutex
	directives map[string]DirectiveHandler
}

// NewDirectiveManager creates a new directive manager
func NewDirectiveManager() *DirectiveManager {
	manager := &DirectiveManager{
		directives: make(map[string]DirectiveHandler),
	}

	// Register built-in directives
	manager.registerBuiltinDirectives()

	return manager
}

// Directive registers a custom directive
func (m *DirectiveManager) Directive(name string, handler DirectiveHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.directives[name] = handler
}

// HasDirective checks if a directive exists
func (m *DirectiveManager) HasDirective(name string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, exists := m.directives[name]
	return exists
}

// GetDirective returns a directive handler
func (m *DirectiveManager) GetDirective(name string) (DirectiveHandler, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	handler, exists := m.directives[name]
	return handler, exists
}

// RemoveDirective removes a custom directive
func (m *DirectiveManager) RemoveDirective(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.directives, name)
}

// ListDirectives returns all registered directive names
func (m *DirectiveManager) ListDirectives() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	names := make([]string, 0, len(m.directives))
	for name := range m.directives {
		names = append(names, name)
	}

	return names
}

// CompileDirectives processes custom directives in template content
func (m *DirectiveManager) CompileDirectives(content string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := content

	// Process each registered directive
	for name, handler := range m.directives {
		result = m.processDirective(result, name, handler)
	}

	return result
}

// processDirective processes a specific directive in the content
func (m *DirectiveManager) processDirective(content, name string, handler DirectiveHandler) string {
	// Pattern to match @directiveName or @directiveName(args)
	pattern := fmt.Sprintf(`@%s(?:\s*\(([^)]*)\))?`, regexp.QuoteMeta(name))
	re := regexp.MustCompile(pattern)

	return re.ReplaceAllStringFunc(content, func(match string) string {
		// Extract arguments if present
		argPattern := fmt.Sprintf(`@%s\s*\(([^)]*)\)`, regexp.QuoteMeta(name))
		argRe := regexp.MustCompile(argPattern)

		var args string
		if argMatches := argRe.FindStringSubmatch(match); len(argMatches) > 1 {
			args = strings.TrimSpace(argMatches[1])
			// Strip quotes from arguments for custom directives
			args = stripQuotes(args)
		}

		// Call the handler
		return handler(args)
	})
}

// stripQuotes removes surrounding quotes from a string
func stripQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// registerBuiltinDirectives registers built-in custom directives
func (m *DirectiveManager) registerBuiltinDirectives() {
	// @json directive for JSON encoding
	m.Directive("json", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{%s | json}}`, args)
	})

	// @route directive for route generation
	m.Directive("route", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{route %s}}`, args)
	})

	// @asset directive for asset URL generation
	m.Directive("asset", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{asset %s}}`, args)
	})

	// @config directive for configuration values
	m.Directive("config", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{config %s}}`, args)
	})

	// @env directive for environment variables
	m.Directive("env", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{env %s}}`, args)
	})

	// @trans directive for translations
	m.Directive("trans", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{trans %s}}`, args)
	})

	// @choice directive for pluralization
	m.Directive("choice", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{choice %s}}`, args)
	})

	// @dd directive for dump and die (debug)
	m.Directive("dd", func(args string) string {
		if args == "" {
			return `{{dd .}}`
		}
		return fmt.Sprintf(`{{dd %s}}`, args)
	})

	// @dump directive for variable dumping
	m.Directive("dump", func(args string) string {
		if args == "" {
			return `{{dump .}}`
		}
		return fmt.Sprintf(`{{dump %s}}`, args)
	})

	// @vite directive for Vite asset loading
	m.Directive("vite", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{vite %s}}`, args)
	})

	// @mix directive for Laravel Mix asset loading
	m.Directive("mix", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{mix %s}}`, args)
	})

	// @error directive for displaying validation errors
	m.Directive("error", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if index .errors %s}}{{range index .errors %s}}<span class="error">{{.}}</span>{{end}}{{end}}`, args, args)
	})

	// @old directive for old input values
	m.Directive("old", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{old %s}}`, args)
	})

	// @selected directive for select option selection
	m.Directive("selected", func(args string) string {
		if args == "" {
			return ""
		}
		parts := strings.Split(args, ",")
		if len(parts) >= 2 {
			return fmt.Sprintf(`{{if eq %s %s}}selected{{end}}`, strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
		return ""
	})

	// @checked directive for checkbox/radio checking
	m.Directive("checked", func(args string) string {
		if args == "" {
			return ""
		}
		parts := strings.Split(args, ",")
		if len(parts) >= 2 {
			return fmt.Sprintf(`{{if eq %s %s}}checked{{end}}`, strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
		return ""
	})

	// @disabled directive for form element disabling
	m.Directive("disabled", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if %s}}disabled{{end}}`, args)
	})

	// @readonly directive for form element readonly
	m.Directive("readonly", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if %s}}readonly{{end}}`, args)
	})

	// @required directive for form element required
	m.Directive("required", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if %s}}required{{end}}`, args)
	})

	// @class directive for conditional CSS classes
	m.Directive("class", func(args string) string {
		if args == "" {
			return ""
		}
		// Parse class conditions: @class(['active' => $isActive, 'disabled' => $isDisabled])
		return fmt.Sprintf(`{{class %s}}`, args)
	})

	// @style directive for conditional inline styles
	m.Directive("style", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{style %s}}`, args)
	})

	// @once directive for rendering content only once
	m.Directive("once", func(args string) string {
		return `{{once}}`
	})

	// @endonce directive
	m.Directive("endonce", func(args string) string {
		return `{{endonce}}`
	})

	// @pushonce directive for pushing content only once
	m.Directive("pushonce", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{pushonce %s}}`, args)
	})

	// @endpushonce directive
	m.Directive("endpushonce", func(args string) string {
		return `{{endpushonce}}`
	})

	// @verbatim directive for raw content
	m.Directive("verbatim", func(args string) string {
		return `{{verbatim}}`
	})

	// @endverbatim directive
	m.Directive("endverbatim", func(args string) string {
		return `{{endverbatim}}`
	})

	// @production directive for production-only content
	m.Directive("production", func(args string) string {
		return `{{if eq (env "APP_ENV") "production"}}`
	})

	// @endproduction directive
	m.Directive("endproduction", func(args string) string {
		return `{{end}}`
	})

	// @env directive for environment-specific content
	m.Directive("envDirective", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if eq (env "APP_ENV") %s}}`, args)
	})

	// @endenv directive
	m.Directive("endenv", func(args string) string {
		return `{{end}}`
	})

	// @hasSection directive for checking if section exists
	m.Directive("hasSection", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if hasSection %s}}`, args)
	})

	// @sectionMissing directive for checking if section is missing
	m.Directive("sectionMissing", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if not (hasSection %s)}}`, args)
	})

	// @canany directive for checking multiple permissions
	m.Directive("canany", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if canany %s}}`, args)
	})

	// @cannot directive for checking lack of permission
	m.Directive("cannot", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if not (can %s)}}`, args)
	})

	// @can directive for checking permission
	m.Directive("can", func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if can %s}}`, args)
	})

	// @endcan, @endcannot, @endcanany directives
	m.Directive("endcan", func(args string) string {
		return `{{end}}`
	})

	m.Directive("endcannot", func(args string) string {
		return `{{end}}`
	})

	m.Directive("endcanany", func(args string) string {
		return `{{end}}`
	})
}

// ConditionalDirective creates a conditional directive
type ConditionalDirective struct {
	condition func(args string) bool
	handler   DirectiveHandler
}

// NewConditionalDirective creates a new conditional directive
func NewConditionalDirective(condition func(args string) bool, handler DirectiveHandler) *ConditionalDirective {
	return &ConditionalDirective{
		condition: condition,
		handler:   handler,
	}
}

// Handle processes the directive conditionally
func (d *ConditionalDirective) Handle(args string) string {
	if d.condition(args) {
		return d.handler(args)
	}
	return ""
}

// ChainedDirective allows chaining multiple directive handlers
type ChainedDirective struct {
	handlers []DirectiveHandler
}

// NewChainedDirective creates a new chained directive
func NewChainedDirective(handlers ...DirectiveHandler) *ChainedDirective {
	return &ChainedDirective{
		handlers: handlers,
	}
}

// Handle processes the directive through all handlers
func (d *ChainedDirective) Handle(args string) string {
	result := args
	for _, handler := range d.handlers {
		result = handler(result)
	}
	return result
}

// ParameterizedDirective allows directives with multiple parameters
type ParameterizedDirective struct {
	handler func(params map[string]string) string
}

// NewParameterizedDirective creates a new parameterized directive
func NewParameterizedDirective(handler func(params map[string]string) string) *ParameterizedDirective {
	return &ParameterizedDirective{
		handler: handler,
	}
}

// Handle processes the directive with parsed parameters
func (d *ParameterizedDirective) Handle(args string) string {
	params := d.parseParameters(args)
	return d.handler(params)
}

// parseParameters parses directive parameters
func (d *ParameterizedDirective) parseParameters(args string) map[string]string {
	params := make(map[string]string)

	// Simple parameter parsing (key=value, key=value)
	if args == "" {
		return params
	}

	// Split by comma and parse key=value pairs
	parts := strings.Split(args, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if keyValue := strings.SplitN(part, "=", 2); len(keyValue) == 2 {
			key := strings.TrimSpace(keyValue[0])
			value := strings.TrimSpace(keyValue[1])
			// Remove quotes if present
			if (strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`)) ||
				(strings.HasPrefix(value, `'`) && strings.HasSuffix(value, `'`)) {
				value = value[1 : len(value)-1]
			}
			params[key] = value
		}
	}

	return params
}

// Common directive helpers

// CreateAssetDirective creates an asset URL directive
func CreateAssetDirective(assetPath string) DirectiveHandler {
	return func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`<link rel="stylesheet" href="%s/%s">`, assetPath, args)
	}
}

// CreateScriptDirective creates a script inclusion directive
func CreateScriptDirective(scriptPath string) DirectiveHandler {
	return func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`<script src="%s/%s"></script>`, scriptPath, args)
	}
}

// CreateConditionalClassDirective creates a conditional CSS class directive
func CreateConditionalClassDirective() DirectiveHandler {
	return func(args string) string {
		if args == "" {
			return ""
		}
		// Parse class conditions and generate appropriate template code
		return fmt.Sprintf(`{{conditionalClass %s}}`, args)
	}
}

// CreateAuthDirective creates an authentication-based directive
func CreateAuthDirective(guardName string) DirectiveHandler {
	return func(args string) string {
		return fmt.Sprintf(`{{if (auth "%s")}}`, guardName)
	}
}

// CreateRoleDirective creates a role-based directive
func CreateRoleDirective() DirectiveHandler {
	return func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if (hasRole %s)}}`, args)
	}
}

// CreatePermissionDirective creates a permission-based directive
func CreatePermissionDirective() DirectiveHandler {
	return func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{if (hasPermission %s)}}`, args)
	}
}

// CreateDateDirective creates a date formatting directive
func CreateDateDirective() DirectiveHandler {
	return func(args string) string {
		if args == "" {
			return ""
		}
		parts := strings.Split(args, ",")
		if len(parts) >= 2 {
			return fmt.Sprintf(`{{formatDate %s %s}}`, strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
		return fmt.Sprintf(`{{formatDate %s}}`, args)
	}
}

// CreateCurrencyDirective creates a currency formatting directive
func CreateCurrencyDirective() DirectiveHandler {
	return func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{formatCurrency %s}}`, args)
	}
}

// CreateNumberDirective creates a number formatting directive
func CreateNumberDirective() DirectiveHandler {
	return func(args string) string {
		if args == "" {
			return ""
		}
		return fmt.Sprintf(`{{formatNumber %s}}`, args)
	}
}
