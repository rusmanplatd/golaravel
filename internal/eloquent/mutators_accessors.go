package eloquent

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/container"
	"golang.org/x/crypto/bcrypt"
)

// Mutator represents a mutator function for a model attribute
type Mutator func(value interface{}) interface{}

// Accessor represents an accessor function for a model attribute
type Accessor func(value interface{}) interface{}

// CastType represents the type to cast an attribute to
type CastType string

const (
	CastString     CastType = "string"
	CastInt        CastType = "int"
	CastFloat      CastType = "float"
	CastBool       CastType = "bool"
	CastArray      CastType = "array"
	CastObject     CastType = "object"
	CastCollection CastType = "collection"
	CastDate       CastType = "date"
	CastDateTime   CastType = "datetime"
	CastTimestamp  CastType = "timestamp"
	CastJSON       CastType = "json"
	CastEncrypted  CastType = "encrypted"
	CastHashed     CastType = "hashed"
)

// AttributeManager manages mutators, accessors, and casts for model attributes
type AttributeManager struct {
	mutators  map[string]Mutator
	accessors map[string]Accessor
	casts     map[string]CastType
}

// NewAttributeManager creates a new attribute manager
func NewAttributeManager() *AttributeManager {
	return &AttributeManager{
		mutators:  make(map[string]Mutator),
		accessors: make(map[string]Accessor),
		casts:     make(map[string]CastType),
	}
}

// SetMutator sets a mutator for an attribute
func (am *AttributeManager) SetMutator(attribute string, mutator Mutator) {
	am.mutators[attribute] = mutator
}

// SetAccessor sets an accessor for an attribute
func (am *AttributeManager) SetAccessor(attribute string, accessor Accessor) {
	am.accessors[attribute] = accessor
}

// SetCast sets a cast type for an attribute
func (am *AttributeManager) SetCast(attribute string, castType CastType) {
	am.casts[attribute] = castType
}

// SetCasts sets multiple cast types
func (am *AttributeManager) SetCasts(casts map[string]CastType) {
	for attribute, castType := range casts {
		am.casts[attribute] = castType
	}
}

// GetMutator gets a mutator for an attribute
func (am *AttributeManager) GetMutator(attribute string) (Mutator, bool) {
	mutator, exists := am.mutators[attribute]
	return mutator, exists
}

// GetAccessor gets an accessor for an attribute
func (am *AttributeManager) GetAccessor(attribute string) (Accessor, bool) {
	accessor, exists := am.accessors[attribute]
	return accessor, exists
}

// GetCast gets a cast type for an attribute
func (am *AttributeManager) GetCast(attribute string) (CastType, bool) {
	castType, exists := am.casts[attribute]
	return castType, exists
}

// HasMutator checks if an attribute has a mutator
func (am *AttributeManager) HasMutator(attribute string) bool {
	_, exists := am.mutators[attribute]
	return exists
}

// HasAccessor checks if an attribute has an accessor
func (am *AttributeManager) HasAccessor(attribute string) bool {
	_, exists := am.accessors[attribute]
	return exists
}

// HasCast checks if an attribute has a cast
func (am *AttributeManager) HasCast(attribute string) bool {
	_, exists := am.casts[attribute]
	return exists
}

// MutateAttribute applies a mutator to an attribute value
func (am *AttributeManager) MutateAttribute(attribute string, value interface{}) interface{} {
	// Apply mutator if exists
	if mutator, exists := am.mutators[attribute]; exists {
		value = mutator(value)
	}

	// Apply cast if exists
	if castType, exists := am.casts[attribute]; exists {
		value = am.castAttribute(value, castType)
	}

	return value
}

// AccessAttribute applies an accessor to an attribute value
func (am *AttributeManager) AccessAttribute(attribute string, value interface{}) interface{} {
	// Apply cast if exists
	if castType, exists := am.casts[attribute]; exists {
		value = am.castAttribute(value, castType)
	}

	// Apply accessor if exists
	if accessor, exists := am.accessors[attribute]; exists {
		value = accessor(value)
	}

	return value
}

// castAttribute casts an attribute value to the specified type
func (am *AttributeManager) castAttribute(value interface{}, castType CastType) interface{} {
	if value == nil {
		return nil
	}

	switch castType {
	case CastString:
		return am.castToString(value)
	case CastInt:
		return am.castToInt(value)
	case CastFloat:
		return am.castToFloat(value)
	case CastBool:
		return am.castToBool(value)
	case CastArray:
		return am.castToArray(value)
	case CastObject:
		return am.castToObject(value)
	case CastCollection:
		return am.castToCollection(value)
	case CastDate:
		return am.castToDate(value)
	case CastDateTime:
		return am.castToDateTime(value)
	case CastTimestamp:
		return am.castToTimestamp(value)
	case CastJSON:
		return am.castToJSON(value)
	case CastEncrypted:
		return am.castToEncrypted(value)
	case CastHashed:
		return am.castToHashed(value)
	default:
		return value
	}
}

