package database

import (
	"fmt"
	"reflect"
	"strings"

	"gorm.io/gorm"
)

// RelationshipBuilder provides a fluent interface for building relationships
type RelationshipBuilder struct {
	relationship *Relationship
	db           *gorm.DB
	parentModel  interface{}
}

// NewRelationshipBuilder creates a new relationship builder
func NewRelationshipBuilder(db *gorm.DB, parentModel interface{}) *RelationshipBuilder {
	return &RelationshipBuilder{
		db:          db,
		parentModel: parentModel,
	}
}

// BelongsTo creates a belongs-to relationship
func (rb *RelationshipBuilder) BelongsTo(relatedModel interface{}, foreignKey ...string) *RelationshipBuilder {
	modelName := getModelName(relatedModel)
	fk := strings.ToLower(modelName) + "_id"
	if len(foreignKey) > 0 {
		fk = foreignKey[0]
	}

	rb.relationship = &Relationship{
		Type:         BelongsTo,
		RelatedModel: relatedModel,
		ForeignKey:   fk,
		LocalKey:     "id",
	}

	return rb
}

// HasOne creates a has-one relationship
func (rb *RelationshipBuilder) HasOne(relatedModel interface{}, foreignKey ...string) *RelationshipBuilder {
	parentModelName := getModelName(rb.parentModel)
	fk := strings.ToLower(parentModelName) + "_id"
	if len(foreignKey) > 0 {
		fk = foreignKey[0]
	}

	rb.relationship = &Relationship{
		Type:         HasOne,
		RelatedModel: relatedModel,
		ForeignKey:   fk,
		LocalKey:     "id",
	}

	return rb
}

// HasMany creates a has-many relationship
func (rb *RelationshipBuilder) HasMany(relatedModel interface{}, foreignKey ...string) *RelationshipBuilder {
	parentModelName := getModelName(rb.parentModel)
	fk := strings.ToLower(parentModelName) + "_id"
	if len(foreignKey) > 0 {
		fk = foreignKey[0]
	}

	rb.relationship = &Relationship{
		Type:         HasMany,
		RelatedModel: relatedModel,
		ForeignKey:   fk,
		LocalKey:     "id",
	}

	return rb
}

// BelongsToMany creates a many-to-many relationship
func (rb *RelationshipBuilder) BelongsToMany(relatedModel interface{}, pivotTable string, foreignKey, relatedKey string) *RelationshipBuilder {
	rb.relationship = &Relationship{
		Type:         ManyToMany,
		RelatedModel: relatedModel,
		ForeignKey:   foreignKey,
		LocalKey:     relatedKey,
		PivotTable:   pivotTable,
	}

	return rb
}

// HasManyThrough creates a has-many-through relationship
func (rb *RelationshipBuilder) HasManyThrough(relatedModel, throughModel interface{}, firstKey, secondKey string) *RelationshipBuilder {
	rb.relationship = &Relationship{
		Type:         HasMany,
		RelatedModel: relatedModel,
		Through:      throughModel,
		ForeignKey:   firstKey,
		LocalKey:     secondKey,
	}

	return rb
}

// MorphTo creates a polymorphic belongs-to relationship
func (rb *RelationshipBuilder) MorphTo(morphType, morphID string) *RelationshipBuilder {
	rb.relationship = &Relationship{
		Type:      MorphTo,
		MorphType: morphType,
		MorphID:   morphID,
	}

	return rb
}

// MorphOne creates a polymorphic has-one relationship
func (rb *RelationshipBuilder) MorphOne(relatedModel interface{}, morphType, morphID string) *RelationshipBuilder {
	rb.relationship = &Relationship{
		Type:         MorphOne,
		RelatedModel: relatedModel,
		MorphType:    morphType,
		MorphID:      morphID,
	}

	return rb
}

// MorphMany creates a polymorphic has-many relationship
func (rb *RelationshipBuilder) MorphMany(relatedModel interface{}, morphType, morphID string) *RelationshipBuilder {
	rb.relationship = &Relationship{
		Type:         MorphMany,
		RelatedModel: relatedModel,
		MorphType:    morphType,
		MorphID:      morphID,
	}

	return rb
}

