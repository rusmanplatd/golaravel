package eloquent

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Collection represents a collection of models
type Collection interface {
	// Basic operations
	All() []Model
	Count() int
	IsEmpty() bool
	IsNotEmpty() bool
	First() Model
	Last() Model
	Get(index int) Model
	Push(models ...Model) Collection
	Pop() Model
	Shift() Model
	Unshift(models ...Model) Collection
	Prepend(models ...Model) Collection
	Append(models ...Model) Collection
	Slice(start, length int) Collection
	Take(limit int) Collection
	Skip(offset int) Collection
	Chunk(size int) []Collection
	Split(groups int) []Collection

	// Transformation
	Map(callback func(Model) interface{}) []interface{}
	MapInto(callback func(Model) Model) Collection
	Transform(callback func(Model) Model) Collection
	Filter(callback func(Model) bool) Collection
	Reject(callback func(Model) bool) Collection
	Where(key string, operator string, value interface{}) Collection
	WhereIn(key string, values []interface{}) Collection
	WhereNotIn(key string, values []interface{}) Collection
	WhereNull(key string) Collection
	WhereNotNull(key string) Collection
	WhereBetween(key string, values []interface{}) Collection
	WhereNotBetween(key string, values []interface{}) Collection
	WhereInstanceOf(modelType reflect.Type) Collection

	// Aggregation
	Sum(key string) float64
	Avg(key string) float64
	Median(key string) float64
	Mode(key string) []interface{}
	Min(key string) interface{}
	Max(key string) interface{}

	// Sorting
	Sort(callback func(Model, Model) bool) Collection
	SortBy(key string, descending ...bool) Collection
	SortByDesc(key string) Collection
	Reverse() Collection
	Shuffle() Collection

	// Searching
	Contains(callback func(Model) bool) bool
	ContainsStrict(model Model) bool
	Search(callback func(Model) bool) int
	Find(id interface{}) Model
	FindMany(ids []interface{}) Collection

	// Grouping
	GroupBy(key string) map[interface{}]Collection
	KeyBy(key string) map[interface{}]Model
	Partition(callback func(Model) bool) (Collection, Collection)

	// Set operations
	Unique(key ...string) Collection
	Diff(other Collection) Collection
	DiffUsing(other Collection, callback func(Model, Model) bool) Collection
	DiffKeys(other Collection) Collection
	Intersect(other Collection) Collection
	IntersectByKeys(other Collection) Collection
	Union(other Collection) Collection

	// Utility
	Each(callback func(Model) bool) Collection
	EachSpread(callback func(...interface{}) bool) Collection
	Tap(callback func(Collection)) Collection
	Pipe(callback func(Collection) interface{}) interface{}
	Pluck(key string, keyBy ...string) []interface{}
	Implode(key, glue string) string
	Join(glue string) string

	// Conversion
	ToArray() []map[string]interface{}
	ToJSON() ([]byte, error)
	ToSlice() []Model
	Keys() []interface{}
	Values() Collection

	// Pagination
	ForPage(page, perPage int) Collection

	// Laravel-specific
	Fresh(with ...string) Collection
	Load(relations ...string) Collection
	LoadMissing(relations ...string) Collection
	ModelKeys() []interface{}
	MakeVisible(attributes ...string) Collection
	MakeHidden(attributes ...string) Collection
	Only(keys ...string) Collection
	Except(keys ...string) Collection

	// Lazy operations
	Lazy() *LazyCollection

	// String representation
	String() string
}

// EloquentCollection implements the Collection interface
type EloquentCollection struct {
	items []Model
}

// NewCollection creates a new collection
func NewCollection(items []Model) Collection {
	return &EloquentCollection{items: items}
}

// Basic operations

func (c *EloquentCollection) All() []Model {
	return c.items
}

func (c *EloquentCollection) Count() int {
	return len(c.items)
}

func (c *EloquentCollection) IsEmpty() bool {
	return len(c.items) == 0
}

func (c *EloquentCollection) IsNotEmpty() bool {
	return len(c.items) > 0
}

func (c *EloquentCollection) First() Model {
	if len(c.items) == 0 {
		return nil
	}
	return c.items[0]
}

func (c *EloquentCollection) Last() Model {
	if len(c.items) == 0 {
		return nil
	}
	return c.items[len(c.items)-1]
}

func (c *EloquentCollection) Get(index int) Model {
	if index < 0 || index >= len(c.items) {
		return nil
	}
	return c.items[index]
}