// castToString casts value to string
func (am *AttributeManager) castToString(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", v)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	case float32, float64:
		return fmt.Sprintf("%f", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case time.Time:
		return v.Format(time.RFC3339)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// castToInt casts value to int
func (am *AttributeManager) castToInt(value interface{}) int {
	switch v := value.(type) {
	case int:
		return v
	case int8:
		return int(v)
	case int16:
		return int(v)
	case int32:
		return int(v)
	case int64:
		return int(v)
	case uint:
		return int(v)
	case uint8:
		return int(v)
	case uint16:
		return int(v)
	case uint32:
		return int(v)
	case uint64:
		return int(v)
	case float32:
		return int(v)
	case float64:
		return int(v)
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
		return 0
	case bool:
		if v {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// castToFloat casts value to float64
func (am *AttributeManager) castToFloat(value interface{}) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int, int8, int16, int32, int64:
		return float64(reflect.ValueOf(v).Int())
	case uint, uint8, uint16, uint32, uint64:
		return float64(reflect.ValueOf(v).Uint())
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
		return 0.0
	case bool:
		if v {
			return 1.0
		}
		return 0.0
	default:
		return 0.0
	}
}

// castToBool casts value to bool
func (am *AttributeManager) castToBool(value interface{}) bool {
	switch v := value.(type) {
	case bool:
		return v
	case int, int8, int16, int32, int64:
		return reflect.ValueOf(v).Int() != 0
	case uint, uint8, uint16, uint32, uint64:
		return reflect.ValueOf(v).Uint() != 0
	case float32, float64:
		return reflect.ValueOf(v).Float() != 0.0
	case string:
		lower := strings.ToLower(v)
		return lower == "true" || lower == "1" || lower == "yes" || lower == "on"
	default:
		return false
	}
}

// castToArray casts value to []interface{}
func (am *AttributeManager) castToArray(value interface{}) []interface{} {
	switch v := value.(type) {
	case []interface{}:
		return v
	case string:
		var result []interface{}
		if err := json.Unmarshal([]byte(v), &result); err == nil {
			return result
		}
		return []interface{}{v}
	default:
		// Use reflection to convert slice types
		rv := reflect.ValueOf(value)
		if rv.Kind() == reflect.Slice {
			result := make([]interface{}, rv.Len())
			for i := 0; i < rv.Len(); i++ {
				result[i] = rv.Index(i).Interface()
			}
			return result
		}
		return []interface{}{value}
	}
}

// castToObject casts value to map[string]interface{}
func (am *AttributeManager) castToObject(value interface{}) map[string]interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		return v
	case string:
		var result map[string]interface{}
		if err := json.Unmarshal([]byte(v), &result); err == nil {
			return result
		}
		return map[string]interface{}{"value": v}
	default:
		// Use reflection to convert struct types
		rv := reflect.ValueOf(value)
		if rv.Kind() == reflect.Ptr {
			rv = rv.Elem()
		}
		if rv.Kind() == reflect.Struct {
			result := make(map[string]interface{})
			rt := rv.Type()
			for i := 0; i < rv.NumField(); i++ {
				field := rt.Field(i)
				if field.IsExported() {
					result[field.Name] = rv.Field(i).Interface()
				}
			}
			return result
		}
		return map[string]interface{}{"value": value}
	}
}

// castToCollection casts value to Collection (same as array for now)
func (am *AttributeManager) castToCollection(value interface{}) []interface{} {
	return am.castToArray(value)
}

// castToDate casts value to time.Time (date only)
func (am *AttributeManager) castToDate(value interface{}) time.Time {
	switch v := value.(type) {
	case time.Time:
		// Return date only (midnight)
		return time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, v.Location())
	case string:
		if t, err := time.Parse("2006-01-02", v); err == nil {
			return t
		}
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
		}
		return time.Time{}
	case int64:
		return time.Unix(v, 0)
	default:
		return time.Time{}
	}
}

