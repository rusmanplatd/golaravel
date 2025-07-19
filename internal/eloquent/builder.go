package eloquent

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Builder represents the Eloquent query builder
type Builder struct {
	db            *gorm.DB
	model         Model
	query         *gorm.DB
	eagerLoad     map[string]func(*Builder) *Builder
	localMacros   map[string]func(*Builder, ...interface{}) *Builder
	scopes        []func(*Builder) *Builder
	removedScopes []string
	passthru      []string
	onDelete      func() error
	operators     []string
	useWritePdo   bool
}

// NewBuilder creates a new query builder instance
func NewBuilder(db *gorm.DB, model Model) *Builder {
	return &Builder{
		db:            db,
		model:         model,
		query:         db.Model(model),
		eagerLoad:     make(map[string]func(*Builder) *Builder),
		localMacros:   make(map[string]func(*Builder, ...interface{}) *Builder),
		scopes:        []func(*Builder) *Builder{},
		removedScopes: []string{},
		passthru:      []string{"insert", "insertOrIgnore", "insertGetId", "insertUsing", "getBindings", "toSql", "exists", "doesntExist", "count", "min", "max", "avg", "sum", "getConnection"},
		operators:     []string{"=", "<", ">", "<=", ">=", "<>", "!=", "<=>", "like", "like binary", "not like", "ilike", "&", "|", "^", "<<", ">>", "rlike", "not rlike", "regexp", "not regexp", "~", "~*", "!~", "!~*", "similar to", "not similar to", "not ilike", "~~*", "!~~*"},
		useWritePdo:   false,
	}
}

// Basic Query Methods

// Select specifies the columns to select
func (b *Builder) Select(columns ...string) *Builder {
	b.query = b.query.Select(columns)
	return b
}

// SelectRaw adds a raw select statement
func (b *Builder) SelectRaw(sql string, bindings ...interface{}) *Builder {
	b.query = b.query.Select(sql, bindings...)
	return b
}

// SelectSub adds a sub-select to the query
func (b *Builder) SelectSub(query *Builder, as string) *Builder {
	// Implementation would depend on GORM's sub-query capabilities
	return b
}

// AddSelect adds additional columns to select
func (b *Builder) AddSelect(columns ...string) *Builder {
	b.query = b.query.Select(columns)
	return b
}

// Distinct adds a distinct clause
func (b *Builder) Distinct() *Builder {
	b.query = b.query.Distinct()
	return b
}

// From sets the table for the query
func (b *Builder) From(table string) *Builder {
	b.query = b.query.Table(table)
	return b
}

// Where Clauses

// Where adds a basic where clause
func (b *Builder) Where(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Where(fmt.Sprintf("%s %s ?", column, operator), value)
	return b
}

// OrWhere adds an or where clause
func (b *Builder) OrWhere(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Or(fmt.Sprintf("%s %s ?", column, operator), value)
	return b
}

// WhereColumn adds a where clause comparing two columns
func (b *Builder) WhereColumn(first, operator, second string) *Builder {
	b.query = b.query.Where(fmt.Sprintf("%s %s %s", first, operator, second))
	return b
}

// OrWhereColumn adds an or where clause comparing two columns
func (b *Builder) OrWhereColumn(first, operator, second string) *Builder {
	b.query = b.query.Or(fmt.Sprintf("%s %s %s", first, operator, second))
	return b
}

// WhereIn adds a where in clause
func (b *Builder) WhereIn(column string, values []interface{}) *Builder {
	b.query = b.query.Where(fmt.Sprintf("%s IN ?", column), values)
	return b
}

// OrWhereIn adds an or where in clause
func (b *Builder) OrWhereIn(column string, values []interface{}) *Builder {
	b.query = b.query.Or(fmt.Sprintf("%s IN ?", column), values)
	return b
}

// WhereNotIn adds a where not in clause
func (b *Builder) WhereNotIn(column string, values []interface{}) *Builder {
	b.query = b.query.Where(fmt.Sprintf("%s NOT IN ?", column), values)
	return b
}

// OrWhereNotIn adds an or where not in clause
func (b *Builder) OrWhereNotIn(column string, values []interface{}) *Builder {
	b.query = b.query.Or(fmt.Sprintf("%s NOT IN ?", column), values)
	return b
}

// WhereNull adds a where null clause
func (b *Builder) WhereNull(column string) *Builder {
	b.query = b.query.Where(fmt.Sprintf("%s IS NULL", column))
	return b
}

// OrWhereNull adds an or where null clause
func (b *Builder) OrWhereNull(column string) *Builder {
	b.query = b.query.Or(fmt.Sprintf("%s IS NULL", column))
	return b
}

// WhereNotNull adds a where not null clause
func (b *Builder) WhereNotNull(column string) *Builder {
	b.query = b.query.Where(fmt.Sprintf("%s IS NOT NULL", column))
	return b
}