// MorphToMany creates a polymorphic many-to-many relationship
func (rb *RelationshipBuilder) MorphToMany(relatedModel interface{}, pivotTable, morphType, morphID, relatedKey string) *RelationshipBuilder {
	rb.relationship = &Relationship{
		Type:         MorphToMany,
		RelatedModel: relatedModel,
		PivotTable:   pivotTable,
		MorphType:    morphType,
		MorphID:      morphID,
		LocalKey:     relatedKey,
	}

	return rb
}

// WithPivot adds pivot fields to many-to-many relationships
func (rb *RelationshipBuilder) WithPivot(fields ...string) *RelationshipBuilder {
	if rb.relationship != nil {
		rb.relationship.PivotFields = append(rb.relationship.PivotFields, fields...)
	}
	return rb
}

// WithTimestamps adds timestamps to pivot table
func (rb *RelationshipBuilder) WithTimestamps() *RelationshipBuilder {
	return rb.WithPivot("created_at", "updated_at")
}

// Where adds constraints to the relationship
func (rb *RelationshipBuilder) Where(callback func(*QueryBuilder) *QueryBuilder) *RelationshipBuilder {
	if rb.relationship != nil {
		rb.relationship.Constraints = callback
	}
	return rb
}

// WhereColumn adds a column constraint to the relationship
func (rb *RelationshipBuilder) WhereColumn(column, operator, value string) *RelationshipBuilder {
	return rb.Where(func(qb *QueryBuilder) *QueryBuilder {
		return qb.Where(column, operator, value)
	})
}

// OrderBy adds ordering to the relationship
func (rb *RelationshipBuilder) OrderBy(column, direction string) *RelationshipBuilder {
	return rb.Where(func(qb *QueryBuilder) *QueryBuilder {
		return qb.OrderBy(column, direction)
	})
}

// Build returns the built relationship
func (rb *RelationshipBuilder) Build() *Relationship {
	return rb.relationship
}

// RelationshipLoader provides methods for loading relationships
type RelationshipLoader struct {
	db          *gorm.DB
	parentModel interface{}
}

// NewRelationshipLoader creates a new relationship loader
func NewRelationshipLoader(db *gorm.DB, parentModel interface{}) *RelationshipLoader {
	return &RelationshipLoader{
		db:          db,
		parentModel: parentModel,
	}
}

// Load loads a single relationship
func (rl *RelationshipLoader) Load(relationName string, relationship *Relationship, dest interface{}) error {
	return rl.executeRelationQuery(relationship, dest)
}

// LoadMany loads multiple relationships
func (rl *RelationshipLoader) LoadMany(relationships map[string]*Relationship, results map[string]interface{}) error {
	for name, relationship := range relationships {
		if err := rl.executeRelationQuery(relationship, results[name]); err != nil {
			return fmt.Errorf("failed to load relationship %s: %w", name, err)
		}
	}
	return nil
}

// executeRelationQuery executes the relationship query
func (rl *RelationshipLoader) executeRelationQuery(rel *Relationship, dest interface{}) error {
	query := NewQueryBuilder(rl.db, rel.RelatedModel)

	// Apply relationship constraints
	if rel.Constraints != nil {
		query = rel.Constraints(query)
	}

	switch rel.Type {
	case BelongsTo:
		return rl.loadBelongsTo(rel, query, dest)
	case HasOne:
		return rl.loadHasOne(rel, query, dest)
	case HasMany:
		return rl.loadHasMany(rel, query, dest)
	case ManyToMany:
		return rl.loadManyToMany(rel, query, dest)
	case MorphTo:
		return rl.loadMorphTo(rel, query, dest)
	case MorphOne:
		return rl.loadMorphOne(rel, query, dest)
	case MorphMany:
		return rl.loadMorphMany(rel, query, dest)
	case MorphToMany:
		return rl.loadMorphToMany(rel, query, dest)
	default:
		return fmt.Errorf("unsupported relationship type: %s", rel.Type)
	}
}

// loadBelongsTo loads a belongs-to relationship
func (rl *RelationshipLoader) loadBelongsTo(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	foreignKeyValue := getFieldValue(rl.parentModel, rel.ForeignKey)
	if foreignKeyValue == nil {
		return nil // No foreign key value, return empty result
	}

	return query.Where(rel.LocalKey, "=", foreignKeyValue).First(dest)
}

