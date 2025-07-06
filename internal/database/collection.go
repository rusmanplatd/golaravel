package database

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strings"
	"time"
)

// Collection represents a Laravel-like collection of items
type Collection struct {
	items []interface{}
}

// NewCollection creates a new collection
func NewCollection(items ...interface{}) *Collection {
	if len(items) == 1 {
		// Check if the single item is a slice
		rv := reflect.ValueOf(items[0])
		if rv.Kind() == reflect.Slice {
			slice := make([]interface{}, rv.Len())
			for i := 0; i < rv.Len(); i++ {
				slice[i] = rv.Index(i).Interface()
			}
			return &Collection{items: slice}
		}
	}
	return &Collection{items: items}
}

// Collect creates a new collection from a slice
func Collect(items interface{}) *Collection {
	rv := reflect.ValueOf(items)
	if rv.Kind() != reflect.Slice {
		return &Collection{items: []interface{}{items}}
	}

	slice := make([]interface{}, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		slice[i] = rv.Index(i).Interface()
	}
	return &Collection{items: slice}
}

// All returns all items in the collection
func (c *Collection) All() []interface{} {
	return c.items
}

// Count returns the number of items in the collection
func (c *Collection) Count() int {
	return len(c.items)
}

// IsEmpty returns true if the collection is empty
func (c *Collection) IsEmpty() bool {
	return len(c.items) == 0
}

// IsNotEmpty returns true if the collection is not empty
func (c *Collection) IsNotEmpty() bool {
	return len(c.items) > 0
}

// First returns the first item in the collection
func (c *Collection) First() interface{} {
	if len(c.items) == 0 {
		return nil
	}
	return c.items[0]
}

// Last returns the last item in the collection
func (c *Collection) Last() interface{} {
	if len(c.items) == 0 {
		return nil
	}
	return c.items[len(c.items)-1]
}

// Get returns the item at the given index
func (c *Collection) Get(index int) interface{} {
	if index < 0 || index >= len(c.items) {
		return nil
	}
	return c.items[index]
}

// Push adds an item to the end of the collection
func (c *Collection) Push(item interface{}) *Collection {
	c.items = append(c.items, item)
	return c
}

// Pop removes and returns the last item
func (c *Collection) Pop() interface{} {
	if len(c.items) == 0 {
		return nil
	}
	item := c.items[len(c.items)-1]
	c.items = c.items[:len(c.items)-1]
	return item
}

// Shift removes and returns the first item
func (c *Collection) Shift() interface{} {
	if len(c.items) == 0 {
		return nil
	}
	item := c.items[0]
	c.items = c.items[1:]
	return item
}

// Unshift adds an item to the beginning of the collection
func (c *Collection) Unshift(item interface{}) *Collection {
	c.items = append([]interface{}{item}, c.items...)
	return c
}

// Prepend adds an item to the beginning of the collection
func (c *Collection) Prepend(item interface{}) *Collection {
	return c.Unshift(item)
}

// Put adds an item at a specific index
func (c *Collection) Put(index int, item interface{}) *Collection {
	if index < 0 || index > len(c.items) {
		return c
	}
	if index == len(c.items) {
		c.items = append(c.items, item)
	} else {
		c.items = append(c.items[:index+1], c.items[index:]...)
		c.items[index] = item
	}
	return c
}

// Slice returns a slice of the collection
func (c *Collection) Slice(start, length int) *Collection {
	if start < 0 || start >= len(c.items) {
		return NewCollection()
	}
	end := start + length
	if end > len(c.items) {
		end = len(c.items)
	}
	return NewCollection(c.items[start:end]...)
}

// Take returns a new collection with the specified number of items
func (c *Collection) Take(count int) *Collection {
	if count < 0 {
		// Take from the end
		start := len(c.items) + count
		if start < 0 {
			start = 0
		}
		return NewCollection(c.items[start:]...)
	}
	if count > len(c.items) {
		count = len(c.items)
	}
	return NewCollection(c.items[:count]...)
}

// Skip returns a new collection with the specified number of items skipped
func (c *Collection) Skip(count int) *Collection {
	if count >= len(c.items) {
		return NewCollection()
	}
	if count < 0 {
		count = 0
	}
	return NewCollection(c.items[count:]...)
}

// Filter returns a new collection with items that pass the given test
func (c *Collection) Filter(callback func(interface{}, int) bool) *Collection {
	var filtered []interface{}
	for i, item := range c.items {
		if callback(item, i) {
			filtered = append(filtered, item)
		}
	}
	return NewCollection(filtered...)
}

