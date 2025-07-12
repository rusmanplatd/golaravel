package database

import (
	"fmt"
	"reflect"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// QueryBuilder provides Laravel-like Eloquent query building capabilities
type QueryBuilder struct {
	db            *gorm.DB
	model         interface{}
	modelType     reflect.Type
	relationships []string
	scopes        []func(*gorm.DB) *gorm.DB
	wheres        []whereClause
	orders        []orderClause
	groupBys      []string
	havings       []havingClause
	joins         []joinClause
	selectFields  []string
	distinct      bool
	limit         int
	offset        int
	lockMode      string
}

// whereClause represents a where condition
type whereClause struct {
	column   string
	operator string
	value    interface{}
	boolean  string // AND, OR
	nested   func(*QueryBuilder) *QueryBuilder
}

// orderClause represents an order by condition
type orderClause struct {
	column    string
	direction string
}

// havingClause represents a having condition
type havingClause struct {
	column   string
	operator string
	value    interface{}
	boolean  string
}

// joinClause represents a join condition
type joinClause struct {
	table    string
	first    string
	operator string
	second   string
	joinType string
}

// NewQueryBuilder creates a new query builder instance
func NewQueryBuilder(db *gorm.DB, model interface{}) *QueryBuilder {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	return &QueryBuilder{
		db:        db,
		model:     model,
		modelType: modelType,
		wheres:    []whereClause{},
		orders:    []orderClause{},
		groupBys:  []string{},
		havings:   []havingClause{},
		joins:     []joinClause{},
		scopes:    []func(*gorm.DB) *gorm.DB{},
	}
}

// Select specifies the fields to select
func (qb *QueryBuilder) Select(fields ...string) *QueryBuilder {
	qb.selectFields = fields
	return qb
}

// Distinct adds DISTINCT to the query
func (qb *QueryBuilder) Distinct() *QueryBuilder {
	qb.distinct = true
	return qb
}

// Where adds a basic where clause
func (qb *QueryBuilder) Where(column string, args ...interface{}) *QueryBuilder {
	if len(args) == 1 {
		// Where("column", value) - assumes "=" operator
		qb.wheres = append(qb.wheres, whereClause{
			column:   column,
			operator: "=",
			value:    args[0],
			boolean:  "AND",
		})
	} else if len(args) == 2 {
		// Where("column", "operator", value)
		qb.wheres = append(qb.wheres, whereClause{
			column:   column,
			operator: fmt.Sprintf("%v", args[0]),
			value:    args[1],
			boolean:  "AND",
		})
	}
	return qb
}

// OrWhere adds an OR where clause
func (qb *QueryBuilder) OrWhere(column string, args ...interface{}) *QueryBuilder {
	if len(args) == 1 {
		qb.wheres = append(qb.wheres, whereClause{
			column:   column,
			operator: "=",
			value:    args[0],
			boolean:  "OR",
		})
	} else if len(args) == 2 {
		qb.wheres = append(qb.wheres, whereClause{
			column:   column,
			operator: fmt.Sprintf("%v", args[0]),
			value:    args[1],
			boolean:  "OR",
		})
	}
	return qb
}

// WhereIn adds a WHERE IN clause
func (qb *QueryBuilder) WhereIn(column string, values interface{}) *QueryBuilder {
	qb.wheres = append(qb.wheres, whereClause{
		column:   column,
		operator: "IN",
		value:    values,
		boolean:  "AND",
	})
	return qb
}

// WhereNotIn adds a WHERE NOT IN clause
func (qb *QueryBuilder) WhereNotIn(column string, values interface{}) *QueryBuilder {
	qb.wheres = append(qb.wheres, whereClause{
		column:   column,
		operator: "NOT IN",
		value:    values,
		boolean:  "AND",
	})
	return qb
}

// WhereBetween adds a WHERE BETWEEN clause
func (qb *QueryBuilder) WhereBetween(column string, values []interface{}) *QueryBuilder {
	if len(values) == 2 {
		qb.wheres = append(qb.wheres, whereClause{
			column:   column,
			operator: "BETWEEN",
			value:    values,
			boolean:  "AND",
		})
	}
	return qb
}

// WhereNull adds a WHERE IS NULL clause
func (qb *QueryBuilder) WhereNull(column string) *QueryBuilder {
	qb.wheres = append(qb.wheres, whereClause{
		column:   column,
		operator: "IS NULL",
		value:    nil,
		boolean:  "AND",
	})
	return qb
}

// WhereNotNull adds a WHERE IS NOT NULL clause
func (qb *QueryBuilder) WhereNotNull(column string) *QueryBuilder {
	qb.wheres = append(qb.wheres, whereClause{
		column:   column,
		operator: "IS NOT NULL",
		value:    nil,
		boolean:  "AND",
	})
	return qb
}

// WhereLike adds a WHERE LIKE clause
func (qb *QueryBuilder) WhereLike(column, pattern string) *QueryBuilder {
	qb.wheres = append(qb.wheres, whereClause{
		column:   column,
		operator: "LIKE",
		value:    pattern,
		boolean:  "AND",
	})
	return qb
}

// WhereDate adds a WHERE DATE clause
func (qb *QueryBuilder) WhereDate(column string, operator string, value interface{}) *QueryBuilder {
	qb.wheres = append(qb.wheres, whereClause{
		column:   fmt.Sprintf("DATE(%s)", column),
		operator: operator,
		value:    value,
		boolean:  "AND",
	})
	return qb
}

// WhereNested adds a nested where clause
func (qb *QueryBuilder) WhereNested(callback func(*QueryBuilder) *QueryBuilder) *QueryBuilder {
	qb.wheres = append(qb.wheres, whereClause{
		boolean: "AND",
		nested:  callback,
	})
	return qb
}

// OrWhereNested adds a nested OR where clause
func (qb *QueryBuilder) OrWhereNested(callback func(*QueryBuilder) *QueryBuilder) *QueryBuilder {
	qb.wheres = append(qb.wheres, whereClause{
		boolean: "OR",
		nested:  callback,
	})
	return qb
}

// OrderBy adds an ORDER BY clause
func (qb *QueryBuilder) OrderBy(column string, direction ...string) *QueryBuilder {
	dir := "ASC"
	if len(direction) > 0 {
		dir = strings.ToUpper(direction[0])
	}
	qb.orders = append(qb.orders, orderClause{
		column:    column,
		direction: dir,
	})
	return qb
}

// OrderByDesc adds an ORDER BY DESC clause
func (qb *QueryBuilder) OrderByDesc(column string) *QueryBuilder {
	return qb.OrderBy(column, "DESC")
}

// Latest orders by created_at DESC
func (qb *QueryBuilder) Latest(column ...string) *QueryBuilder {
	col := "created_at"
	if len(column) > 0 {
		col = column[0]
	}
	return qb.OrderByDesc(col)
}

// Oldest orders by created_at ASC
func (qb *QueryBuilder) Oldest(column ...string) *QueryBuilder {
	col := "created_at"
	if len(column) > 0 {
		col = column[0]
	}
	return qb.OrderBy(col, "ASC")
}

// GroupBy adds a GROUP BY clause
func (qb *QueryBuilder) GroupBy(columns ...string) *QueryBuilder {
	qb.groupBys = append(qb.groupBys, columns...)
	return qb
}

// Having adds a HAVING clause
func (qb *QueryBuilder) Having(column string, operator string, value interface{}) *QueryBuilder {
	qb.havings = append(qb.havings, havingClause{
		column:   column,
		operator: operator,
		value:    value,
		boolean:  "AND",
	})
	return qb
}

// OrHaving adds an OR HAVING clause
func (qb *QueryBuilder) OrHaving(column string, operator string, value interface{}) *QueryBuilder {
	qb.havings = append(qb.havings, havingClause{
		column:   column,
		operator: operator,
		value:    value,
		boolean:  "OR",
	})
	return qb
}

// Join adds an INNER JOIN clause
func (qb *QueryBuilder) Join(table, first, operator, second string) *QueryBuilder {
	qb.joins = append(qb.joins, joinClause{
		table:    table,
		first:    first,
		operator: operator,
		second:   second,
		joinType: "INNER",
	})
	return qb
}

// LeftJoin adds a LEFT JOIN clause
func (qb *QueryBuilder) LeftJoin(table, first, operator, second string) *QueryBuilder {
	qb.joins = append(qb.joins, joinClause{
		table:    table,
		first:    first,
		operator: operator,
		second:   second,
		joinType: "LEFT",
	})
	return qb
}

// RightJoin adds a RIGHT JOIN clause
func (qb *QueryBuilder) RightJoin(table, first, operator, second string) *QueryBuilder {
	qb.joins = append(qb.joins, joinClause{
		table:    table,
		first:    first,
		operator: operator,
		second:   second,
		joinType: "RIGHT",
	})
	return qb
}

// With loads relationships (eager loading)
func (qb *QueryBuilder) With(relations ...string) *QueryBuilder {
	qb.relationships = append(qb.relationships, relations...)
	return qb
}

// WithCount loads relationship counts
func (qb *QueryBuilder) WithCount(relations ...string) *QueryBuilder {
	// This would need to be implemented to add COUNT subqueries
	// For now, we'll store them and handle in the build phase
	for _, relation := range relations {
		qb.relationships = append(qb.relationships, relation+"_count")
	}
	return qb
}

// Limit sets the LIMIT clause
func (qb *QueryBuilder) Limit(limit int) *QueryBuilder {
	qb.limit = limit
	return qb
}

// Offset sets the OFFSET clause
func (qb *QueryBuilder) Offset(offset int) *QueryBuilder {
	qb.offset = offset
	return qb
}

// Take is an alias for Limit
func (qb *QueryBuilder) Take(limit int) *QueryBuilder {
	return qb.Limit(limit)
}

// Skip is an alias for Offset
func (qb *QueryBuilder) Skip(offset int) *QueryBuilder {
	return qb.Offset(offset)
}

// LockForUpdate adds FOR UPDATE lock
func (qb *QueryBuilder) LockForUpdate() *QueryBuilder {
	qb.lockMode = "UPDATE"
	return qb
}

// SharedLock adds FOR SHARE lock
func (qb *QueryBuilder) SharedLock() *QueryBuilder {
	qb.lockMode = "SHARE"
	return qb
}

// Scope applies a query scope
func (qb *QueryBuilder) Scope(scopes ...func(*gorm.DB) *gorm.DB) *QueryBuilder {
	qb.scopes = append(qb.scopes, scopes...)
	return qb
}

// Build builds the final GORM query
func (qb *QueryBuilder) Build() *gorm.DB {
	query := qb.db.Model(qb.model)

	// Apply scopes first
	for _, scope := range qb.scopes {
		query = scope(query)
	}

	// Apply select fields
	if len(qb.selectFields) > 0 {
		query = query.Select(qb.selectFields)
	}

	// Apply distinct
	if qb.distinct {
		query = query.Distinct()
	}

	// Apply joins
	for _, join := range qb.joins {
		switch join.joinType {
		case "LEFT":
			query = query.Joins(fmt.Sprintf("LEFT JOIN %s ON %s %s %s", join.table, join.first, join.operator, join.second))
		case "RIGHT":
			query = query.Joins(fmt.Sprintf("RIGHT JOIN %s ON %s %s %s", join.table, join.first, join.operator, join.second))
		default:
			query = query.Joins(fmt.Sprintf("INNER JOIN %s ON %s %s %s", join.table, join.first, join.operator, join.second))
		}
	}

	// Apply where clauses
	query = qb.applyWheres(query, qb.wheres)

	// Apply group by
	if len(qb.groupBys) > 0 {
		query = query.Group(strings.Join(qb.groupBys, ", "))
	}

	// Apply having clauses
	for i, having := range qb.havings {
		if i == 0 || having.boolean == "AND" {
			query = query.Having(fmt.Sprintf("%s %s ?", having.column, having.operator), having.value)
		} else {
			// GORM doesn't have direct OR HAVING support, so we'll use raw SQL
			query = query.Having(fmt.Sprintf("OR %s %s ?", having.column, having.operator), having.value)
		}
	}

	// Apply order by
	for _, order := range qb.orders {
		query = query.Order(fmt.Sprintf("%s %s", order.column, order.direction))
	}

	// Apply limit and offset
	if qb.limit > 0 {
		query = query.Limit(qb.limit)
	}
	if qb.offset > 0 {
		query = query.Offset(qb.offset)
	}

	// Apply relationships (preloading)
	for _, relation := range qb.relationships {
		if strings.HasSuffix(relation, "_count") {
			// Handle count relationships
			relationName := strings.TrimSuffix(relation, "_count")
			query = query.Preload(relationName, func(db *gorm.DB) *gorm.DB {
				return db.Select("COUNT(*)")
			})
		} else {
			query = query.Preload(relation)
		}
	}

	// Apply locking
	switch qb.lockMode {
	case "UPDATE":
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	case "SHARE":
		query = query.Clauses(clause.Locking{Strength: "SHARE"})
	}

	return query
}

// applyWheres applies where clauses to the query
func (qb *QueryBuilder) applyWheres(query *gorm.DB, wheres []whereClause) *gorm.DB {
	for i, where := range wheres {
		if where.nested != nil {
			// Handle nested where clauses
			nestedBuilder := NewQueryBuilder(qb.db, qb.model)
			where.nested(nestedBuilder)

			if i == 0 || where.boolean == "AND" {
				query = query.Where(func(db *gorm.DB) *gorm.DB {
					return qb.applyWheres(db, nestedBuilder.wheres)
				})
			} else {
				query = query.Or(func(db *gorm.DB) *gorm.DB {
					return qb.applyWheres(db, nestedBuilder.wheres)
				})
			}
			continue
		}

		var condition string
		var args []interface{}

		switch where.operator {
		case "IN", "NOT IN":
			condition = fmt.Sprintf("%s %s (?)", where.column, where.operator)
			args = []interface{}{where.value}
		case "BETWEEN":
			condition = fmt.Sprintf("%s BETWEEN ? AND ?", where.column)
			if values, ok := where.value.([]interface{}); ok && len(values) == 2 {
				args = values
			}
		case "IS NULL", "IS NOT NULL":
			condition = fmt.Sprintf("%s %s", where.column, where.operator)
			args = []interface{}{}
		default:
			condition = fmt.Sprintf("%s %s ?", where.column, where.operator)
			args = []interface{}{where.value}
		}

		if i == 0 || where.boolean == "AND" {
			query = query.Where(condition, args...)
		} else {
			query = query.Or(condition, args...)
		}
	}
	return query
}

// Get executes the query and returns results
func (qb *QueryBuilder) Get(dest interface{}) error {
	return qb.Build().Find(dest).Error
}

// First executes the query and returns the first result
func (qb *QueryBuilder) First(dest interface{}) error {
	return qb.Build().First(dest).Error
}

// FirstOrFail executes the query and returns the first result or error if not found
func (qb *QueryBuilder) FirstOrFail(dest interface{}) error {
	err := qb.Build().First(dest).Error
	if err != nil {
		return fmt.Errorf("model not found: %w", err)
	}
	return nil
}

// Find finds a record by ID
func (qb *QueryBuilder) Find(dest interface{}, id interface{}) error {
	return qb.Build().Where("id = ?", id).First(dest).Error
}

// FindOrFail finds a record by ID or returns error if not found
func (qb *QueryBuilder) FindOrFail(dest interface{}, id interface{}) error {
	err := qb.Find(dest, id)
	if err != nil {
		return fmt.Errorf("model not found with ID %v: %w", id, err)
	}
	return nil
}

// Count returns the count of records
func (qb *QueryBuilder) Count() (int64, error) {
	var count int64
	err := qb.Build().Count(&count).Error
	return count, err
}

// Exists checks if any records exist
func (qb *QueryBuilder) Exists() (bool, error) {
	count, err := qb.Count()
	return count > 0, err
}

// Pluck gets a single column's value from the first result
func (qb *QueryBuilder) Pluck(column string, dest interface{}) error {
	return qb.Build().Pluck(column, dest).Error
}

// Update updates records matching the query
func (qb *QueryBuilder) Update(values interface{}) error {
	return qb.Build().Updates(values).Error
}

// Delete deletes records matching the query
func (qb *QueryBuilder) Delete() error {
	return qb.Build().Delete(qb.model).Error
}

// Paginate returns paginated results
func (qb *QueryBuilder) Paginate(page, perPage int) (*PaginationResult, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}

	// Get total count
	total, err := qb.Count()
	if err != nil {
		return nil, err
	}

	// Calculate pagination
	offset := (page - 1) * perPage
	lastPage := int((total + int64(perPage) - 1) / int64(perPage))

	// Get data
	query := qb.Offset(offset).Limit(perPage)

	// Create slice for results
	resultsType := reflect.SliceOf(reflect.PtrTo(qb.modelType))
	results := reflect.New(resultsType).Interface()

	if err := query.Get(results); err != nil {
		return nil, err
	}

	return &PaginationResult{
		Data:        results,
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lastPage,
		From:        offset + 1,
		To:          offset + perPage,
	}, nil
}