func (c *EloquentCollection) Push(models ...Model) Collection {
	newItems := make([]Model, len(c.items)+len(models))
	copy(newItems, c.items)
	copy(newItems[len(c.items):], models)
	return &EloquentCollection{items: newItems}
}

func (c *EloquentCollection) Pop() Model {
	if len(c.items) == 0 {
		return nil
	}
	last := c.items[len(c.items)-1]
	c.items = c.items[:len(c.items)-1]
	return last
}

func (c *EloquentCollection) Shift() Model {
	if len(c.items) == 0 {
		return nil
	}
	first := c.items[0]
	c.items = c.items[1:]
	return first
}

func (c *EloquentCollection) Unshift(models ...Model) Collection {
	newItems := make([]Model, len(models)+len(c.items))
	copy(newItems, models)
	copy(newItems[len(models):], c.items)
	return &EloquentCollection{items: newItems}
}

func (c *EloquentCollection) Prepend(models ...Model) Collection {
	return c.Unshift(models...)
}

func (c *EloquentCollection) Append(models ...Model) Collection {
	return c.Push(models...)
}

func (c *EloquentCollection) Slice(start, length int) Collection {
	if start < 0 {
		start = 0
	}
	if start >= len(c.items) {
		return &EloquentCollection{items: []Model{}}
	}

	end := start + length
	if end > len(c.items) {
		end = len(c.items)
	}

	return &EloquentCollection{items: c.items[start:end]}
}

func (c *EloquentCollection) Take(limit int) Collection {
	if limit < 0 {
		return c.Slice(len(c.items)+limit, -limit)
	}
	return c.Slice(0, limit)
}

func (c *EloquentCollection) Skip(offset int) Collection {
	if offset >= len(c.items) {
		return &EloquentCollection{items: []Model{}}
	}
	return &EloquentCollection{items: c.items[offset:]}
}

func (c *EloquentCollection) Chunk(size int) []Collection {
	if size <= 0 {
		return []Collection{}
	}

	var chunks []Collection
	for i := 0; i < len(c.items); i += size {
		end := i + size
		if end > len(c.items) {
			end = len(c.items)
		}
		chunks = append(chunks, &EloquentCollection{items: c.items[i:end]})
	}

	return chunks
}

func (c *EloquentCollection) Split(groups int) []Collection {
	if groups <= 0 {
		return []Collection{}
	}

	size := int(math.Ceil(float64(len(c.items)) / float64(groups)))
	return c.Chunk(size)
}

// Transformation

func (c *EloquentCollection) Map(callback func(Model) interface{}) []interface{} {
	result := make([]interface{}, len(c.items))
	for i, item := range c.items {
		result[i] = callback(item)
	}
	return result
}

func (c *EloquentCollection) MapInto(callback func(Model) Model) Collection {
	result := make([]Model, len(c.items))
	for i, item := range c.items {
		result[i] = callback(item)
	}
	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) Transform(callback func(Model) Model) Collection {
	for i, item := range c.items {
		c.items[i] = callback(item)
	}
	return c
}

func (c *EloquentCollection) Filter(callback func(Model) bool) Collection {
	var result []Model
	for _, item := range c.items {
		if callback(item) {
			result = append(result, item)
		}
	}
	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) Reject(callback func(Model) bool) Collection {
	var result []Model
	for _, item := range c.items {
		if !callback(item) {
			result = append(result, item)
		}
	}
	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) Where(key string, operator string, value interface{}) Collection {
	return c.Filter(func(model Model) bool {
		modelValue := c.getModelValue(model, key)
		return c.compareValues(modelValue, operator, value)
	})
}

func (c *EloquentCollection) WhereIn(key string, values []interface{}) Collection {
	return c.Filter(func(model Model) bool {
		modelValue := c.getModelValue(model, key)
		for _, value := range values {
			if reflect.DeepEqual(modelValue, value) {
				return true
			}
		}
		return false
	})
}

func (c *EloquentCollection) WhereNotIn(key string, values []interface{}) Collection {
	return c.Filter(func(model Model) bool {
		modelValue := c.getModelValue(model, key)
		for _, value := range values {
			if reflect.DeepEqual(modelValue, value) {
				return false
			}
		}
		return true
	})
}

func (c *EloquentCollection) WhereNull(key string) Collection {
	return c.Filter(func(model Model) bool {
		modelValue := c.getModelValue(model, key)
		return modelValue == nil
	})
}

func (c *EloquentCollection) WhereNotNull(key string) Collection {
	return c.Filter(func(model Model) bool {
		modelValue := c.getModelValue(model, key)
		return modelValue != nil
	})
}

