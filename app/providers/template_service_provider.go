package providers

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/localization"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/template"
)

// TemplateServiceProvider handles template engine registration
type TemplateServiceProvider struct{}

// NewTemplateServiceProvider creates a new TemplateServiceProvider instance
func NewTemplateServiceProvider() *TemplateServiceProvider {
	return &TemplateServiceProvider{}
}

// Register registers template-related services
func (p *TemplateServiceProvider) Register(app *framework.Application) error {
	// Register Blade template engine as the primary and only template engine
	app.GetContainer().Singleton("template.engine", func() interface{} {
		log := app.GetContainer().MustMake("logger").(logger.Logger)
		viewsPath := filepath.Join("resources", "views")
		debug := app.IsDebug()

		engine := template.NewBladeEngine(viewsPath, log, debug)

		// Add basic template functions that don't require app dependencies
		p.addBasicTemplateFunctions(engine)

		return engine
	})

	return nil
}

// Boot initializes template services
func (p *TemplateServiceProvider) Boot(app *framework.Application) error {
	// Get Blade template engine
	engine := app.GetContainer().MustMake("template.engine").(*template.BladeEngine)

	// Add app-dependent template functions
	p.addAppTemplateFunctions(app, engine)

	// Load templates from resources/views directory
	viewsPath := filepath.Join("resources", "views")
	if err := engine.LoadTemplates(viewsPath); err != nil {
		// Log error but don't fail the application
		log := app.GetContainer().MustMake("logger").(logger.Logger)
		log.Warn("Failed to load templates", logger.ErrorField(err))
	}

	// Set global Blade engine
	template.SetGlobalBladeEngine(engine)

	// Integrate with router
	router := app.GetRouter()
	htmlRenderer := template.NewBladeRender(engine)
	router.SetHTMLTemplate(htmlRenderer)

	return nil
}

// addBasicTemplateFunctions adds basic template functions that don't require app dependencies
func (p *TemplateServiceProvider) addBasicTemplateFunctions(engine template.TemplateEngine) {
	// Add utility functions
	engine.AddFunction("str_limit", func(str string, limit int) string {
		if len(str) <= limit {
			return str
		}
		return str[:limit] + "..."
	})

	engine.AddFunction("str_upper", func(str string) string {
		return strings.ToUpper(str)
	})

	engine.AddFunction("str_lower", func(str string) string {
		return strings.ToLower(str)
	})

	engine.AddFunction("str_title", func(str string) string {
		return strings.Title(str)
	})

	// Add substr function
	engine.AddFunction("substr", func(str string, start int, length ...int) string {
		if start < 0 || start >= len(str) {
			return ""
		}
		if len(length) > 0 {
			end := start + length[0]
			if end > len(str) {
				end = len(str)
			}
			return str[start:end]
		}
		return str[start:]
	})

	// Add date formatting function
	engine.AddFunction("date", func(format string, timestamp ...interface{}) string {
		// This would format dates
		return format
	})

	// Add number formatting function
	engine.AddFunction("number_format", func(number float64, decimals ...int) string {
		// This would format numbers
		return fmt.Sprintf("%.2f", number)
	})

	// Add JSON encoding function
	engine.AddFunction("json", func(v interface{}) string {
		bytes, err := json.Marshal(v)
		if err != nil {
			return "{}"
		}
		return string(bytes)
	})
}

// addAppTemplateFunctions adds template functions that require app dependencies
func (p *TemplateServiceProvider) addAppTemplateFunctions(app *framework.Application, engine template.TemplateEngine) {
	// Add localization functions
	engine.AddFunction("trans", func(key string, params ...interface{}) string {
		if len(params) > 0 {
			if paramMap, ok := params[0].(map[string]interface{}); ok {
				return localization.Trans(key, paramMap)
			}
		}
		return localization.Trans(key)
	})

	engine.AddFunction("choice", func(key string, count int, params ...interface{}) string {
		if len(params) > 0 {
			if paramMap, ok := params[0].(map[string]interface{}); ok {
				return localization.TransChoice(key, count, paramMap)
			}
		}
		return localization.TransChoice(key, count)
	})

	// Add config function
	engine.AddFunction("config", func(key string, defaultValue ...interface{}) interface{} {
		// This would be enhanced to actually get config values by key
		// For now, return the default value
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	})

	// Add environment function
	engine.AddFunction("env", func(key string, defaultValue ...interface{}) interface{} {
		// This would be enhanced to get environment variables
		// For now, return the default value
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	})

	// Add URL generation functions
	engine.AddFunction("url", func(path string) string {
		baseURL := app.GetConfig().App.URL
		if baseURL == "" {
			baseURL = "http://localhost:8080"
		}
		return baseURL + "/" + path
	})

	engine.AddFunction("asset", func(path string) string {
		baseURL := app.GetConfig().App.URL
		if baseURL == "" {
			baseURL = "http://localhost:8080"
		}
		return baseURL + "/assets/" + path
	})

	// Add route function (placeholder for now)
	engine.AddFunction("route", func(name string, params ...interface{}) string {
		// This would be enhanced with actual route generation
		return "/" + name
	})

	// Add old input function (placeholder for now)
	engine.AddFunction("old", func(key string, defaultValue ...interface{}) interface{} {
		// This would return old input values from flash data
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	})

	// Add auth helper functions
	engine.AddFunction("auth", func() interface{} {
		// This would return the authenticated user
		return nil
	})

	engine.AddFunction("guest", func() bool {
		// This would check if user is a guest
		return true
	})

	// Add CSRF token function - this will be overridden by context data
	engine.AddFunction("csrf_token", func() string {
		// This will be overridden by template context data
		return ""
	})

	// Add CSRF field function (Laravel-style helper)
	engine.AddFunction("csrf_field", func() string {
		// This will be overridden by template context data
		return `<input type="hidden" name="_token" value="">`
	})

	// Add CSRF meta function for AJAX requests
	engine.AddFunction("csrf_meta", func() string {
		// This will be overridden by template context data
		return `<meta name="csrf-token" content="">`
	})

	// Add session functions
	engine.AddFunction("session", func(key string, defaultValue ...interface{}) interface{} {
		// This would get session values
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	})

	// Add error functions
	engine.AddFunction("errors", func() interface{} {
		// This would return validation errors
		return map[string][]string{}
	})

}