// castToDateTime casts value to time.Time
func (am *AttributeManager) castToDateTime(value interface{}) time.Time {
	switch v := value.(type) {
	case time.Time:
		return v
	case string:
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t
		}
		if t, err := time.Parse("2006-01-02 15:04:05", v); err == nil {
			return t
		}
		return time.Time{}
	case int64:
		return time.Unix(v, 0)
	default:
		return time.Time{}
	}
}

// castToTimestamp casts value to Unix timestamp
func (am *AttributeManager) castToTimestamp(value interface{}) int64 {
	switch v := value.(type) {
	case time.Time:
		return v.Unix()
	case int64:
		return v
	case int:
		return int64(v)
	case string:
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t.Unix()
		}
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
		return 0
	default:
		return 0
	}
}

// castToJSON casts value to JSON string
func (am *AttributeManager) castToJSON(value interface{}) string {
	if bytes, err := json.Marshal(value); err == nil {
		return string(bytes)
	}
	return ""
}

// castToEncrypted casts value to encrypted string
func (am *AttributeManager) castToEncrypted(value interface{}) string {
	// Laravel-style encryption implementation
	// TODO: In a real implementation, this would use encryption

	// Convert value to string
	strValue := am.castToString(value)
	if strValue == "" {
		return ""
	}

	// Get encrypter from container
	c := container.GetInstance()
	encrypterInterface, err := c.Make("encrypter")
	if err != nil {
		// Log error and return unencrypted value
		log.Printf("Failed to get encrypter: %v", err)
		return strValue
	}

	// Cast to encrypter interface
	encrypter, ok := encrypterInterface.(Encrypter)
	if !ok {
		// Log error and return unencrypted value
		log.Printf("Invalid encrypter type")
		return strValue
	}

	// Encrypt the value
	encrypted, err := encrypter.Encrypt(strValue)
	if err != nil {
		// Log error and return unencrypted value
		log.Printf("Encryption failed: %v", err)
		return strValue
	}

	return encrypted
}

// castToHashed casts value to hashed string
func (am *AttributeManager) castToHashed(value interface{}) string {
	// Laravel-style hashing implementation
	// TODO: In a real implementation, this would use hashing

	// Convert value to string
	strValue := am.castToString(value)
	if strValue == "" {
		return ""
	}

	// Get hasher from container
	c := container.GetInstance()
	hasherInterface, err := c.Make("hasher")
	if err != nil {
		// Log error and return unhashed value
		log.Printf("Failed to get hasher: %v", err)
		return strValue
	}

	// Cast to hasher interface
	hasher, ok := hasherInterface.(Hasher)
	if !ok {
		// Log error and return unhashed value
		log.Printf("Invalid hasher type")
		return strValue
	}

	// Hash the value
	hashed, err := hasher.Hash(strValue)
	if err != nil {
		// Log error and return unhashed value
		log.Printf("Hashing failed: %v", err)
		return strValue
	}

	return hashed
}

// Encrypter interface for encryption
type Encrypter interface {
	// Encrypt encrypts a value
	Encrypt(value string) (string, error)
	// Decrypt decrypts a value
	Decrypt(encrypted string) (string, error)
}

// Hasher interface for hashing
type Hasher interface {
	// Hash hashes a value
	Hash(value string) (string, error)
	// Check checks if a value matches a hash
	Check(value string, hash string) bool
}

// DefaultEncrypter is the default encrypter implementation
type DefaultEncrypter struct {
	key []byte
}

// NewDefaultEncrypter creates a new default encrypter
func NewDefaultEncrypter(key string) *DefaultEncrypter {
	// Use SHA-256 to get a 32-byte key for AES-256
	hasher := sha256.New()
	hasher.Write([]byte(key))
	return &DefaultEncrypter{
		key: hasher.Sum(nil),
	}
}

// Encrypt encrypts a value using AES-256-GCM
func (e *DefaultEncrypter) Encrypt(value string) (string, error) {
	// Create a new AES cipher block
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}

	// Create a new GCM cipher
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Create a random nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	// Encrypt the value
	ciphertext := gcm.Seal(nonce, nonce, []byte(value), nil)

	// Encode the encrypted value as base64
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts a value using AES-256-GCM
func (e *DefaultEncrypter) Decrypt(encrypted string) (string, error) {
	// Decode the base64 encoded value
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	// Create a new AES cipher block
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}

	// Create a new GCM cipher
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Check if the ciphertext is valid
	if len(ciphertext) < gcm.NonceSize() {
		return "", fmt.Errorf("ciphertext too short")
	}

	// Extract the nonce
	nonce, ciphertext := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]

	// Decrypt the value
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// DefaultHasher is the default hasher implementation
type DefaultHasher struct {
	cost int
}