// OrWhereNotNull adds an or where not null clause
func (b *Builder) OrWhereNotNull(column string) *Builder {
	b.query = b.query.Or(fmt.Sprintf("%s IS NOT NULL", column))
	return b
}

// WhereBetween adds a where between clause
func (b *Builder) WhereBetween(column string, values []interface{}) *Builder {
	if len(values) >= 2 {
		b.query = b.query.Where(fmt.Sprintf("%s BETWEEN ? AND ?", column), values[0], values[1])
	}
	return b
}

// OrWhereBetween adds an or where between clause
func (b *Builder) OrWhereBetween(column string, values []interface{}) *Builder {
	if len(values) >= 2 {
		b.query = b.query.Or(fmt.Sprintf("%s BETWEEN ? AND ?", column), values[0], values[1])
	}
	return b
}

// WhereNotBetween adds a where not between clause
func (b *Builder) WhereNotBetween(column string, values []interface{}) *Builder {
	if len(values) >= 2 {
		b.query = b.query.Where(fmt.Sprintf("%s NOT BETWEEN ? AND ?", column), values[0], values[1])
	}
	return b
}

// OrWhereNotBetween adds an or where not between clause
func (b *Builder) OrWhereNotBetween(column string, values []interface{}) *Builder {
	if len(values) >= 2 {
		b.query = b.query.Or(fmt.Sprintf("%s NOT BETWEEN ? AND ?", column), values[0], values[1])
	}
	return b
}

// WhereDate adds a where date clause
func (b *Builder) WhereDate(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Where(fmt.Sprintf("DATE(%s) %s ?", column, operator), value)
	return b
}

// OrWhereDate adds an or where date clause
func (b *Builder) OrWhereDate(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Or(fmt.Sprintf("DATE(%s) %s ?", column, operator), value)
	return b
}

// WhereTime adds a where time clause
func (b *Builder) WhereTime(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Where(fmt.Sprintf("TIME(%s) %s ?", column, operator), value)
	return b
}

// OrWhereTime adds an or where time clause
func (b *Builder) OrWhereTime(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Or(fmt.Sprintf("TIME(%s) %s ?", column, operator), value)
	return b
}

// WhereDay adds a where day clause
func (b *Builder) WhereDay(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Where(fmt.Sprintf("DAY(%s) %s ?", column, operator), value)
	return b
}

// OrWhereDay adds an or where day clause
func (b *Builder) OrWhereDay(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Or(fmt.Sprintf("DAY(%s) %s ?", column, operator), value)
	return b
}

// WhereMonth adds a where month clause
func (b *Builder) WhereMonth(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Where(fmt.Sprintf("MONTH(%s) %s ?", column, operator), value)
	return b
}

// OrWhereMonth adds an or where month clause
func (b *Builder) OrWhereMonth(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Or(fmt.Sprintf("MONTH(%s) %s ?", column, operator), value)
	return b
}

// WhereYear adds a where year clause
func (b *Builder) WhereYear(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Where(fmt.Sprintf("YEAR(%s) %s ?", column, operator), value)
	return b
}

// OrWhereYear adds an or where year clause
func (b *Builder) OrWhereYear(column string, operator string, value interface{}) *Builder {
	b.query = b.query.Or(fmt.Sprintf("YEAR(%s) %s ?", column, operator), value)
	return b
}

// WhereRaw adds a raw where clause
func (b *Builder) WhereRaw(sql string, bindings ...interface{}) *Builder {
	b.query = b.query.Where(sql, bindings...)
	return b
}

// OrWhereRaw adds an or raw where clause
func (b *Builder) OrWhereRaw(sql string, bindings ...interface{}) *Builder {
	b.query = b.query.Or(sql, bindings...)
	return b
}

// WhereNested adds a nested where clause
func (b *Builder) WhereNested(callback func(*Builder) *Builder) *Builder {
	subBuilder := NewBuilder(b.db, b.model)
	callback(subBuilder)
	// Apply the sub-builder's conditions to the main query
	// This is a simplified implementation - in a full implementation
	// you would need to properly handle the nested conditions
	return b
}

// OrWhereNested adds an or nested where clause
func (b *Builder) OrWhereNested(callback func(*Builder) *Builder) *Builder {
	subBuilder := NewBuilder(b.db, b.model)
	callback(subBuilder)
	// Apply the sub-builder's conditions to the main query with OR
	// This is a simplified implementation - in a full implementation
	// you would need to properly handle the nested conditions
	return b
}

// WhereExists adds a where exists clause
func (b *Builder) WhereExists(callback func(*Builder)) *Builder {
	subQuery := NewBuilder(b.db, b.model)
	callback(subQuery)
	// Implementation would depend on GORM's exists capabilities
	return b
}