func (c *EloquentCollection) WhereBetween(key string, values []interface{}) Collection {
	if len(values) < 2 {
		return c
	}

	return c.Filter(func(model Model) bool {
		modelValue := c.getModelValue(model, key)
		return c.compareValues(modelValue, ">=", values[0]) && c.compareValues(modelValue, "<=", values[1])
	})
}

func (c *EloquentCollection) WhereNotBetween(key string, values []interface{}) Collection {
	if len(values) < 2 {
		return c
	}

	return c.Filter(func(model Model) bool {
		modelValue := c.getModelValue(model, key)
		return c.compareValues(modelValue, "<", values[0]) || c.compareValues(modelValue, ">", values[1])
	})
}

func (c *EloquentCollection) WhereInstanceOf(modelType reflect.Type) Collection {
	return c.Filter(func(model Model) bool {
		return reflect.TypeOf(model).Elem() == modelType
	})
}

// Aggregation

func (c *EloquentCollection) Sum(key string) float64 {
	var sum float64
	for _, item := range c.items {
		if value := c.getModelValue(item, key); value != nil {
			if num, ok := c.toFloat64(value); ok {
				sum += num
			}
		}
	}
	return sum
}

func (c *EloquentCollection) Avg(key string) float64 {
	if len(c.items) == 0 {
		return 0
	}
	return c.Sum(key) / float64(len(c.items))
}

func (c *EloquentCollection) Median(key string) float64 {
	values := c.getNumericValues(key)
	if len(values) == 0 {
		return 0
	}

	sort.Float64s(values)
	n := len(values)
	if n%2 == 0 {
		return (values[n/2-1] + values[n/2]) / 2
	}
	return values[n/2]
}

func (c *EloquentCollection) Mode(key string) []interface{} {
	frequency := make(map[interface{}]int)
	for _, item := range c.items {
		if value := c.getModelValue(item, key); value != nil {
			frequency[value]++
		}
	}

	if len(frequency) == 0 {
		return []interface{}{}
	}

	maxFreq := 0
	for _, freq := range frequency {
		if freq > maxFreq {
			maxFreq = freq
		}
	}

	var modes []interface{}
	for value, freq := range frequency {
		if freq == maxFreq {
			modes = append(modes, value)
		}
	}

	return modes
}

func (c *EloquentCollection) Min(key string) interface{} {
	if len(c.items) == 0 {
		return nil
	}

	var min interface{}
	for _, item := range c.items {
		if value := c.getModelValue(item, key); value != nil {
			if min == nil || c.compareValues(value, "<", min) {
				min = value
			}
		}
	}

	return min
}

func (c *EloquentCollection) Max(key string) interface{} {
	if len(c.items) == 0 {
		return nil
	}

	var max interface{}
	for _, item := range c.items {
		if value := c.getModelValue(item, key); value != nil {
			if max == nil || c.compareValues(value, ">", max) {
				max = value
			}
		}
	}

	return max
}

// Sorting

func (c *EloquentCollection) Sort(callback func(Model, Model) bool) Collection {
	items := make([]Model, len(c.items))
	copy(items, c.items)

	sort.Slice(items, func(i, j int) bool {
		return callback(items[i], items[j])
	})

	return &EloquentCollection{items: items}
}

func (c *EloquentCollection) SortBy(key string, descending ...bool) Collection {
	desc := len(descending) > 0 && descending[0]

	return c.Sort(func(a, b Model) bool {
		aValue := c.getModelValue(a, key)
		bValue := c.getModelValue(b, key)

		if desc {
			return c.compareValues(aValue, ">", bValue)
		}
		return c.compareValues(aValue, "<", bValue)
	})
}

func (c *EloquentCollection) SortByDesc(key string) Collection {
	return c.SortBy(key, true)
}

func (c *EloquentCollection) Reverse() Collection {
	items := make([]Model, len(c.items))
	for i, item := range c.items {
		items[len(c.items)-1-i] = item
	}
	return &EloquentCollection{items: items}
}

func (c *EloquentCollection) Shuffle() Collection {
	items := make([]Model, len(c.items))
	copy(items, c.items)

	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})

	return &EloquentCollection{items: items}
}

// Searching

func (c *EloquentCollection) Contains(callback func(Model) bool) bool {
	for _, item := range c.items {
		if callback(item) {
			return true
		}
	}
	return false
}

func (c *EloquentCollection) ContainsStrict(model Model) bool {
	for _, item := range c.items {
		if item == model {
			return true
		}
	}
	return false
}

