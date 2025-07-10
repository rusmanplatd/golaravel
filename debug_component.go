package main

import (
	"fmt"
	"log"
	"os"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/template"
)

type MockLogger struct{}

func (m *MockLogger) Debug(msg string, fields ...logger.Field)                                {}
func (m *MockLogger) Info(msg string, fields ...logger.Field)                                 {}
func (m *MockLogger) Warn(msg string, fields ...logger.Field)                                 {}
func (m *MockLogger) Error(msg string, fields ...logger.Field)                                {}
func (m *MockLogger) Fatal(msg string, fields ...logger.Field)                                {}
func (m *MockLogger) Emergency(msg string, fields ...logger.Field)                            {}
func (m *MockLogger) Alert(msg string, fields ...logger.Field)                                {}
func (m *MockLogger) Critical(msg string, fields ...logger.Field)                             {}
func (m *MockLogger) Notice(msg string, fields ...logger.Field)                               {}
func (m *MockLogger) Log(level logger.LogLevel, msg string, fields ...logger.Field)           {}
func (m *MockLogger) WithContext(ctx interface{}) logger.Logger                               { return m }
func (m *MockLogger) WithFields(fields ...logger.Field) logger.Logger                         { return m }
func (m *MockLogger) WithChannel(channel string) logger.Logger                                { return m }
func (m *MockLogger) Channel(name string) logger.Logger                                       { return m }
func (m *MockLogger) Stack(channels ...string) logger.Logger                                  { return m }
func (m *MockLogger) Write(level logger.LogLevel, msg string, context map[string]interface{}) {}
func (m *MockLogger) Listen(callback func(logger.LogEntry))                                   {}
func (m *MockLogger) Profile(name string) func()                                              { return func() {} }
func (m *MockLogger) Deprecation(msg string, fields ...logger.Field)                          {}
func (m *MockLogger) When(condition bool) logger.ConditionalLogger                            { return nil }
func (m *MockLogger) Unless(condition bool) logger.ConditionalLogger                          { return nil }
func (m *MockLogger) Sync() error                                                             { return nil }

func main() {
	// Create test directory
	tempDir, err := os.MkdirTemp("", "blade_test")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Create blade engine
	mockLogger := &MockLogger{}
	engine := template.NewBladeEngine(tempDir, mockLogger, true)

	// Add component template
	componentContent := `<div class="alert {{ .Type }}">{{ .Message }}</div>`
	err = engine.AddTemplate("components.alert", componentContent)
	if err != nil {
		log.Fatal("Failed to add component template:", err)
	}

	// Add template using component
	templateContent := `<x-alert type="success" message="Success!" />`
	err = engine.AddTemplate("test", templateContent)
	if err != nil {
		log.Fatal("Failed to add template:", err)
	}

	// Debug: Let's see what the compiled template looks like
	fmt.Println("=== DEBUGGING COMPONENT COMPILATION ===")

	// Render the template
	result, err := engine.Render("test", map[string]interface{}{})
	if err != nil {
		log.Fatal("Failed to render template:", err)
	}

	fmt.Printf("Rendered result: %s\n", result)
	fmt.Printf("Expected: <div class=\"alert success\">Success!</div>\n")
}