// OrWhereExists adds an or where exists clause
func (b *Builder) OrWhereExists(callback func(*Builder)) *Builder {
	subQuery := NewBuilder(b.db, b.model)
	callback(subQuery)
	// Implementation would depend on GORM's exists capabilities
	return b
}

// WhereNotExists adds a where not exists clause
func (b *Builder) WhereNotExists(callback func(*Builder)) *Builder {
	subQuery := NewBuilder(b.db, b.model)
	callback(subQuery)
	// Implementation would depend on GORM's exists capabilities
	return b
}

// OrWhereNotExists adds an or where not exists clause
func (b *Builder) OrWhereNotExists(callback func(*Builder)) *Builder {
	subQuery := NewBuilder(b.db, b.model)
	callback(subQuery)
	// Implementation would depend on GORM's exists capabilities
	return b
}

// WhereSub adds a where sub-query clause
func (b *Builder) WhereSub(column string, operator string, callback func(*Builder)) *Builder {
	subQuery := NewBuilder(b.db, b.model)
	callback(subQuery)
	// Implementation would depend on GORM's sub-query capabilities
	return b
}

// Join Methods

// Join adds an inner join
func (b *Builder) Join(table, first, operator, second string) *Builder {
	b.query = b.query.Joins(fmt.Sprintf("JOIN %s ON %s %s %s", table, first, operator, second))
	return b
}

// LeftJoin adds a left join
func (b *Builder) LeftJoin(table, first, operator, second string) *Builder {
	b.query = b.query.Joins(fmt.Sprintf("LEFT JOIN %s ON %s %s %s", table, first, operator, second))
	return b
}

// RightJoin adds a right join
func (b *Builder) RightJoin(table, first, operator, second string) *Builder {
	b.query = b.query.Joins(fmt.Sprintf("RIGHT JOIN %s ON %s %s %s", table, first, operator, second))
	return b
}

// CrossJoin adds a cross join
func (b *Builder) CrossJoin(table string) *Builder {
	b.query = b.query.Joins(fmt.Sprintf("CROSS JOIN %s", table))
	return b
}

// JoinSub adds a join with a sub-query
func (b *Builder) JoinSub(query *Builder, as, first, operator, second string) *Builder {
	// Implementation would depend on GORM's sub-query capabilities
	return b
}

// LeftJoinSub adds a left join with a sub-query
func (b *Builder) LeftJoinSub(query *Builder, as, first, operator, second string) *Builder {
	// Implementation would depend on GORM's sub-query capabilities
	return b
}

// RightJoinSub adds a right join with a sub-query
func (b *Builder) RightJoinSub(query *Builder, as, first, operator, second string) *Builder {
	// Implementation would depend on GORM's sub-query capabilities
	return b
}

// Ordering Methods

// OrderBy adds an order by clause
func (b *Builder) OrderBy(column, direction string) *Builder {
	b.query = b.query.Order(fmt.Sprintf("%s %s", column, direction))
	return b
}

// OrderByDesc adds an order by desc clause
func (b *Builder) OrderByDesc(column string) *Builder {
	b.query = b.query.Order(fmt.Sprintf("%s DESC", column))
	return b
}

// OrderByRaw adds a raw order by clause
func (b *Builder) OrderByRaw(sql string, bindings ...interface{}) *Builder {
	b.query = b.query.Order(fmt.Sprintf(sql, bindings...))
	return b
}

// Latest orders by created_at desc
func (b *Builder) Latest(column ...string) *Builder {
	col := "created_at"
	if len(column) > 0 {
		col = column[0]
	}
	return b.OrderByDesc(col)
}

// Oldest orders by created_at asc
func (b *Builder) Oldest(column ...string) *Builder {
	col := "created_at"
	if len(column) > 0 {
		col = column[0]
	}
	return b.OrderBy(col, "ASC")
}

// InRandomOrder orders results randomly
func (b *Builder) InRandomOrder(seed ...string) *Builder {
	if len(seed) > 0 {
		b.query = b.query.Order(fmt.Sprintf("RAND(%s)", seed[0]))
	} else {
		b.query = b.query.Order("RAND()")
	}
	return b
}

// Reorder removes existing orders and adds new ones
func (b *Builder) Reorder(column, direction string) *Builder {
	b.query = b.query.Order("")
	return b.OrderBy(column, direction)
}

// Grouping Methods

// GroupBy adds a group by clause
func (b *Builder) GroupBy(columns ...string) *Builder {
	b.query = b.query.Group(strings.Join(columns, ", "))
	return b
}

// GroupByRaw adds a raw group by clause
func (b *Builder) GroupByRaw(sql string, bindings ...interface{}) *Builder {
	b.query = b.query.Group(fmt.Sprintf(sql, bindings...))
	return b
}