// loadHasOne loads a has-one relationship
func (rl *RelationshipLoader) loadHasOne(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	localKeyValue := getFieldValue(rl.parentModel, rel.LocalKey)
	if localKeyValue == nil {
		return nil
	}

	return query.Where(rel.ForeignKey, "=", localKeyValue).First(dest)
}

// loadHasMany loads a has-many relationship
func (rl *RelationshipLoader) loadHasMany(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	localKeyValue := getFieldValue(rl.parentModel, rel.LocalKey)
	if localKeyValue == nil {
		return nil
	}

	return query.Where(rel.ForeignKey, "=", localKeyValue).Get(dest)
}

// loadManyToMany loads a many-to-many relationship
func (rl *RelationshipLoader) loadManyToMany(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	localKeyValue := getFieldValue(rl.parentModel, "ID")
	if localKeyValue == nil {
		return nil
	}

	// Get the table name for the related model
	relatedTable := getTableName(rel.RelatedModel)

	// Build the many-to-many query with pivot table
	queryBuilder := query.
		Join(rel.PivotTable, fmt.Sprintf("%s.id", relatedTable), "=", fmt.Sprintf("%s.%s", rel.PivotTable, rel.LocalKey)).
		Where(fmt.Sprintf("%s.%s", rel.PivotTable, rel.ForeignKey), "=", localKeyValue)

	// Add pivot fields to select if specified
	if len(rel.PivotFields) > 0 {
		selectFields := []string{fmt.Sprintf("%s.*", relatedTable)}
		for _, field := range rel.PivotFields {
			selectFields = append(selectFields, fmt.Sprintf("%s.%s as pivot_%s", rel.PivotTable, field, field))
		}
		queryBuilder = queryBuilder.Select(selectFields...)
	}

	return queryBuilder.Get(dest)
}

// loadMorphTo loads a polymorphic belongs-to relationship
func (rl *RelationshipLoader) loadMorphTo(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	morphTypeValue := getFieldValue(rl.parentModel, rel.MorphType)
	morphIDValue := getFieldValue(rl.parentModel, rel.MorphID)

	if morphTypeValue == nil || morphIDValue == nil {
		return nil
	}

	// This would need a registry of morph types to models
	// For now, we'll implement a basic version
	morphType, ok := morphTypeValue.(string)
	if !ok {
		return fmt.Errorf("morph type must be a string")
	}

	// You would need to register morph types with their corresponding models
	// This is a simplified implementation
	relatedModel := getMorphModel(morphType)
	if relatedModel == nil {
		return fmt.Errorf("unknown morph type: %s", morphType)
	}

	return NewQueryBuilder(rl.db, relatedModel).Where("id", "=", morphIDValue).First(dest)
}

// loadMorphOne loads a polymorphic has-one relationship
func (rl *RelationshipLoader) loadMorphOne(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	localKeyValue := getFieldValue(rl.parentModel, "ID")
	if localKeyValue == nil {
		return nil
	}

	modelType := getModelName(rl.parentModel)

	return query.
		Where(rel.MorphType, "=", modelType).
		Where(rel.MorphID, "=", localKeyValue).
		First(dest)
}

// loadMorphMany loads a polymorphic has-many relationship
func (rl *RelationshipLoader) loadMorphMany(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	localKeyValue := getFieldValue(rl.parentModel, "ID")
	if localKeyValue == nil {
		return nil
	}

	modelType := getModelName(rl.parentModel)

	return query.
		Where(rel.MorphType, "=", modelType).
		Where(rel.MorphID, "=", localKeyValue).
		Get(dest)
}

// loadMorphToMany loads a polymorphic many-to-many relationship
func (rl *RelationshipLoader) loadMorphToMany(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	localKeyValue := getFieldValue(rl.parentModel, "ID")
	if localKeyValue == nil {
		return nil
	}

	modelType := getModelName(rl.parentModel)
	relatedTable := getTableName(rel.RelatedModel)

	return query.
		Join(rel.PivotTable, fmt.Sprintf("%s.id", relatedTable), "=", fmt.Sprintf("%s.%s", rel.PivotTable, rel.LocalKey)).
		Where(fmt.Sprintf("%s.%s", rel.PivotTable, rel.MorphType), "=", modelType).
		Where(fmt.Sprintf("%s.%s", rel.PivotTable, rel.MorphID), "=", localKeyValue).
		Get(dest)
}