// Reject returns a new collection with items that don't pass the given test
func (c *Collection) Reject(callback func(interface{}, int) bool) *Collection {
	return c.Filter(func(item interface{}, index int) bool {
		return !callback(item, index)
	})
}

// Map returns a new collection with items transformed by the callback
func (c *Collection) Map(callback func(interface{}, int) interface{}) *Collection {
	var mapped []interface{}
	for i, item := range c.items {
		mapped = append(mapped, callback(item, i))
	}
	return NewCollection(mapped...)
}

// Each executes a callback for each item in the collection
func (c *Collection) Each(callback func(interface{}, int) bool) *Collection {
	for i, item := range c.items {
		if !callback(item, i) {
			break
		}
	}
	return c
}

// Reduce reduces the collection to a single value
func (c *Collection) Reduce(callback func(interface{}, interface{}, int) interface{}, initial interface{}) interface{} {
	carry := initial
	for i, item := range c.items {
		carry = callback(carry, item, i)
	}
	return carry
}

// Contains checks if the collection contains a specific item
func (c *Collection) Contains(item interface{}) bool {
	for _, collectionItem := range c.items {
		if reflect.DeepEqual(collectionItem, item) {
			return true
		}
	}
	return false
}

// ContainsStrict checks if the collection contains a specific item (strict comparison)
func (c *Collection) ContainsStrict(item interface{}) bool {
	for _, collectionItem := range c.items {
		if collectionItem == item {
			return true
		}
	}
	return false
}

// Where filters the collection by a field value
func (c *Collection) Where(field string, value interface{}) *Collection {
	return c.Filter(func(item interface{}, index int) bool {
		return getFieldValue(item, field) == value
	})
}

// WhereIn filters the collection by field values in a slice
func (c *Collection) WhereIn(field string, values []interface{}) *Collection {
	valueMap := make(map[interface{}]bool)
	for _, v := range values {
		valueMap[v] = true
	}

	return c.Filter(func(item interface{}, index int) bool {
		return valueMap[getFieldValue(item, field)]
	})
}

// WhereNotIn filters the collection by field values not in a slice
func (c *Collection) WhereNotIn(field string, values []interface{}) *Collection {
	valueMap := make(map[interface{}]bool)
	for _, v := range values {
		valueMap[v] = true
	}

	return c.Filter(func(item interface{}, index int) bool {
		return !valueMap[getFieldValue(item, field)]
	})
}

// WhereNull filters the collection by null field values
func (c *Collection) WhereNull(field string) *Collection {
	return c.Filter(func(item interface{}, index int) bool {
		value := getFieldValue(item, field)
		return value == nil
	})
}

// WhereNotNull filters the collection by non-null field values
func (c *Collection) WhereNotNull(field string) *Collection {
	return c.Filter(func(item interface{}, index int) bool {
		value := getFieldValue(item, field)
		return value != nil
	})
}

// Pluck extracts a list of values from a field
func (c *Collection) Pluck(field string) *Collection {
	return c.Map(func(item interface{}, index int) interface{} {
		return getFieldValue(item, field)
	})
}

// PluckWithKeys extracts values with keys
func (c *Collection) PluckWithKeys(valueField, keyField string) map[interface{}]interface{} {
	result := make(map[interface{}]interface{})
	for _, item := range c.items {
		key := getFieldValue(item, keyField)
		value := getFieldValue(item, valueField)
		result[key] = value
	}
	return result
}

// GroupBy groups the collection by a field value
func (c *Collection) GroupBy(field string) map[interface{}]*Collection {
	groups := make(map[interface{}]*Collection)
	for _, item := range c.items {
		key := getFieldValue(item, field)
		if groups[key] == nil {
			groups[key] = NewCollection()
		}
		groups[key].Push(item)
	}
	return groups
}

// KeyBy keys the collection by a field value
func (c *Collection) KeyBy(field string) map[interface{}]interface{} {
	result := make(map[interface{}]interface{})
	for _, item := range c.items {
		key := getFieldValue(item, field)
		result[key] = item
	}
	return result
}

// Unique returns a collection with unique items
func (c *Collection) Unique() *Collection {
	seen := make(map[interface{}]bool)
	var unique []interface{}
	for _, item := range c.items {
		if !seen[item] {
			seen[item] = true
			unique = append(unique, item)
		}
	}
	return NewCollection(unique...)
}

// UniqueBy returns a collection with unique items by field
func (c *Collection) UniqueBy(field string) *Collection {
	seen := make(map[interface{}]bool)
	var unique []interface{}
	for _, item := range c.items {
		key := getFieldValue(item, field)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, item)
		}
	}
	return NewCollection(unique...)
}

