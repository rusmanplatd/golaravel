package resources

import (
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// Resource interface defines the contract for resource transformers
type Resource interface {
	Transform() map[string]interface{}
	ToArray() map[string]interface{}
}

// Collection interface defines the contract for resource collections
type Collection interface {
	Transform() []map[string]interface{}
	ToArray() []map[string]interface{}
}

// BaseResource provides common functionality for all resources
type BaseResource struct {
	model interface{}
}

// NewBaseResource creates a new base resource
func NewBaseResource(model interface{}) *BaseResource {
	return &BaseResource{model: model}
}

// TransformTimestamps transforms common timestamp fields
func (r *BaseResource) TransformTimestamps(createdAt, updatedAt time.Time, deletedAt *time.Time) map[string]interface{} {
	timestamps := map[string]interface{}{
		"created_at": createdAt.Format(time.RFC3339),
		"updated_at": updatedAt.Format(time.RFC3339),
	}

	if deletedAt != nil {
		timestamps["deleted_at"] = deletedAt.Format(time.RFC3339)
	}

	return timestamps
}

// TransformAuditFields transforms audit fields
func (r *BaseResource) TransformAuditFields(createdBy, updatedBy string, deletedBy *string) map[string]interface{} {
	audit := map[string]interface{}{
		"created_by": createdBy,
		"updated_by": updatedBy,
	}

	if deletedBy != nil {
		audit["deleted_by"] = *deletedBy
	}

	return audit
}

// TransformBaseModel transforms common BaseModel fields
func (r *BaseResource) TransformBaseModel(model models.BaseModel) map[string]interface{} {
	data := map[string]interface{}{
		"id": model.ID,
	}

	// Add timestamps
	for k, v := range r.TransformTimestamps(model.CreatedAt, model.UpdatedAt, model.DeletedAt) {
		data[k] = v
	}

	// Add audit fields
	for k, v := range r.TransformAuditFields(model.CreatedBy, model.UpdatedBy, model.DeletedBy) {
		data[k] = v
	}

	return data
}

// ResourceCollection represents a collection of resources
type ResourceCollection struct {
	items []Resource
	meta  map[string]interface{}
}

// NewResourceCollection creates a new resource collection
func NewResourceCollection(items []Resource) *ResourceCollection {
	return &ResourceCollection{
		items: items,
		meta:  make(map[string]interface{}),
	}
}

// WithMeta adds metadata to the collection
func (rc *ResourceCollection) WithMeta(meta map[string]interface{}) *ResourceCollection {
	rc.meta = meta
	return rc
}

// Transform transforms the collection to array format
func (rc *ResourceCollection) Transform() []map[string]interface{} {
	result := make([]map[string]interface{}, len(rc.items))
	for i, item := range rc.items {
		result[i] = item.Transform()
	}
	return result
}

// ToArray transforms the collection with metadata
func (rc *ResourceCollection) ToArray() map[string]interface{} {
	return map[string]interface{}{
		"data": rc.Transform(),
		"meta": rc.meta,
	}
}

// PaginatedCollection represents a paginated collection
type PaginatedCollection struct {
	*ResourceCollection
	pagination PaginationMeta
}

// PaginationMeta represents pagination metadata
type PaginationMeta struct {
	CurrentPage int    `json:"current_page"`
	LastPage    int    `json:"last_page"`
	PerPage     int    `json:"per_page"`
	Total       int64  `json:"total"`
	From        int    `json:"from"`
	To          int    `json:"to"`
	HasNext     bool   `json:"has_next"`
	HasPrevious bool   `json:"has_previous"`
	NextCursor  string `json:"next_cursor,omitempty"`
	PrevCursor  string `json:"prev_cursor,omitempty"`
	Path        string `json:"path"`
}

// NewPaginatedCollection creates a new paginated collection
func NewPaginatedCollection(items []Resource, pagination PaginationMeta) *PaginatedCollection {
	return &PaginatedCollection{
		ResourceCollection: NewResourceCollection(items),
		pagination:         pagination,
	}
}

// ToArray transforms the paginated collection with pagination metadata
func (pc *PaginatedCollection) ToArray() map[string]interface{} {
	return map[string]interface{}{
		"data":       pc.Transform(),
		"pagination": pc.pagination,
		"meta":       pc.meta,
	}
}

// ConditionalResource allows conditional inclusion of data
type ConditionalResource struct {
	condition bool
	data      interface{}
}

// NewConditionalResource creates a new conditional resource
func NewConditionalResource(condition bool, data interface{}) *ConditionalResource {
	return &ConditionalResource{
		condition: condition,
		data:      data,
	}
}

// Include returns the data if condition is true, nil otherwise
func (cr *ConditionalResource) Include() interface{} {
	if cr.condition {
		return cr.data
	}
	return nil
}

// WhenLoaded creates a conditional resource for loaded relationships
func WhenLoaded(relationship interface{}) *ConditionalResource {
	return NewConditionalResource(relationship != nil, relationship)
}

// When creates a conditional resource based on a condition
func When(condition bool, data interface{}) *ConditionalResource {
	return NewConditionalResource(condition, data)
}

// MergeWhen conditionally merges data into a map
func MergeWhen(condition bool, data map[string]interface{}) map[string]interface{} {
	if condition {
		return data
	}
	return make(map[string]interface{})
}

// ResourceResponse represents a complete API response
type ResourceResponse struct {
	Data    interface{}            `json:"data"`
	Meta    map[string]interface{} `json:"meta,omitempty"`
	Links   map[string]interface{} `json:"links,omitempty"`
	Message string                 `json:"message,omitempty"`
	Status  string                 `json:"status"`
}

// NewResourceResponse creates a new resource response
func NewResourceResponse(data interface{}) *ResourceResponse {
	return &ResourceResponse{
		Data:   data,
		Status: "success",
		Meta:   make(map[string]interface{}),
		Links:  make(map[string]interface{}),
	}
}

// WithMessage adds a message to the response
func (rr *ResourceResponse) WithMessage(message string) *ResourceResponse {
	rr.Message = message
	return rr
}

// WithMeta adds metadata to the response
func (rr *ResourceResponse) WithMeta(meta map[string]interface{}) *ResourceResponse {
	for k, v := range meta {
		rr.Meta[k] = v
	}
	return rr
}

// WithLinks adds links to the response
func (rr *ResourceResponse) WithLinks(links map[string]interface{}) *ResourceResponse {
	for k, v := range links {
		rr.Links[k] = v
	}
	return rr
}

// WithStatus sets the response status
func (rr *ResourceResponse) WithStatus(status string) *ResourceResponse {
	rr.Status = status
	return rr
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string                 `json:"error"`
	Message string                 `json:"message"`
	Code    int                    `json:"code"`
	Details map[string]interface{} `json:"details,omitempty"`
	Status  string                 `json:"status"`
}

// NewErrorResponse creates a new error response
func NewErrorResponse(error string, message string, code int) *ErrorResponse {
	return &ErrorResponse{
		Error:   error,
		Message: message,
		Code:    code,
		Status:  "error",
		Details: make(map[string]interface{}),
	}
}

// WithDetails adds details to the error response
func (er *ErrorResponse) WithDetails(details map[string]interface{}) *ErrorResponse {
	for k, v := range details {
		er.Details[k] = v
	}
	return er
}

// ValidationErrorResponse represents a validation error response
type ValidationErrorResponse struct {
	*ErrorResponse
	Errors map[string][]string `json:"errors"`
}

// NewValidationErrorResponse creates a new validation error response
func NewValidationErrorResponse(errors map[string][]string) *ValidationErrorResponse {
	return &ValidationErrorResponse{
		ErrorResponse: NewErrorResponse("validation_failed", "The given data was invalid.", 422),
		Errors:        errors,
	}
}