// NewDefaultHasher creates a new default hasher
func NewDefaultHasher(cost int) *DefaultHasher {
	// Use default cost if not specified
	if cost == 0 {
		cost = bcrypt.DefaultCost
	}

	return &DefaultHasher{
		cost: cost,
	}
}

// Hash hashes a value using bcrypt
func (h *DefaultHasher) Hash(value string) (string, error) {
	// Hash the value
	hashed, err := bcrypt.GenerateFromPassword([]byte(value), h.cost)
	if err != nil {
		return "", err
	}

	return string(hashed), nil
}

// Check checks if a value matches a hash
func (h *DefaultHasher) Check(value string, hash string) bool {
	// Compare the value with the hash
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(value))
	return err == nil
}

// AttributeAccessible interface for models that support attribute access
type AttributeAccessible interface {
	GetAttributeManager() *AttributeManager
	GetRawAttribute(key string) interface{}
	SetRawAttribute(key string, value interface{})
}

// WithAttributes trait for models to support mutators and accessors
type WithAttributes struct {
	attributeManager *AttributeManager
	attributes       map[string]interface{}
	original         map[string]interface{}
}

// NewWithAttributes creates a new WithAttributes instance
func NewWithAttributes() *WithAttributes {
	return &WithAttributes{
		attributeManager: NewAttributeManager(),
		attributes:       make(map[string]interface{}),
		original:         make(map[string]interface{}),
	}
}

// GetAttributeManager returns the attribute manager
func (wa *WithAttributes) GetAttributeManager() *AttributeManager {
	return wa.attributeManager
}

// GetAttribute gets an attribute value with accessor applied
func (wa *WithAttributes) GetAttribute(key string) interface{} {
	value := wa.GetRawAttribute(key)
	return wa.attributeManager.AccessAttribute(key, value)
}

// SetAttribute sets an attribute value with mutator applied
func (wa *WithAttributes) SetAttribute(key string, value interface{}) {
	value = wa.attributeManager.MutateAttribute(key, value)
	wa.SetRawAttribute(key, value)
}

// GetRawAttribute gets the raw attribute value without accessor
func (wa *WithAttributes) GetRawAttribute(key string) interface{} {
	return wa.attributes[key]
}

// SetRawAttribute sets the raw attribute value without mutator
func (wa *WithAttributes) SetRawAttribute(key string, value interface{}) {
	wa.attributes[key] = value
}

// GetAttributes gets all attributes with accessors applied
func (wa *WithAttributes) GetAttributes() map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range wa.attributes {
		result[key] = wa.attributeManager.AccessAttribute(key, value)
	}
	return result
}

// SetAttributes sets multiple attributes with mutators applied
func (wa *WithAttributes) SetAttributes(attributes map[string]interface{}) {
	for key, value := range attributes {
		wa.SetAttribute(key, value)
	}
}

// GetRawAttributes gets all raw attributes without accessors
func (wa *WithAttributes) GetRawAttributes() map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range wa.attributes {
		result[key] = value
	}
	return result
}

// GetOriginal gets the original attributes
func (wa *WithAttributes) GetOriginal() map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range wa.original {
		result[key] = value
	}
	return result
}

// GetChanges gets the changed attributes
func (wa *WithAttributes) GetChanges() map[string]interface{} {
	changes := make(map[string]interface{})
	for key, value := range wa.attributes {
		if originalValue, exists := wa.original[key]; !exists || originalValue != value {
			changes[key] = value
		}
	}
	return changes
}

// GetDirty gets the dirty (changed) attribute names
func (wa *WithAttributes) GetDirty() []string {
	var dirty []string
	for key, value := range wa.attributes {
		if originalValue, exists := wa.original[key]; !exists || originalValue != value {
			dirty = append(dirty, key)
		}
	}
	return dirty
}

// IsDirty checks if any attributes are dirty
func (wa *WithAttributes) IsDirty() bool {
	return len(wa.GetDirty()) > 0
}

// IsClean checks if all attributes are clean
func (wa *WithAttributes) IsClean() bool {
	return !wa.IsDirty()
}

// SyncOriginal syncs the original attributes with current attributes
func (wa *WithAttributes) SyncOriginal() {
	wa.original = make(map[string]interface{})
	for key, value := range wa.attributes {
		wa.original[key] = value
	}
}

// Common mutators

// UpperCaseMutator converts string to uppercase
func UpperCaseMutator(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.ToUpper(str)
	}
	return value
}