// Sort sorts the collection
func (c *Collection) Sort(callback func(interface{}, interface{}) bool) *Collection {
	items := make([]interface{}, len(c.items))
	copy(items, c.items)

	sort.Slice(items, func(i, j int) bool {
		return callback(items[i], items[j])
	})

	return NewCollection(items...)
}

// SortBy sorts the collection by a field
func (c *Collection) SortBy(field string) *Collection {
	return c.Sort(func(a, b interface{}) bool {
		aVal := getFieldValue(a, field)
		bVal := getFieldValue(b, field)
		return compareValues(aVal, bVal) < 0
	})
}

// SortByDesc sorts the collection by a field in descending order
func (c *Collection) SortByDesc(field string) *Collection {
	return c.Sort(func(a, b interface{}) bool {
		aVal := getFieldValue(a, field)
		bVal := getFieldValue(b, field)
		return compareValues(aVal, bVal) > 0
	})
}

// Reverse reverses the collection
func (c *Collection) Reverse() *Collection {
	items := make([]interface{}, len(c.items))
	for i, item := range c.items {
		items[len(c.items)-1-i] = item
	}
	return NewCollection(items...)
}

// Shuffle shuffles the collection
func (c *Collection) Shuffle() *Collection {
	items := make([]interface{}, len(c.items))
	copy(items, c.items)

	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})

	return NewCollection(items...)
}

// Random returns a random item from the collection
func (c *Collection) Random() interface{} {
	if len(c.items) == 0 {
		return nil
	}
	rand.Seed(time.Now().UnixNano())
	return c.items[rand.Intn(len(c.items))]
}

// Chunk breaks the collection into chunks of the specified size
func (c *Collection) Chunk(size int) []*Collection {
	if size <= 0 {
		return []*Collection{}
	}

	var chunks []*Collection
	for i := 0; i < len(c.items); i += size {
		end := i + size
		if end > len(c.items) {
			end = len(c.items)
		}
		chunks = append(chunks, NewCollection(c.items[i:end]...))
	}
	return chunks
}

// Split splits the collection into the specified number of groups
func (c *Collection) Split(groups int) []*Collection {
	if groups <= 0 {
		return []*Collection{}
	}

	size := len(c.items) / groups
	remainder := len(c.items) % groups

	var chunks []*Collection
	start := 0
	for i := 0; i < groups; i++ {
		chunkSize := size
		if i < remainder {
			chunkSize++
		}
		end := start + chunkSize
		if end > len(c.items) {
			end = len(c.items)
		}
		chunks = append(chunks, NewCollection(c.items[start:end]...))
		start = end
	}
	return chunks
}

// Partition splits the collection into two collections based on a callback
func (c *Collection) Partition(callback func(interface{}, int) bool) (*Collection, *Collection) {
	var truthy, falsy []interface{}
	for i, item := range c.items {
		if callback(item, i) {
			truthy = append(truthy, item)
		} else {
			falsy = append(falsy, item)
		}
	}
	return NewCollection(truthy...), NewCollection(falsy...)
}

// Flatten flattens a multi-dimensional collection
func (c *Collection) Flatten() *Collection {
	var flattened []interface{}
	for _, item := range c.items {
		if collection, ok := item.(*Collection); ok {
			flattened = append(flattened, collection.Flatten().All()...)
		} else if slice, ok := item.([]interface{}); ok {
			flattened = append(flattened, NewCollection(slice...).Flatten().All()...)
		} else {
			flattened = append(flattened, item)
		}
	}
	return NewCollection(flattened...)
}

// FlatMap maps and flattens the collection
func (c *Collection) FlatMap(callback func(interface{}, int) interface{}) *Collection {
	return c.Map(callback).Flatten()
}

// Merge merges the collection with another collection
func (c *Collection) Merge(other *Collection) *Collection {
	items := make([]interface{}, len(c.items)+len(other.items))
	copy(items, c.items)
	copy(items[len(c.items):], other.items)
	return NewCollection(items...)
}

// Concat concatenates the collection with another collection
func (c *Collection) Concat(other *Collection) *Collection {
	return c.Merge(other)
}

// Union returns the union of two collections
func (c *Collection) Union(other *Collection) *Collection {
	return c.Merge(other).Unique()
}

// Intersect returns the intersection of two collections
func (c *Collection) Intersect(other *Collection) *Collection {
	otherMap := make(map[interface{}]bool)
	for _, item := range other.items {
		otherMap[item] = true
	}

	return c.Filter(func(item interface{}, index int) bool {
		return otherMap[item]
	})
}

