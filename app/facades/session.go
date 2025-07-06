package facades

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/session"
)

// Session facade provides static access to session functionality
var Session = &SessionFacade{}

// SessionFacade provides Laravel-like session methods
type SessionFacade struct {
	container *container.Container
}

// SetContainer sets the container instance
func (f *SessionFacade) SetContainer(c *container.Container) {
	f.container = c
}

// getSessionManager returns the session manager instance
func (f *SessionFacade) getSessionManager() *session.Manager {
	if f.container == nil {
		return nil
	}

	managerInstance, err := f.container.Make("session.manager")
	if err != nil {
		return nil
	}

	if manager, ok := managerInstance.(*session.Manager); ok {
		return manager
	}

	return nil
}

// getSessionFromContext extracts session from Gin context
func (f *SessionFacade) getSessionFromContext(c *gin.Context) *session.Session {
	if sessionInterface, exists := c.Get("session"); exists {
		if sess, ok := sessionInterface.(*session.Session); ok {
			return sess
		}
	}
	return nil
}

// SessionStart starts a new session or resumes existing one
func SessionStart(c *gin.Context) error {
	manager := Session.getSessionManager()
	if manager == nil {
		return nil // Return nil instead of undefined error
	}

	sess, err := manager.StartSession(context.Background(), c)
	if err != nil {
		return err
	}

	c.Set("session", sess)
	return nil
}

// SessionGet retrieves a value from the session
func SessionGet(c *gin.Context, key string) interface{} {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	return sess.Get(key)
}

// SessionGetString retrieves a string value from the session
func SessionGetString(c *gin.Context, key string, defaultValue ...string) string {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	return sess.GetString(key)
}

// SessionGetInt retrieves an integer value from the session
func SessionGetInt(c *gin.Context, key string, defaultValue ...int) int {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return 0
	}

	return sess.GetInt(key)
}

// SessionGetBool retrieves a boolean value from the session
func SessionGetBool(c *gin.Context, key string, defaultValue ...bool) bool {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return false
	}

	return sess.GetBool(key)
}

// SessionPut stores a value in the session
func SessionPut(c *gin.Context, key string, value interface{}) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil // Return nil instead of undefined error
	}

	sess.Put(key, value)
	return nil
}

// SessionPush adds a value to an array in the session
func SessionPush(c *gin.Context, key string, value interface{}) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil // Return nil instead of undefined error
	}

	// Get existing array or create new one
	existing := sess.Get(key)
	var arr []interface{}

	if existing != nil {
		if existingArr, ok := existing.([]interface{}); ok {
			arr = existingArr
		} else {
			arr = []interface{}{existing}
		}
	}

	arr = append(arr, value)
	sess.Put(key, arr)
	return nil
}

// SessionHas checks if a key exists in the session
func SessionHas(c *gin.Context, key string) bool {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return false
	}

	return sess.Has(key)
}

// SessionExists checks if any of the given keys exist in the session
func SessionExists(c *gin.Context, keys ...string) bool {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return false
	}

	for _, key := range keys {
		if sess.Has(key) {
			return true
		}
	}
	return false
}

// SessionMissing checks if any of the given keys are missing from the session
func SessionMissing(c *gin.Context, keys ...string) bool {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return true
	}

	for _, key := range keys {
		if !sess.Has(key) {
			return true
		}
	}
	return false
}

// SessionForget removes a key from the session
func SessionForget(c *gin.Context, keys ...string) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil // Return nil instead of undefined error
	}

	sess.Forget(keys...)
	return nil
}

// SessionFlush removes all data from the session
func SessionFlush(c *gin.Context) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil // Return nil instead of undefined error
	}

	sess.Flush()
	return nil
}

// SessionRegenerate regenerates the session ID
func SessionRegenerate(c *gin.Context, destroy ...bool) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil // Return nil instead of undefined error
	}

	destroyOld := false
	if len(destroy) > 0 {
		destroyOld = destroy[0]
	}

	return sess.Regenerate(context.Background(), destroyOld)
}

// SessionInvalidate invalidates the session
func SessionInvalidate(c *gin.Context) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil // Return nil instead of undefined error
	}

	return sess.Destroy(context.Background())
}