// LowerCaseMutator converts string to lowercase
func LowerCaseMutator(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.ToLower(str)
	}
	return value
}

// TitleCaseMutator converts string to title case
func TitleCaseMutator(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.Title(str)
	}
	return value
}

// TrimMutator trims whitespace from string
func TrimMutator(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.TrimSpace(str)
	}
	return value
}

// Common accessors

// UpperCaseAccessor converts string to uppercase
func UpperCaseAccessor(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.ToUpper(str)
	}
	return value
}

// LowerCaseAccessor converts string to lowercase
func LowerCaseAccessor(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.ToLower(str)
	}
	return value
}

// TitleCaseAccessor converts string to title case
func TitleCaseAccessor(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.Title(str)
	}
	return value
}

// FormatDateAccessor formats date as string
func FormatDateAccessor(format string) Accessor {
	return func(value interface{}) interface{} {
		if t, ok := value.(time.Time); ok {
			return t.Format(format)
		}
		return value
	}
}

// AppendAccessor appends a suffix to string
func AppendAccessor(suffix string) Accessor {
	return func(value interface{}) interface{} {
		if str, ok := value.(string); ok {
			return str + suffix
		}
		return value
	}
}

// PrependAccessor prepends a prefix to string
func PrependAccessor(prefix string) Accessor {
	return func(value interface{}) interface{} {
		if str, ok := value.(string); ok {
			return prefix + str
		}
		return value
	}
}

// MaskAccessor masks part of a string (e.g., for sensitive data)
func MaskAccessor(start, end int, mask string) Accessor {
	return func(value interface{}) interface{} {
		if str, ok := value.(string); ok {
			if len(str) <= start {
				return str
			}
			if end > len(str) {
				end = len(str)
			}
			return str[:start] + strings.Repeat(mask, end-start) + str[end:]
		}
		return value
	}
}

// Helper functions for common attribute operations

// DefineAccessor defines an accessor using method naming convention
func DefineAccessor(model interface{}, attribute string) Accessor {
	methodName := "Get" + strings.Title(attribute) + "Attribute"
	return defineAttributeMethod(model, methodName)
}

// DefineMutator defines a mutator using method naming convention
func DefineMutator(model interface{}, attribute string) Mutator {
	methodName := "Set" + strings.Title(attribute) + "Attribute"
	return defineAttributeMethod(model, methodName)
}

// defineAttributeMethod defines an attribute method using reflection
func defineAttributeMethod(model interface{}, methodName string) func(interface{}) interface{} {
	modelValue := reflect.ValueOf(model)
	method := modelValue.MethodByName(methodName)

	if !method.IsValid() {
		return nil
	}

	return func(value interface{}) interface{} {
		args := []reflect.Value{reflect.ValueOf(value)}
		results := method.Call(args)
		if len(results) > 0 {
			return results[0].Interface()
		}
		return value
	}
}

// AutoRegisterAccessors automatically registers accessors for a model
func AutoRegisterAccessors(model interface{}) {
	if accessible, ok := model.(AttributeAccessible); ok {
		manager := accessible.GetAttributeManager()
		modelType := reflect.TypeOf(model)

		for i := 0; i < modelType.NumMethod(); i++ {
			method := modelType.Method(i)
			if strings.HasPrefix(method.Name, "Get") && strings.HasSuffix(method.Name, "Attribute") {
				// Extract attribute name
				name := method.Name[3 : len(method.Name)-9] // Remove "Get" and "Attribute"
				attribute := strings.ToLower(name[:1]) + name[1:]

				// Create accessor
				accessor := defineAttributeMethod(model, method.Name)
				if accessor != nil {
					manager.SetAccessor(attribute, accessor)
				}
			}
		}
	}
}

// AutoRegisterMutators automatically registers mutators for a model
func AutoRegisterMutators(model interface{}) {
	if accessible, ok := model.(AttributeAccessible); ok {
		manager := accessible.GetAttributeManager()
		modelType := reflect.TypeOf(model)

		for i := 0; i < modelType.NumMethod(); i++ {
			method := modelType.Method(i)
			if strings.HasPrefix(method.Name, "Set") && strings.HasSuffix(method.Name, "Attribute") {
				// Extract attribute name
				name := method.Name[3 : len(method.Name)-9] // Remove "Set" and "Attribute"
				attribute := strings.ToLower(name[:1]) + name[1:]

				// Create mutator
				mutator := defineAttributeMethod(model, method.Name)
				if mutator != nil {
					manager.SetMutator(attribute, mutator)
				}
			}
		}
	}
}