// RelationshipAttacher provides methods for attaching/detaching relationships
type RelationshipAttacher struct {
	db          *gorm.DB
	parentModel interface{}
}

// NewRelationshipAttacher creates a new relationship attacher
func NewRelationshipAttacher(db *gorm.DB, parentModel interface{}) *RelationshipAttacher {
	return &RelationshipAttacher{
		db:          db,
		parentModel: parentModel,
	}
}

// Attach attaches a model to a many-to-many relationship
func (ra *RelationshipAttacher) Attach(relationship *Relationship, relatedID interface{}, pivotData ...map[string]interface{}) error {
	if relationship.Type != ManyToMany && relationship.Type != MorphToMany {
		return fmt.Errorf("attach can only be used with many-to-many relationships")
	}

	parentID := getFieldValue(ra.parentModel, "ID")
	if parentID == nil {
		return fmt.Errorf("parent model must have an ID")
	}

	// Prepare pivot data
	pivotValues := map[string]interface{}{
		relationship.ForeignKey: parentID,
		relationship.LocalKey:   relatedID,
	}

	// Add custom pivot data
	if len(pivotData) > 0 {
		for key, value := range pivotData[0] {
			pivotValues[key] = value
		}
	}

	// Add timestamps if relationship has them
	if containsString(relationship.PivotFields, "created_at") {
		pivotValues["created_at"] = "NOW()"
	}
	if containsString(relationship.PivotFields, "updated_at") {
		pivotValues["updated_at"] = "NOW()"
	}

	// Handle polymorphic relationships
	if relationship.Type == MorphToMany {
		modelType := getModelName(ra.parentModel)
		pivotValues[relationship.MorphType] = modelType
		pivotValues[relationship.MorphID] = parentID
	}

	// Build insert query
	columns := make([]string, 0, len(pivotValues))
	placeholders := make([]string, 0, len(pivotValues))
	values := make([]interface{}, 0, len(pivotValues))

	for column, value := range pivotValues {
		columns = append(columns, column)
		placeholders = append(placeholders, "?")
		values = append(values, value)
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		relationship.PivotTable,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	return ra.db.Exec(query, values...).Error
}

// Detach detaches a model from a many-to-many relationship
func (ra *RelationshipAttacher) Detach(relationship *Relationship, relatedIDs ...interface{}) error {
	if relationship.Type != ManyToMany && relationship.Type != MorphToMany {
		return fmt.Errorf("detach can only be used with many-to-many relationships")
	}

	parentID := getFieldValue(ra.parentModel, "ID")
	if parentID == nil {
		return fmt.Errorf("parent model must have an ID")
	}

	query := ra.db.Table(relationship.PivotTable).Where(relationship.ForeignKey, parentID)

	// Handle polymorphic relationships
	if relationship.Type == MorphToMany {
		modelType := getModelName(ra.parentModel)
		query = query.Where(relationship.MorphType, modelType)
	}

	// If specific IDs are provided, detach only those
	if len(relatedIDs) > 0 {
		query = query.Where(fmt.Sprintf("%s IN (?)", relationship.LocalKey), relatedIDs)
	}

	return query.Delete(nil).Error
}

// Sync synchronizes a many-to-many relationship
func (ra *RelationshipAttacher) Sync(relationship *Relationship, relatedIDs []interface{}, pivotData ...map[string]interface{}) error {
	if relationship.Type != ManyToMany && relationship.Type != MorphToMany {
		return fmt.Errorf("sync can only be used with many-to-many relationships")
	}

	// Start transaction
	return ra.db.Transaction(func(tx *gorm.DB) error {
		// First, detach all existing relationships
		attacher := &RelationshipAttacher{db: tx, parentModel: ra.parentModel}
		if err := attacher.Detach(relationship); err != nil {
			return err
		}

		// Then, attach the new relationships
		for _, relatedID := range relatedIDs {
			if err := attacher.Attach(relationship, relatedID, pivotData...); err != nil {
				return err
			}
		}

		return nil
	})
}

// Toggle toggles a many-to-many relationship
func (ra *RelationshipAttacher) Toggle(relationship *Relationship, relatedIDs []interface{}) error {
	if relationship.Type != ManyToMany && relationship.Type != MorphToMany {
		return fmt.Errorf("toggle can only be used with many-to-many relationships")
	}

	parentID := getFieldValue(ra.parentModel, "ID")
	if parentID == nil {
		return fmt.Errorf("parent model must have an ID")
	}

	// Find existing relationships
	var existingIDs []interface{}
	query := ra.db.Table(relationship.PivotTable).
		Select(relationship.LocalKey).
		Where(relationship.ForeignKey, parentID)

	// Handle polymorphic relationships
	if relationship.Type == MorphToMany {
		modelType := getModelName(ra.parentModel)
		query = query.Where(relationship.MorphType, modelType)
	}

	if len(relatedIDs) > 0 {
		query = query.Where(fmt.Sprintf("%s IN (?)", relationship.LocalKey), relatedIDs)
	}

	rows, err := query.Rows()
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id interface{}
		if err := rows.Scan(&id); err != nil {
			return err
		}
		existingIDs = append(existingIDs, id)
	}

	// Determine which to attach and which to detach
	var toAttach, toDetach []interface{}
	for _, relatedID := range relatedIDs {
		if containsInterface(existingIDs, relatedID) {
			toDetach = append(toDetach, relatedID)
		} else {
			toAttach = append(toAttach, relatedID)
		}
	}

	// Perform attach and detach operations
	return ra.db.Transaction(func(tx *gorm.DB) error {
		attacher := &RelationshipAttacher{db: tx, parentModel: ra.parentModel}

		// Detach existing
		if len(toDetach) > 0 {
			if err := attacher.Detach(relationship, toDetach...); err != nil {
				return err
			}
		}

		// Attach new
		for _, relatedID := range toAttach {
			if err := attacher.Attach(relationship, relatedID); err != nil {
				return err
			}
		}

		return nil
	})
}