// Chunk processes records in chunks
func (qb *QueryBuilder) Chunk(chunkSize int, callback func(interface{}) error) error {
	offset := 0

	for {
		// Create slice for chunk results
		resultsType := reflect.SliceOf(reflect.PtrTo(qb.modelType))
		chunk := reflect.New(resultsType).Interface()

		// Get chunk
		err := qb.Offset(offset).Limit(chunkSize).Get(chunk)
		if err != nil {
			return err
		}

		// Check if chunk is empty
		chunkValue := reflect.ValueOf(chunk).Elem()
		if chunkValue.Len() == 0 {
			break
		}

		// Process chunk
		if err := callback(chunk); err != nil {
			return err
		}

		// Move to next chunk
		offset += chunkSize

		// If chunk size is less than requested, we're done
		if chunkValue.Len() < chunkSize {
			break
		}
	}

	return nil
}

// ToSQL returns the SQL query string (for debugging)
func (qb *QueryBuilder) ToSQL() string {
	return qb.Build().ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Find(qb.model)
	})
}

// WithoutGlobalScopes creates a query without global scopes
func (qb *QueryBuilder) WithoutGlobalScopes() *QueryBuilder {
	newBuilder := &QueryBuilder{
		db:            qb.db,
		model:         qb.model,
		modelType:     qb.modelType,
		wheres:        qb.wheres,
		orders:        qb.orders,
		groupBys:      qb.groupBys,
		havings:       qb.havings,
		joins:         qb.joins,
		selectFields:  qb.selectFields,
		distinct:      qb.distinct,
		limit:         qb.limit,
		offset:        qb.offset,
		lockMode:      qb.lockMode,
		relationships: qb.relationships,
		scopes:        []func(*gorm.DB) *gorm.DB{}, // Empty scopes
	}
	return newBuilder
}

// WithoutGlobalScope creates a query without a specific global scope
func (qb *QueryBuilder) WithoutGlobalScope(scopeName string) *QueryBuilder {
	// This is a simplified implementation
	// TODO: In a real implementation, you'd need to track scope names
	return qb.WithoutGlobalScopes()
}
