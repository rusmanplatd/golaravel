package resources

import (
	"github.com/gin-gonic/gin"
	
	"github.com/rusman-plat-d/golaravel/app/models"
)

// UserResource transforms model data for API responses
type UserResource struct {
	// Add your resource fields here
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	IsActive    bool   `json:"is_active"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Transform transforms a model into resource format
func (r *UserResource) Transform(model interface{}) map[string]interface{} {
	// Type assertion - replace with your actual model type
	// m := model.(*models.YourModel)
	
	return map[string]interface{}{
		"id":          "example-id",
		"name":        "example-name",
		"description": "example-description",
		"is_active":   true,
		"created_at":  "2023-01-01T00:00:00Z",
		"updated_at":  "2023-01-01T00:00:00Z",
	}
}

// Collection transforms a slice of models
func (r *UserResource) Collection(models []interface{}) []map[string]interface{} {
	var result []map[string]interface{}
	for _, model := range models {
		result = append(result, r.Transform(model))
	}
	return result
}

// With adds additional data to the resource
func (r *UserResource) With(c *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"version": "1.0",
		},
	}
}

// Additional includes additional relationships
func (r *UserResource) Additional() map[string]interface{} {
	return map[string]interface{}{
		"links": map[string]interface{}{
			"self": "/api/resource",
		},
	}
}