func (c *EloquentCollection) Search(callback func(Model) bool) int {
	for i, item := range c.items {
		if callback(item) {
			return i
		}
	}
	return -1
}

func (c *EloquentCollection) Find(id interface{}) Model {
	for _, item := range c.items {
		if item.GetID() == fmt.Sprintf("%v", id) {
			return item
		}
	}
	return nil
}

func (c *EloquentCollection) FindMany(ids []interface{}) Collection {
	var result []Model
	for _, id := range ids {
		if model := c.Find(id); model != nil {
			result = append(result, model)
		}
	}
	return &EloquentCollection{items: result}
}

// Grouping

func (c *EloquentCollection) GroupBy(key string) map[interface{}]Collection {
	groups := make(map[interface{}]Collection)

	for _, item := range c.items {
		groupKey := c.getModelValue(item, key)
		if _, exists := groups[groupKey]; !exists {
			groups[groupKey] = &EloquentCollection{items: []Model{}}
		}
		groups[groupKey] = groups[groupKey].Push(item)
	}

	return groups
}

func (c *EloquentCollection) KeyBy(key string) map[interface{}]Model {
	result := make(map[interface{}]Model)

	for _, item := range c.items {
		keyValue := c.getModelValue(item, key)
		result[keyValue] = item
	}

	return result
}

func (c *EloquentCollection) Partition(callback func(Model) bool) (Collection, Collection) {
	var passed, failed []Model

	for _, item := range c.items {
		if callback(item) {
			passed = append(passed, item)
		} else {
			failed = append(failed, item)
		}
	}

	return &EloquentCollection{items: passed}, &EloquentCollection{items: failed}
}

// Set operations

func (c *EloquentCollection) Unique(key ...string) Collection {
	seen := make(map[interface{}]bool)
	var result []Model

	for _, item := range c.items {
		var uniqueKey interface{}
		if len(key) > 0 {
			uniqueKey = c.getModelValue(item, key[0])
		} else {
			uniqueKey = item.GetID()
		}

		if !seen[uniqueKey] {
			seen[uniqueKey] = true
			result = append(result, item)
		}
	}

	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) Diff(other Collection) Collection {
	otherItems := other.All()
	var result []Model

	for _, item := range c.items {
		found := false
		for _, otherItem := range otherItems {
			if item.GetID() == otherItem.GetID() {
				found = true
				break
			}
		}
		if !found {
			result = append(result, item)
		}
	}

	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) DiffUsing(other Collection, callback func(Model, Model) bool) Collection {
	otherItems := other.All()
	var result []Model

	for _, item := range c.items {
		found := false
		for _, otherItem := range otherItems {
			if callback(item, otherItem) {
				found = true
				break
			}
		}
		if !found {
			result = append(result, item)
		}
	}

	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) DiffKeys(other Collection) Collection {
	otherKeys := make(map[string]bool)
	for _, item := range other.All() {
		otherKeys[item.GetID()] = true
	}

	var result []Model
	for _, item := range c.items {
		if !otherKeys[item.GetID()] {
			result = append(result, item)
		}
	}

	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) Intersect(other Collection) Collection {
	otherItems := other.All()
	var result []Model

	for _, item := range c.items {
		for _, otherItem := range otherItems {
			if item.GetID() == otherItem.GetID() {
				result = append(result, item)
				break
			}
		}
	}

	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) IntersectByKeys(other Collection) Collection {
	otherKeys := make(map[string]bool)
	for _, item := range other.All() {
		otherKeys[item.GetID()] = true
	}

	var result []Model
	for _, item := range c.items {
		if otherKeys[item.GetID()] {
			result = append(result, item)
		}
	}

	return &EloquentCollection{items: result}
}

func (c *EloquentCollection) Union(other Collection) Collection {
	existing := make(map[string]bool)
	var result []Model

	// Add items from current collection
	for _, item := range c.items {
		existing[item.GetID()] = true
		result = append(result, item)
	}

	// Add items from other collection if not already present
	for _, item := range other.All() {
		if !existing[item.GetID()] {
			result = append(result, item)
		}
	}

	return &EloquentCollection{items: result}
}

// Utility

func (c *EloquentCollection) Each(callback func(Model) bool) Collection {
	for _, item := range c.items {
		if !callback(item) {
			break
		}
	}
	return c
}