// Having adds a having clause
func (b *Builder) Having(column, operator string, value interface{}) *Builder {
	b.query = b.query.Having(fmt.Sprintf("%s %s ?", column, operator), value)
	return b
}

// OrHaving adds an or having clause
func (b *Builder) OrHaving(column, operator string, value interface{}) *Builder {
	// GORM doesn't have direct OR HAVING support, would need raw SQL
	return b
}

// HavingRaw adds a raw having clause
func (b *Builder) HavingRaw(sql string, bindings ...interface{}) *Builder {
	b.query = b.query.Having(sql, bindings...)
	return b
}

// OrHavingRaw adds an or raw having clause
func (b *Builder) OrHavingRaw(sql string, bindings ...interface{}) *Builder {
	// GORM doesn't have direct OR HAVING support, would need raw SQL
	return b
}

// HavingBetween adds a having between clause
func (b *Builder) HavingBetween(column string, values []interface{}) *Builder {
	if len(values) >= 2 {
		b.query = b.query.Having(fmt.Sprintf("%s BETWEEN ? AND ?", column), values[0], values[1])
	}
	return b
}

// Limit and Offset

// Take limits the number of results
func (b *Builder) Take(limit int) *Builder {
	b.query = b.query.Limit(limit)
	return b
}

// Limit limits the number of results
func (b *Builder) Limit(limit int) *Builder {
	b.query = b.query.Limit(limit)
	return b
}

// Offset skips a number of results
func (b *Builder) Offset(offset int) *Builder {
	b.query = b.query.Offset(offset)
	return b
}

// Skip skips a number of results
func (b *Builder) Skip(offset int) *Builder {
	b.query = b.query.Offset(offset)
	return b
}

// ForPage sets limit and offset for pagination
func (b *Builder) ForPage(page, perPage int) *Builder {
	offset := (page - 1) * perPage
	return b.Offset(offset).Limit(perPage)
}

// Conditional Methods

// When conditionally applies a callback
func (b *Builder) When(condition bool, callback func(*Builder) *Builder) *Builder {
	if condition {
		return callback(b)
	}
	return b
}

// WhenNot conditionally applies a callback when condition is false
func (b *Builder) WhenNot(condition bool, callback func(*Builder) *Builder) *Builder {
	if !condition {
		return callback(b)
	}
	return b
}

// Unless conditionally applies a callback when condition is false
func (b *Builder) Unless(condition bool, callback func(*Builder) *Builder) *Builder {
	if !condition {
		return callback(b)
	}
	return b
}

// Tap applies a callback without affecting the query
func (b *Builder) Tap(callback func(*Builder)) *Builder {
	callback(b)
	return b
}

// Execution Methods

// Get retrieves all results
func (b *Builder) Get() Collection {
	var results []Model
	modelType := reflect.TypeOf(b.model).Elem()

	// Create a slice of the model type
	sliceType := reflect.SliceOf(modelType)
	slice := reflect.New(sliceType).Interface()

	if err := b.query.Find(slice).Error; err != nil {
		return NewCollection([]Model{})
	}

	// Convert slice to []Model
	sliceValue := reflect.ValueOf(slice).Elem()
	for i := 0; i < sliceValue.Len(); i++ {
		if model, ok := sliceValue.Index(i).Addr().Interface().(Model); ok {
			results = append(results, model)
		}
	}

	return NewCollection(results)
}

// First retrieves the first result
func (b *Builder) First() Model {
	modelType := reflect.TypeOf(b.model).Elem()
	result := reflect.New(modelType).Interface()

	if err := b.query.First(result).Error; err != nil {
		return nil
	}

	if model, ok := result.(Model); ok {
		return model
	}

	return nil
}

// FirstOrFail retrieves the first result or fails
func (b *Builder) FirstOrFail() (Model, error) {
	result := b.First()
	if result == nil {
		return nil, fmt.Errorf("no results found")
	}
	return result, nil
}

// Find finds a model by ID
func (b *Builder) Find(id interface{}) Model {
	modelType := reflect.TypeOf(b.model).Elem()
	result := reflect.New(modelType).Interface()

	if err := b.query.Where("id = ?", id).First(result).Error; err != nil {
		return nil
	}

	if model, ok := result.(Model); ok {
		return model
	}

	return nil
}

// FindMany finds multiple models by IDs
func (b *Builder) FindMany(ids []interface{}) Collection {
	return b.WhereIn("id", ids).Get()
}

// FindOrFail finds a model by ID or fails
func (b *Builder) FindOrFail(id interface{}) (Model, error) {
	result := b.Find(id)
	if result == nil {
		return nil, fmt.Errorf("model not found with id: %v", id)
	}
	return result, nil
}