// Diff returns the difference between two collections
func (c *Collection) Diff(other *Collection) *Collection {
	otherMap := make(map[interface{}]bool)
	for _, item := range other.items {
		otherMap[item] = true
	}

	return c.Filter(func(item interface{}, index int) bool {
		return !otherMap[item]
	})
}

// Zip zips the collection with another collection
func (c *Collection) Zip(other *Collection) *Collection {
	var zipped []interface{}
	minLen := len(c.items)
	if len(other.items) < minLen {
		minLen = len(other.items)
	}

	for i := 0; i < minLen; i++ {
		zipped = append(zipped, []interface{}{c.items[i], other.items[i]})
	}

	return NewCollection(zipped...)
}

// ToJSON converts the collection to JSON
func (c *Collection) ToJSON() ([]byte, error) {
	return json.Marshal(c.items)
}

// ToSlice converts the collection to a slice
func (c *Collection) ToSlice() []interface{} {
	return c.items
}

// ToMap converts the collection to a map using a callback
func (c *Collection) ToMap(callback func(interface{}, int) (interface{}, interface{})) map[interface{}]interface{} {
	result := make(map[interface{}]interface{})
	for i, item := range c.items {
		key, value := callback(item, i)
		result[key] = value
	}
	return result
}

// Min returns the minimum value in the collection
func (c *Collection) Min() interface{} {
	if len(c.items) == 0 {
		return nil
	}

	min := c.items[0]
	for _, item := range c.items[1:] {
		if compareValues(item, min) < 0 {
			min = item
		}
	}
	return min
}

// Max returns the maximum value in the collection
func (c *Collection) Max() interface{} {
	if len(c.items) == 0 {
		return nil
	}

	max := c.items[0]
	for _, item := range c.items[1:] {
		if compareValues(item, max) > 0 {
			max = item
		}
	}
	return max
}

// Sum returns the sum of all values in the collection
func (c *Collection) Sum() interface{} {
	var sum float64
	for _, item := range c.items {
		if val, ok := toFloat64(item); ok {
			sum += val
		}
	}
	return sum
}

// Avg returns the average of all values in the collection
func (c *Collection) Avg() interface{} {
	if len(c.items) == 0 {
		return 0
	}

	sum := c.Sum().(float64)
	return sum / float64(len(c.items))
}

// Median returns the median value in the collection
func (c *Collection) Median() interface{} {
	if len(c.items) == 0 {
		return nil
	}

	sorted := c.Sort(func(a, b interface{}) bool {
		return compareValues(a, b) < 0
	})

	mid := len(sorted.items) / 2
	if len(sorted.items)%2 == 0 {
		// Even number of items, return average of middle two
		val1, ok1 := toFloat64(sorted.items[mid-1])
		val2, ok2 := toFloat64(sorted.items[mid])
		if ok1 && ok2 {
			return (val1 + val2) / 2
		}
	}

	return sorted.items[mid]
}

// Mode returns the most frequently occurring value
func (c *Collection) Mode() interface{} {
	if len(c.items) == 0 {
		return nil
	}

	counts := make(map[interface{}]int)
	for _, item := range c.items {
		counts[item]++
	}

	var mode interface{}
	maxCount := 0
	for item, count := range counts {
		if count > maxCount {
			maxCount = count
			mode = item
		}
	}

	return mode
}

// Helper functions

// getFieldValue extracts a field value from an item using reflection
func getFieldValue(item interface{}, field string) interface{} {
	if item == nil {
		return nil
	}

	rv := reflect.ValueOf(item)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}

	if rv.Kind() == reflect.Map {
		return rv.MapIndex(reflect.ValueOf(field)).Interface()
	}

	if rv.Kind() == reflect.Struct {
		// Try direct field access first
		fieldVal := rv.FieldByName(field)
		if fieldVal.IsValid() {
			return fieldVal.Interface()
		}

		// Try case-insensitive field access
		for i := 0; i < rv.NumField(); i++ {
			fieldType := rv.Type().Field(i)
			if strings.EqualFold(fieldType.Name, field) {
				return rv.Field(i).Interface()
			}
		}
	}

	return nil
}

// compareValues compares two values
func compareValues(a, b interface{}) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}

	// Try numeric comparison first
	aFloat, aOk := toFloat64(a)
	bFloat, bOk := toFloat64(b)
	if aOk && bOk {
		if aFloat < bFloat {
			return -1
		} else if aFloat > bFloat {
			return 1
		}
		return 0
	}

	// Try string comparison
	aStr := fmt.Sprintf("%v", a)
	bStr := fmt.Sprintf("%v", b)
	if aStr < bStr {
		return -1
	} else if aStr > bStr {
		return 1
	}
	return 0
}

// toFloat64 converts a value to float64
func toFloat64(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}