func (c *EloquentCollection) EachSpread(callback func(...interface{}) bool) Collection {
	for _, item := range c.items {
		// Convert model to array of values
		values := c.modelToValues(item)
		if !callback(values...) {
			break
		}
	}
	return c
}

func (c *EloquentCollection) Tap(callback func(Collection)) Collection {
	callback(c)
	return c
}

func (c *EloquentCollection) Pipe(callback func(Collection) interface{}) interface{} {
	return callback(c)
}

func (c *EloquentCollection) Pluck(key string, keyBy ...string) []interface{} {
	var result []interface{}
	for _, item := range c.items {
		result = append(result, c.getModelValue(item, key))
	}
	return result
}

func (c *EloquentCollection) Implode(key, glue string) string {
	var values []string
	for _, item := range c.items {
		if value := c.getModelValue(item, key); value != nil {
			values = append(values, fmt.Sprintf("%v", value))
		}
	}
	return strings.Join(values, glue)
}

func (c *EloquentCollection) Join(glue string) string {
	var values []string
	for _, item := range c.items {
		values = append(values, fmt.Sprintf("%v", item))
	}
	return strings.Join(values, glue)
}

// Conversion

func (c *EloquentCollection) ToArray() []map[string]interface{} {
	result := make([]map[string]interface{}, len(c.items))
	for i, item := range c.items {
		result[i] = item.ToArray()
	}
	return result
}

func (c *EloquentCollection) ToJSON() ([]byte, error) {
	return json.Marshal(c.ToArray())
}

func (c *EloquentCollection) ToSlice() []Model {
	return c.items
}

func (c *EloquentCollection) Keys() []interface{} {
	result := make([]interface{}, len(c.items))
	for i, item := range c.items {
		result[i] = item.GetID()
	}
	return result
}

func (c *EloquentCollection) Values() Collection {
	return c
}

// Pagination

func (c *EloquentCollection) ForPage(page, perPage int) Collection {
	offset := (page - 1) * perPage
	return c.Skip(offset).Take(perPage)
}

// Laravel-specific

func (c *EloquentCollection) Fresh(with ...string) Collection {
	// Implementation would require database access
	// For now, return the current collection
	return c
}

func (c *EloquentCollection) Load(relations ...string) Collection {
	// Implementation would require database access
	// For now, return the current collection
	return c
}

func (c *EloquentCollection) LoadMissing(relations ...string) Collection {
	// Implementation would require database access
	// For now, return the current collection
	return c
}

func (c *EloquentCollection) ModelKeys() []interface{} {
	return c.Keys()
}

func (c *EloquentCollection) MakeVisible(attributes ...string) Collection {
	for _, item := range c.items {
		visible := item.GetVisible()
		visible = append(visible, attributes...)
		item.SetVisible(visible)
	}
	return c
}

func (c *EloquentCollection) MakeHidden(attributes ...string) Collection {
	for _, item := range c.items {
		hidden := item.GetHidden()
		hidden = append(hidden, attributes...)
		item.SetHidden(hidden)
	}
	return c
}

func (c *EloquentCollection) Only(keys ...string) Collection {
	// Implementation would filter model attributes
	// For now, return the current collection
	return c
}

func (c *EloquentCollection) Except(keys ...string) Collection {
	// Implementation would exclude model attributes
	// For now, return the current collection
	return c
}

// Lazy operations

func (c *EloquentCollection) Lazy() *LazyCollection {
	return NewLazyCollectionFromSlice(c.items)
}

// String representation

func (c *EloquentCollection) String() string {
	data, _ := c.ToJSON()
	return string(data)
}

// Helper methods

func (c *EloquentCollection) getModelValue(model Model, key string) interface{} {
	if baseModel, ok := model.(*BaseModel); ok {
		return baseModel.getAttribute(key)
	}

	// Use reflection as fallback
	value := reflect.ValueOf(model).Elem()
	field := value.FieldByName(key)
	if !field.IsValid() {
		return nil
	}
	return field.Interface()
}

func (c *EloquentCollection) compareValues(a interface{}, operator string, b interface{}) bool {
	switch operator {
	case "=", "==":
		return reflect.DeepEqual(a, b)
	case "!=", "<>":
		return !reflect.DeepEqual(a, b)
	case "<":
		return c.compareLess(a, b)
	case "<=":
		return c.compareLess(a, b) || reflect.DeepEqual(a, b)
	case ">":
		return c.compareLess(b, a)
	case ">=":
		return c.compareLess(b, a) || reflect.DeepEqual(a, b)
	case "like":
		return c.compareLike(a, b)
	case "not like":
		return !c.compareLike(a, b)
	default:
		return false
	}
}