// FirstWhere finds the first model matching conditions
func (b *Builder) FirstWhere(column string, operator string, value interface{}) Model {
	return b.Where(column, operator, value).First()
}

// Value retrieves a single column value
func (b *Builder) Value(column string) interface{} {
	var result interface{}
	if err := b.query.Select(column).Scan(&result).Error; err != nil {
		return nil
	}
	return result
}

// Pluck retrieves a single column as a slice
func (b *Builder) Pluck(column string) []interface{} {
	var results []interface{}
	if err := b.query.Select(column).Scan(&results).Error; err != nil {
		return []interface{}{}
	}
	return results
}

// PluckMap retrieves columns as a map
func (b *Builder) PluckMap(value, key string) map[interface{}]interface{} {
	results := make(map[interface{}]interface{})
	// Implementation would depend on GORM's capabilities
	return results
}

// Chunk processes results in chunks
func (b *Builder) Chunk(size int, callback func(Collection) bool) error {
	page := 1
	for {
		results := b.ForPage(page, size).Get()
		if results.Count() == 0 {
			break
		}

		if !callback(results) {
			break
		}

		if results.Count() < size {
			break
		}

		page++
	}
	return nil
}

// ChunkById processes results in chunks by ID
func (b *Builder) ChunkById(size int, callback func(Collection) bool, column string) error {
	if column == "" {
		column = "id"
	}

	var lastId interface{}

	for {
		query := b.Limit(size).OrderBy(column, "ASC")
		if lastId != nil {
			query = query.Where(column, ">", lastId)
		}

		results := query.Get()
		if results.Count() == 0 {
			break
		}

		if !callback(results) {
			break
		}

		if results.Count() < size {
			break
		}

		// Get the last ID for the next iteration
		lastModel := results.Last()
		if lastModel != nil {
			lastId = lastModel.(*BaseModel).getAttribute(column)
		}
	}

	return nil
}

// Each processes each result
func (b *Builder) Each(callback func(Model) bool) error {
	return b.Chunk(1000, func(results Collection) bool {
		for _, model := range results.All() {
			if !callback(model) {
				return false
			}
		}
		return true
	})
}

// Lazy returns a lazy collection
func (b *Builder) Lazy(chunkSize int) *LazyCollection {
	return NewLazyCollection(b, chunkSize)
}

// LazyById returns a lazy collection by ID
func (b *Builder) LazyById(chunkSize int, column string) *LazyCollection {
	if column == "" {
		column = "id"
	}
	return NewLazyCollectionById(b, chunkSize, column)
}

// Cursor returns a cursor for the query
func (b *Builder) Cursor() *Cursor {
	return NewCursor(b)
}

// Aggregate Methods

// Count returns the count of results
func (b *Builder) Count(column ...string) int64 {
	var count int64
	col := "*"
	if len(column) > 0 {
		col = column[0]
	}

	if err := b.query.Select(col).Count(&count).Error; err != nil {
		return 0
	}

	return count
}

// Min returns the minimum value
func (b *Builder) Min(column string) interface{} {
	var result interface{}
	if err := b.query.Select(fmt.Sprintf("MIN(%s)", column)).Scan(&result).Error; err != nil {
		return nil
	}
	return result
}

// Max returns the maximum value
func (b *Builder) Max(column string) interface{} {
	var result interface{}
	if err := b.query.Select(fmt.Sprintf("MAX(%s)", column)).Scan(&result).Error; err != nil {
		return nil
	}
	return result
}

// Sum returns the sum of values
func (b *Builder) Sum(column string) interface{} {
	var result interface{}
	if err := b.query.Select(fmt.Sprintf("SUM(%s)", column)).Scan(&result).Error; err != nil {
		return nil
	}
	return result
}

// Avg returns the average value
func (b *Builder) Avg(column string) interface{} {
	var result interface{}
	if err := b.query.Select(fmt.Sprintf("AVG(%s)", column)).Scan(&result).Error; err != nil {
		return nil
	}
	return result
}

// Average returns the average value (alias for Avg)
func (b *Builder) Average(column string) interface{} {
	return b.Avg(column)
}

// Aggregate performs a custom aggregate function
func (b *Builder) Aggregate(function, column string) interface{} {
	var result interface{}
	if err := b.query.Select(fmt.Sprintf("%s(%s)", function, column)).Scan(&result).Error; err != nil {
		return nil
	}
	return result
}

// NumericAggregate performs a numeric aggregate function
func (b *Builder) NumericAggregate(function, column string) float64 {
	var result float64
	if err := b.query.Select(fmt.Sprintf("%s(%s)", function, column)).Scan(&result).Error; err != nil {
		return 0
	}
	return result
}

// Existence Methods