// SessionMigrate migrates the session (alias for regenerate)
func SessionMigrate(c *gin.Context, destroy ...bool) error {
	return SessionRegenerate(c, destroy...)
}

// SessionSave saves the session
func SessionSave(c *gin.Context) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil // Return nil instead of undefined error
	}

	return sess.Save(context.Background(), c)
}

// SessionGetId returns the session ID
func SessionGetId(c *gin.Context) string {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return ""
	}

	return sess.ID()
}

// SessionSetId sets the session ID (not supported in current implementation)
func SessionSetId(c *gin.Context, id string) error {
	// Not supported in current session implementation
	return nil
}

// SessionGetName returns the session name (not supported in current implementation)
func SessionGetName(c *gin.Context) string {
	// Not supported in current session implementation
	return "golaravel_session"
}

// SessionSetName sets the session name (not supported in current implementation)
func SessionSetName(c *gin.Context, name string) error {
	// Not supported in current session implementation
	return nil
}

// SessionAll returns all session data
func SessionAll(c *gin.Context) map[string]interface{} {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return make(map[string]interface{})
	}

	return sess.All()
}

// SessionOnly returns only the specified keys from session
func SessionOnly(c *gin.Context, keys ...string) map[string]interface{} {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return make(map[string]interface{})
	}

	result := make(map[string]interface{})
	for _, key := range keys {
		if sess.Has(key) {
			result[key] = sess.Get(key)
		}
	}
	return result
}

// SessionExcept returns all session data except the specified keys
func SessionExcept(c *gin.Context, keys ...string) map[string]interface{} {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return make(map[string]interface{})
	}

	all := sess.All()
	result := make(map[string]interface{})

	for k, v := range all {
		exclude := false
		for _, excludeKey := range keys {
			if k == excludeKey {
				exclude = true
				break
			}
		}
		if !exclude {
			result[k] = v
		}
	}
	return result
}

// SessionPull retrieves and removes a value from the session
func SessionPull(c *gin.Context, key string, defaultValue ...interface{}) interface{} {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return nil
	}

	value := sess.Get(key)
	if value == nil && len(defaultValue) > 0 {
		value = defaultValue[0]
	}

	sess.Remove(key)
	return value
}

// SessionIncrement increments a numeric value in the session
func SessionIncrement(c *gin.Context, key string, amount ...int) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	increment := 1
	if len(amount) > 0 {
		increment = amount[0]
	}

	current := sess.GetInt(key)
	sess.Put(key, current+increment)
	return nil
}

// SessionDecrement decrements a numeric value in the session
func SessionDecrement(c *gin.Context, key string, amount ...int) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	decrement := 1
	if len(amount) > 0 {
		decrement = amount[0]
	}

	current := sess.GetInt(key)
	sess.Put(key, current-decrement)
	return nil
}

// SessionFlash stores a flash message
func SessionFlash(c *gin.Context, key string, message interface{}) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	sess.Flash(key, message)
	return nil
}

// SessionFlashNow stores a flash message for the current request
func SessionFlashNow(c *gin.Context, key string, message interface{}) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	// Store in current session data instead of flash
	sess.Put(key, message)
	return nil
}

// SessionReflash reflashes all flash data
func SessionReflash(c *gin.Context) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	sess.Reflash()
	return nil
}

// SessionKeep keeps flash data for another request
func SessionKeep(c *gin.Context, keys ...string) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	sess.KeepFlash(keys...)
	return nil
}

// SessionGetFlashed returns all flash data
func SessionGetFlashed(c *gin.Context) map[string]interface{} {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return make(map[string]interface{})
	}

	// Get all flash data
	all := sess.All()
	result := make(map[string]interface{})

	for k, v := range all {
		if len(k) > 7 && k[:7] == "_flash." {
			result[k[7:]] = v
		}
	}
	return result
}

// SessionGetOldInput returns old input data
func SessionGetOldInput(c *gin.Context, key ...string) interface{} {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	if len(key) > 0 {
		return sess.GetFlash("_old_input." + key[0])
	}

	return sess.GetFlash("_old_input")
}