func (c *EloquentCollection) compareLess(a, b interface{}) bool {
	aVal := reflect.ValueOf(a)
	bVal := reflect.ValueOf(b)

	if aVal.Type() != bVal.Type() {
		return false
	}

	switch aVal.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return aVal.Int() < bVal.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return aVal.Uint() < bVal.Uint()
	case reflect.Float32, reflect.Float64:
		return aVal.Float() < bVal.Float()
	case reflect.String:
		return aVal.String() < bVal.String()
	default:
		return false
	}
}

func (c *EloquentCollection) compareLike(a, b interface{}) bool {
	aStr := fmt.Sprintf("%v", a)
	bStr := fmt.Sprintf("%v", b)

	// Simple pattern matching (% for wildcard)
	pattern := strings.ReplaceAll(bStr, "%", ".*")
	matched, _ := regexp.MatchString("^"+pattern+"$", aStr)
	return matched
}

func (c *EloquentCollection) toFloat64(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func (c *EloquentCollection) getNumericValues(key string) []float64 {
	var values []float64
	for _, item := range c.items {
		if value := c.getModelValue(item, key); value != nil {
			if num, ok := c.toFloat64(value); ok {
				values = append(values, num)
			}
		}
	}
	return values
}

func (c *EloquentCollection) modelToValues(model Model) []interface{} {
	data := model.ToArray()
	values := make([]interface{}, 0, len(data))
	for _, value := range data {
		values = append(values, value)
	}
	return values
}

// LazyCollection represents a lazy collection for memory-efficient operations
type LazyCollection struct {
	source    []Model
	builder   *Builder
	chunkSize int
	column    string
	current   int
}

// NewLazyCollection creates a new lazy collection from a builder
func NewLazyCollection(builder *Builder, chunkSize int) *LazyCollection {
	return &LazyCollection{
		builder:   builder,
		chunkSize: chunkSize,
		current:   0,
	}
}

// NewLazyCollectionById creates a new lazy collection by ID
func NewLazyCollectionById(builder *Builder, chunkSize int, column string) *LazyCollection {
	return &LazyCollection{
		builder:   builder,
		chunkSize: chunkSize,
		column:    column,
		current:   0,
	}
}

// NewLazyCollectionFromSlice creates a new lazy collection from a slice
func NewLazyCollectionFromSlice(items []Model) *LazyCollection {
	return &LazyCollection{
		source:    items,
		chunkSize: 1000,
		current:   0,
	}
}

// Each processes each item in the lazy collection
func (lc *LazyCollection) Each(callback func(Model) bool) {
	if lc.source != nil {
		for i := lc.current; i < len(lc.source); i++ {
			if !callback(lc.source[i]) {
				break
			}
		}
		return
	}

	if lc.builder != nil {
		lc.builder.Chunk(lc.chunkSize, func(chunk Collection) bool {
			for _, item := range chunk.All() {
				if !callback(item) {
					return false
				}
			}
			return true
		})
	}
}

// Map transforms each item in the lazy collection
func (lc *LazyCollection) Map(callback func(Model) interface{}) *LazyCollection {
	// Implementation would create a new lazy collection with transformation
	return lc
}

// Filter filters items in the lazy collection
func (lc *LazyCollection) Filter(callback func(Model) bool) *LazyCollection {
	// Implementation would create a new lazy collection with filter
	return lc
}

// Take takes a number of items from the lazy collection
func (lc *LazyCollection) Take(limit int) Collection {
	var items []Model
	count := 0

	lc.Each(func(item Model) bool {
		if count >= limit {
			return false
		}
		items = append(items, item)
		count++
		return true
	})

	return NewCollection(items)
}

// Cursor represents a database cursor for iterating through results
type Cursor struct {
	builder *Builder
	current int
	items   []Model
}

// NewCursor creates a new cursor
func NewCursor(builder *Builder) *Cursor {
	return &Cursor{
		builder: builder,
		current: 0,
	}
}

// Next moves to the next item
func (c *Cursor) Next() bool {
	if c.items == nil {
		c.items = c.builder.Get().All()
	}

	if c.current >= len(c.items) {
		return false
	}

	c.current++
	return true
}

// Current returns the current item
func (c *Cursor) Current() Model {
	if c.items == nil || c.current <= 0 || c.current > len(c.items) {
		return nil
	}
	return c.items[c.current-1]
}

// Close closes the cursor
func (c *Cursor) Close() {
	c.items = nil
	c.current = 0
}