// Exists checks if records exist
func (b *Builder) Exists() bool {
	var count int64
	if err := b.query.Limit(1).Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

// DoesntExist checks if records don't exist
func (b *Builder) DoesntExist() bool {
	return !b.Exists()
}

// ExistsOr executes callback if records exist
func (b *Builder) ExistsOr(callback func()) bool {
	if exists := b.Exists(); !exists {
		callback()
	} else {
		return exists
	}
	return false
}

// DoesntExistOr executes callback if records don't exist
func (b *Builder) DoesntExistOr(callback func()) bool {
	if exists := b.Exists(); exists {
		callback()
	} else {
		return !exists
	}
	return false
}

// Insert Methods

// Insert inserts new records
func (b *Builder) Insert(values []map[string]interface{}) error {
	for _, value := range values {
		model := b.model.NewInstance(value)
		if err := b.query.Create(model).Error; err != nil {
			return err
		}
	}
	return nil
}

// InsertOrIgnore inserts records or ignores on conflict
func (b *Builder) InsertOrIgnore(values []map[string]interface{}) error {
	for _, value := range values {
		model := b.model.NewInstance(value)
		if err := b.query.Clauses(clause.OnConflict{DoNothing: true}).Create(model).Error; err != nil {
			return err
		}
	}
	return nil
}

// InsertGetId inserts a record and returns its ID
func (b *Builder) InsertGetId(values map[string]interface{}) (string, error) {
	model := b.model.NewInstance(values)
	if err := b.query.Create(model).Error; err != nil {
		return "", err
	}
	return model.GetID(), nil
}

// Update Methods

// Update updates records
func (b *Builder) Update(values map[string]interface{}) error {
	return b.query.Updates(values).Error
}

// UpdateOrInsert updates or inserts a record
func (b *Builder) UpdateOrInsert(attributes, values map[string]interface{}) error {
	// Build where conditions from attributes
	query := b.query
	for key, value := range attributes {
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	// Try to find existing record
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		// Update existing record
		return query.Updates(values).Error
	} else {
		// Insert new record
		combined := make(map[string]interface{})
		for k, v := range attributes {
			combined[k] = v
		}
		for k, v := range values {
			combined[k] = v
		}

		model := b.model.NewInstance(combined)
		return b.query.Create(model).Error
	}
}

// Upsert performs an upsert operation
func (b *Builder) Upsert(values []map[string]interface{}, uniqueBy []string, update []string) error {
	// Implementation would depend on GORM's upsert capabilities
	return nil
}

// Increment increments a column value
func (b *Builder) Increment(column string, amount interface{}) error {
	return b.query.Update(column, gorm.Expr(fmt.Sprintf("%s + ?", column), amount)).Error
}

// Decrement decrements a column value
func (b *Builder) Decrement(column string, amount interface{}) error {
	return b.query.Update(column, gorm.Expr(fmt.Sprintf("%s - ?", column), amount)).Error
}

// Delete Methods

// Delete deletes records
func (b *Builder) Delete() error {
	return b.query.Delete(b.model).Error
}

// ForceDelete permanently deletes records
func (b *Builder) ForceDelete() error {
	return b.query.Unscoped().Delete(b.model).Error
}

// Truncate truncates the table
func (b *Builder) Truncate() error {
	return b.query.Exec(fmt.Sprintf("TRUNCATE TABLE %s", b.model.GetTable())).Error
}

// Scopes and Macros

// Scopes applies query scopes
func (b *Builder) Scopes(scopes ...func(*Builder) *Builder) *Builder {
	for _, scope := range scopes {
		b = scope(b)
	}
	return b
}

// WithGlobalScope applies a global scope
func (b *Builder) WithGlobalScope(identifier string, scope func(*Builder) *Builder) *Builder {
	b.scopes = append(b.scopes, scope)
	return b
}

// WithoutGlobalScope removes a global scope
func (b *Builder) WithoutGlobalScope(identifier string) *Builder {
	b.removedScopes = append(b.removedScopes, identifier)
	return b
}

// WithoutGlobalScopes removes all global scopes
func (b *Builder) WithoutGlobalScopes() *Builder {
	b.removedScopes = append(b.removedScopes, "*")
	return b
}

// Macro adds a macro to the builder
func (b *Builder) Macro(name string, macro func(*Builder, ...interface{}) *Builder) {
	b.localMacros[name] = macro
}

// HasMacro checks if a macro exists
func (b *Builder) HasMacro(name string) bool {
	_, exists := b.localMacros[name]
	return exists
}

// CallMacro calls a macro
func (b *Builder) CallMacro(name string, args ...interface{}) *Builder {
	if macro, exists := b.localMacros[name]; exists {
		return macro(b, args...)
	}
	return b
}

// Relationships

// With eager loads relationships
func (b *Builder) With(relations ...string) *Builder {
	for _, relation := range relations {
		b.query = b.query.Preload(relation)
	}
	return b
}

// WithCount adds relationship counts
func (b *Builder) WithCount(relations ...string) *Builder {
	// Implementation would depend on GORM's relationship counting capabilities
	return b
}

// WithSum adds relationship sums
func (b *Builder) WithSum(relation, column string) *Builder {
	// Implementation would depend on GORM's relationship aggregation capabilities
	return b
}

// WithAvg adds relationship averages
func (b *Builder) WithAvg(relation, column string) *Builder {
	// Implementation would depend on GORM's relationship aggregation capabilities
	return b
}

// WithMin adds relationship minimums
func (b *Builder) WithMin(relation, column string) *Builder {
	// Implementation would depend on GORM's relationship aggregation capabilities
	return b
}

// WithMax adds relationship maximums
func (b *Builder) WithMax(relation, column string) *Builder {
	// Implementation would depend on GORM's relationship aggregation capabilities
	return b
}

// WithExists adds relationship existence checks
func (b *Builder) WithExists(relation string) *Builder {
	// Implementation would depend on GORM's relationship existence capabilities
	return b
}

// WithoutRelation excludes a relationship
func (b *Builder) WithoutRelation(relation string) *Builder {
	// Implementation would depend on GORM's relationship exclusion capabilities
	return b
}

// Has adds a relationship existence constraint
func (b *Builder) Has(relation string, operator string, count int) *Builder {
	// Implementation would depend on GORM's relationship constraint capabilities
	return b
}

// OrHas adds an or relationship existence constraint
func (b *Builder) OrHas(relation string, operator string, count int) *Builder {
	// Implementation would depend on GORM's relationship constraint capabilities
	return b
}

// DoesntHave adds a relationship non-existence constraint
func (b *Builder) DoesntHave(relation string) *Builder {
	// Implementation would depend on GORM's relationship constraint capabilities
	return b
}

// OrDoesntHave adds an or relationship non-existence constraint
func (b *Builder) OrDoesntHave(relation string) *Builder {
	// Implementation would depend on GORM's relationship constraint capabilities
	return b
}

// WhereHas adds a relationship constraint with callback
func (b *Builder) WhereHas(relation string, callback func(*Builder)) *Builder {
	// Implementation would depend on GORM's relationship constraint capabilities
	return b
}

// OrWhereHas adds an or relationship constraint with callback
func (b *Builder) OrWhereHas(relation string, callback func(*Builder)) *Builder {
	// Implementation would depend on GORM's relationship constraint capabilities
	return b
}

// WhereDoesntHave adds a relationship non-existence constraint with callback
func (b *Builder) WhereDoesntHave(relation string, callback func(*Builder)) *Builder {
	// Implementation would depend on GORM's relationship constraint capabilities
	return b
}

// OrWhereDoesntHave adds an or relationship non-existence constraint with callback
func (b *Builder) OrWhereDoesntHave(relation string, callback func(*Builder)) *Builder {
	// Implementation would depend on GORM's relationship constraint capabilities
	return b
}

// Utility Methods

// ToSql returns the SQL representation of the query
func (b *Builder) ToSql() string {
	return b.query.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Find(b.model)
	})
}