// SessionFlashInput flashes input data
func SessionFlashInput(c *gin.Context, input map[string]interface{}) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	sess.Flash("_old_input", input)
	return nil
}

// SessionFlashOnly flashes only specified input keys
func SessionFlashOnly(c *gin.Context, keys ...string) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	// Get request data (this is a simplified implementation)
	input := make(map[string]interface{})
	for _, key := range keys {
		if value := c.PostForm(key); value != "" {
			input[key] = value
		}
	}

	sess.Flash("_old_input", input)
	return nil
}

// SessionFlashExcept flashes input data except specified keys
func SessionFlashExcept(c *gin.Context, keys ...string) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	// Get all form data (this is a simplified implementation)
	input := make(map[string]interface{})
	c.Request.ParseForm()

	for key, values := range c.Request.Form {
		exclude := false
		for _, excludeKey := range keys {
			if key == excludeKey {
				exclude = true
				break
			}
		}
		if !exclude && len(values) > 0 {
			input[key] = values[0]
		}
	}

	sess.Flash("_old_input", input)
	return nil
}

// SessionToken returns the CSRF token
func SessionToken(c *gin.Context) string {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return ""
	}

	return sess.GetString("_token")
}

// SessionRegenerateToken regenerates the CSRF token
func SessionRegenerateToken(c *gin.Context) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	// Generate a simple token (in production, use a proper CSRF token generator)
	token := "csrf_token_" + sess.ID()
	sess.Put("_token", token)
	return nil
}

// SessionPreviousUrl returns the previous URL
func SessionPreviousUrl(c *gin.Context) string {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return ""
	}

	return sess.GetString("_previous_url")
}

// SessionSetPreviousUrl sets the previous URL
func SessionSetPreviousUrl(c *gin.Context, url string) error {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return nil
	}

	sess.Put("_previous_url", url)
	return nil
}

// Convenience methods for common flash messages

// SessionWithErrors flashes error messages
func SessionWithErrors(c *gin.Context, errors map[string][]string) error {
	return SessionFlash(c, "errors", errors)
}

// SessionWithMessage flashes a general message
func SessionWithMessage(c *gin.Context, message string) error {
	return SessionFlash(c, "message", message)
}

// SessionWithSuccess flashes a success message
func SessionWithSuccess(c *gin.Context, message string) error {
	return SessionFlash(c, "success", message)
}

// SessionWithError flashes an error message
func SessionWithError(c *gin.Context, message string) error {
	return SessionFlash(c, "error", message)
}

// SessionWithWarning flashes a warning message
func SessionWithWarning(c *gin.Context, message string) error {
	return SessionFlash(c, "warning", message)
}

// SessionWithInfo flashes an info message
func SessionWithInfo(c *gin.Context, message string) error {
	return SessionFlash(c, "info", message)
}

// SessionGetErrors returns error messages
func SessionGetErrors(c *gin.Context) map[string][]string {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return make(map[string][]string)
	}

	if errors := sess.GetFlash("errors"); errors != nil {
		if errMap, ok := errors.(map[string][]string); ok {
			return errMap
		}
	}
	return make(map[string][]string)
}

// SessionGetMessage returns a general message
func SessionGetMessage(c *gin.Context) string {
	return SessionGetFlashString(c, "message")
}

// SessionGetSuccess returns a success message
func SessionGetSuccess(c *gin.Context) string {
	return SessionGetFlashString(c, "success")
}

// SessionGetError returns an error message
func SessionGetError(c *gin.Context) string {
	return SessionGetFlashString(c, "error")
}

// SessionGetWarning returns a warning message
func SessionGetWarning(c *gin.Context) string {
	return SessionGetFlashString(c, "warning")
}

// SessionGetInfo returns an info message
func SessionGetInfo(c *gin.Context) string {
	return SessionGetFlashString(c, "info")
}

// SessionGetFlashString is a helper to get flash strings
func SessionGetFlashString(c *gin.Context, key string) string {
	sess := Session.getSessionFromContext(c)
	if sess == nil {
		return ""
	}

	return sess.GetFlashString(key)
}
