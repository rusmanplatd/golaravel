package cmd

// Common result types used across multiple commands

// GenerateResult represents the result of a generation operation
// This unified type supports all fields used across different files
type GenerateResult struct {
	GeneratedCount    int         `json:"generated_count,omitempty"`
	GeneratedFiles    []string    `json:"generated_files,omitempty"`
	GeneratedBindings interface{} `json:"generated_bindings,omitempty"`
}

// ValidationResult represents package/binding validation results
// This unified type supports all fields used across different files
type ValidationResult struct {
	PackageName string   `json:"package_name,omitempty"`
	Parameter   string   `json:"parameter,omitempty"`
	Valid       bool     `json:"valid"`
	Errors      []string `json:"errors"`
	Warnings    []string `json:"warnings"`
}

// FixResult represents the result of fixing validation issues
// This unified type supports all fields used across different files
type FixResult struct {
	PackageName string   `json:"package_name,omitempty"`
	Parameter   string   `json:"parameter,omitempty"`
	Fixed       bool     `json:"fixed"`
	Issues      []string `json:"issues"`
}

// ModelInfo represents model information
// This unified type supports all fields used across different files
type ModelInfo struct {
	Name           string              `json:"name"`
	Package        string              `json:"package,omitempty"`
	FullName       string              `json:"full_name,omitempty"`
	TableName      string              `json:"table_name,omitempty"`
	PrimaryKey     string              `json:"primary_key,omitempty"`
	Attributes     []ModelAttribute    `json:"attributes,omitempty"`
	Relationships  []ModelRelationship `json:"relationships,omitempty"`
	Methods        []string            `json:"methods,omitempty"`
	IsPrunable     bool                `json:"is_prunable"`
	PruneAfter     string              `json:"prune_after,omitempty"`
	SoftDeletes    bool                `json:"soft_deletes"`
	HasSoftDeletes bool                `json:"has_soft_deletes"`
	Timestamps     bool                `json:"timestamps"`
	DatabaseInfo   *ModelDatabaseInfo  `json:"database_info,omitempty"`
}

// ModelAttribute represents a model attribute/field
type ModelAttribute struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
	Default  string `json:"default,omitempty"`
	Fillable bool   `json:"fillable"`
	Hidden   bool   `json:"hidden"`
	Cast     string `json:"cast,omitempty"`
}

// ModelRelationship represents a model relationship
type ModelRelationship struct {
	Name         string `json:"name"`
	Type         string `json:"type"` // hasOne, hasMany, belongsTo, belongsToMany
	RelatedModel string `json:"related_model"`
	ForeignKey   string `json:"foreign_key,omitempty"`
	LocalKey     string `json:"local_key,omitempty"`
}

// ModelDatabaseInfo represents database information for a model
type ModelDatabaseInfo struct {
	RowCount    int64  `json:"row_count"`
	TableSize   string `json:"table_size"`
	IndexCount  int    `json:"index_count"`
	LastUpdated string `json:"last_updated"`
}