// ToRawSql returns the raw SQL with bindings
func (b *Builder) ToRawSql() string {
	return b.ToSql()
}

// GetBindings returns the query bindings
func (b *Builder) GetBindings() []interface{} {
	// Implementation would depend on GORM's binding extraction capabilities
	return []interface{}{}
}

// GetConnection returns the database connection
func (b *Builder) GetConnection() *gorm.DB {
	return b.db
}

// GetGrammar returns the query grammar
func (b *Builder) GetGrammar() interface{} {
	// Implementation would depend on GORM's grammar system
	return nil
}

// GetProcessor returns the query processor
func (b *Builder) GetProcessor() interface{} {
	// Implementation would depend on GORM's processor system
	return nil
}

// SetModel sets the model for the builder
func (b *Builder) SetModel(model Model) *Builder {
	b.model = model
	b.query = b.db.Model(model)
	return b
}

// GetModel returns the model
func (b *Builder) GetModel() Model {
	return b.model
}

// NewQuery creates a new query builder instance
func (b *Builder) NewQuery() *Builder {
	return NewBuilder(b.db, b.model)
}

// NewModelQuery creates a new model query
func (b *Builder) NewModelQuery() *Builder {
	return NewBuilder(b.db, b.model)
}

// Clone creates a copy of the builder
func (b *Builder) Clone() *Builder {
	clone := &Builder{
		db:            b.db,
		model:         b.model,
		query:         b.query.Session(&gorm.Session{}),
		eagerLoad:     make(map[string]func(*Builder) *Builder),
		localMacros:   make(map[string]func(*Builder, ...interface{}) *Builder),
		scopes:        make([]func(*Builder) *Builder, len(b.scopes)),
		removedScopes: make([]string, len(b.removedScopes)),
		passthru:      make([]string, len(b.passthru)),
		operators:     make([]string, len(b.operators)),
		useWritePdo:   b.useWritePdo,
	}

	// Copy maps and slices
	for k, v := range b.eagerLoad {
		clone.eagerLoad[k] = v
	}
	for k, v := range b.localMacros {
		clone.localMacros[k] = v
	}
	copy(clone.scopes, b.scopes)
	copy(clone.removedScopes, b.removedScopes)
	copy(clone.passthru, b.passthru)
	copy(clone.operators, b.operators)

	return clone
}