// Helper functions

// getModelName extracts the model name from a model instance or type
func getModelName(model interface{}) string {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	return modelType.Name()
}

// getTableName gets the table name for a model
func getTableName(model interface{}) string {
	// Check if model implements TableName method
	if tabler, ok := model.(interface{ TableName() string }); ok {
		return tabler.TableName()
	}

	// Default to pluralized lowercase model name
	modelName := getModelName(model)
	return strings.ToLower(modelName) + "s"
}

// getFieldValue gets a field value from a model using reflection
func getFieldValue(model interface{}, fieldName string) interface{} {
	modelValue := reflect.ValueOf(model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	// Try direct field access
	field := modelValue.FieldByName(fieldName)
	if field.IsValid() && field.CanInterface() {
		return field.Interface()
	}

	// Try with ID suffix for foreign keys
	if !strings.HasSuffix(fieldName, "ID") {
		field = modelValue.FieldByName(fieldName + "ID")
		if field.IsValid() && field.CanInterface() {
			return field.Interface()
		}
	}

	// Try snake_case to PascalCase conversion
	pascalCase := toPascalCase(fieldName)
	field = modelValue.FieldByName(pascalCase)
	if field.IsValid() && field.CanInterface() {
		return field.Interface()
	}

	return nil
}

// toPascalCase converts snake_case to PascalCase
func toPascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

// containsString checks if a slice contains a string
func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// containsInterface checks if a slice contains an interface{}
func containsInterface(slice []interface{}, item interface{}) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// getMorphModel returns a model instance for a given morph type
// This would typically be implemented using a registry
func getMorphModel(morphType string) interface{} {
	// This is a placeholder - in a real implementation, you would have a registry
	// that maps morph types to model instances
	morphRegistry := map[string]interface{}{
		"User":  &struct{ ID string }{}, // Placeholder
		"Post":  &struct{ ID string }{}, // Placeholder
		"Photo": &struct{ ID string }{}, // Placeholder
	}

	return morphRegistry[morphType]
}