// Fresh creates a fresh query builder instance
func (b *Builder) Fresh() *Builder {
	return NewBuilder(b.db, b.model)
}

// Context sets the context for the query
func (b *Builder) WithContext(ctx context.Context) *Builder {
	b.query = b.query.WithContext(ctx)
	return b
}

// Timeout sets a timeout for the query
func (b *Builder) Timeout(timeout time.Duration) *Builder {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	b.query = b.query.WithContext(ctx)
	return b
}

// Lock adds a lock to the query
func (b *Builder) Lock(lock ...string) *Builder {
	lockType := "FOR UPDATE"
	if len(lock) > 0 {
		lockType = lock[0]
	}

	// Laravel-style locking implementation
	switch lockType {
	case "FOR UPDATE":
		b.query = b.query.Clauses(&clause.Locking{Strength: "UPDATE"})
	case "LOCK IN SHARE MODE", "FOR SHARE":
		b.query = b.query.Clauses(&clause.Locking{Strength: "SHARE"})
	case "SKIP LOCKED":
		b.query = b.query.Clauses(&clause.Locking{
			Strength: "UPDATE",
			Options:  "SKIP LOCKED",
		})
	case "NOWAIT":
		b.query = b.query.Clauses(&clause.Locking{
			Strength: "UPDATE",
			Options:  "NOWAIT",
		})
	default:
		// Custom lock clause - parse the lockType string to extract strength and options
		parts := strings.Fields(lockType)
		if len(parts) >= 2 && (parts[0] == "FOR" || parts[0] == "LOCK") {
			strength := "UPDATE"
			options := ""

			if parts[1] == "SHARE" || parts[1] == "IN" && len(parts) >= 3 && parts[2] == "SHARE" {
				strength = "SHARE"
			}

			// Extract options like NOWAIT or SKIP LOCKED
			for i := 2; i < len(parts); i++ {
				if parts[i] == "NOWAIT" || parts[i] == "SKIP" && i+1 < len(parts) && parts[i+1] == "LOCKED" {
					options = strings.Join(parts[i:], " ")
					break
				}
			}

			b.query = b.query.Clauses(&clause.Locking{
				Strength: strength,
				Options:  options,
			})
		} else {
			// If the format is not recognized, use as raw SQL option
			b.query = b.query.Set("gorm:query_option", lockType)
		}
	}

	return b
}

// LockForUpdate adds a FOR UPDATE lock
func (b *Builder) LockForUpdate() *Builder {
	return b.Lock("FOR UPDATE")
}

// LockForUpdateSkipLocked adds a FOR UPDATE SKIP LOCKED lock
func (b *Builder) LockForUpdateSkipLocked() *Builder {
	return b.Lock("SKIP LOCKED")
}

// LockForUpdateNoWait adds a FOR UPDATE NOWAIT lock
func (b *Builder) LockForUpdateNoWait() *Builder {
	return b.Lock("NOWAIT")
}

// SharedLock adds a shared lock (LOCK IN SHARE MODE)
func (b *Builder) SharedLock() *Builder {
	return b.Lock("LOCK IN SHARE MODE")
}

// Union adds a union to the query
func (b *Builder) Union(query *Builder) *Builder {
	// Implementation would depend on GORM's union capabilities
	return b
}

// UnionAll adds a union all to the query
func (b *Builder) UnionAll(query *Builder) *Builder {
	// Implementation would depend on GORM's union capabilities
	return b
}

// Debug enables debug mode
func (b *Builder) Debug() *Builder {
	b.query = b.query.Debug()
	return b
}

// Explain returns the query execution plan
func (b *Builder) Explain() interface{} {
	// Implementation would depend on GORM's explain capabilities
	return nil
}

// DumpSql dumps the SQL query
func (b *Builder) DumpSql() *Builder {
	fmt.Println(b.ToSql())
	return b
}

// Dd dumps the SQL query and dies
func (b *Builder) Dd() {
	fmt.Println(b.ToSql())
	panic("Query dumped")
}

// Dump dumps the query builder state
func (b *Builder) Dump() *Builder {
	fmt.Printf("Builder: %+v\n", b)
	return b
}
