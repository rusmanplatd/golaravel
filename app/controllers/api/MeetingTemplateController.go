package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// MeetingTemplateController handles meeting template API endpoints
type MeetingTemplateController struct {
	app             *framework.Application
	templateService services.MeetingTemplateServiceInterface
	meetingService  services.MeetingServiceInterface
}

// NewMeetingTemplateController creates a new MeetingTemplateController
func NewMeetingTemplateController(app *framework.Application) *MeetingTemplateController {
	templateService, err := app.Make("meeting_template.service")
	if err != nil {
		app.GetLogger().Error("Failed to get meeting template service: " + err.Error())
		panic(err) // In production, handle this properly
	}

	meetingService, err := app.Make("meeting.service")
	if err != nil {
		app.GetLogger().Error("Failed to get meeting service: " + err.Error())
		panic(err) // In production, handle this properly
	}

	return &MeetingTemplateController{
		app:             app,
		templateService: templateService.(services.MeetingTemplateServiceInterface),
		meetingService:  meetingService.(services.MeetingServiceInterface),
	}
}

// Index lists all meeting templates with pagination
func (c *MeetingTemplateController) Index(ctx *gin.Context) {
	// Get pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(ctx.DefaultQuery("per_page", "10"))

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Get tenant ID from context
	tenantID := ctx.GetString("tenant_id")

	// Build params
	params := map[string]interface{}{
		"owner_id":  userID,
		"tenant_id": tenantID,
	}

	// Add search parameter if provided
	if search := ctx.Query("search"); search != "" {
		params["search"] = search
	}

	// Add category filter if provided
	if category := ctx.Query("category"); category != "" {
		params["category"] = category
	}

	// Add organization-wide filter if provided
	if orgWide := ctx.Query("organization_wide"); orgWide == "true" {
		params["organization_wide"] = true
	}

	// Add default filter if provided
	if isDefault := ctx.Query("is_default"); isDefault == "true" {
		params["is_default"] = true
	}

	// Get templates
	templates, total, err := c.templateService.PaginateTemplates(page, perPage, params)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get templates: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": templates,
		"meta": gin.H{
			"current_page": page,
			"per_page":     perPage,
			"total":        total,
			"last_page":    (total + int64(perPage) - 1) / int64(perPage),
		},
	})
}

// Show gets a meeting template by ID
func (c *MeetingTemplateController) Show(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get template
	template, err := c.templateService.GetTemplateById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Template not found: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": template,
	})
}

// Store creates a new meeting template
func (c *MeetingTemplateController) Store(ctx *gin.Context) {
	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Bind request body
	var template models.MeetingTemplate
	if err := ctx.ShouldBindJSON(&template); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Create template
	err := c.templateService.CreateTemplate(&template, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create template: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"data":    template,
		"message": "Template created successfully",
	})
}

// Update updates a meeting template
func (c *MeetingTemplateController) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Bind request body
	var template models.MeetingTemplate
	if err := ctx.ShouldBindJSON(&template); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Ensure ID is set
	template.ID = id

	// Update template
	err := c.templateService.UpdateTemplate(&template, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update template: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    template,
		"message": "Template updated successfully",
	})
}

// Destroy deletes a meeting template
func (c *MeetingTemplateController) Destroy(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Delete template
	err := c.templateService.DeleteTemplate(id, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete template: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Template deleted successfully",
	})
}

// GetParticipants gets participants for a meeting template
func (c *MeetingTemplateController) GetParticipants(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get participants
	participants, err := c.templateService.GetParticipants(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get participants: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": participants,
	})
}

// AddParticipant adds a participant to a meeting template
func (c *MeetingTemplateController) AddParticipant(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Bind request body
	var req struct {
		UserID   string `json:"user_id"`
		Email    string `json:"email"`
		Role     string `json:"role" binding:"required"`
		Required bool   `json:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Validate that at least one of UserID or Email is provided
	if req.UserID == "" && req.Email == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Either user_id or email must be provided",
		})
		return
	}

	// Add participant
	err := c.templateService.AddParticipant(id, userID, req.UserID, req.Email, req.Role, req.Required)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to add participant: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Participant added successfully",
	})
}

// RemoveParticipant removes a participant from a meeting template
func (c *MeetingTemplateController) RemoveParticipant(ctx *gin.Context) {
	id := ctx.Param("id")
	participantID := ctx.Param("participant_id")
	if id == "" || participantID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID and participant ID are required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Remove participant
	err := c.templateService.RemoveParticipant(id, userID, participantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to remove participant: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Participant removed successfully",
	})
}

// GetResources gets resources for a meeting template
func (c *MeetingTemplateController) GetResources(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get resources
	resources, err := c.templateService.GetResources(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get resources: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": resources,
	})
}

// AddResource adds a resource to a meeting template
func (c *MeetingTemplateController) AddResource(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Bind request body
	var req struct {
		Title     string `json:"title" binding:"required"`
		Type      string `json:"type" binding:"required"`
		URL       string `json:"url"`
		FileID    string `json:"file_id"`
		Required  bool   `json:"required"`
		SortOrder int    `json:"sort_order"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Add resource
	resource, err := c.templateService.AddResource(
		id, userID, req.Title, req.Type, req.URL, req.FileID, req.Required, req.SortOrder,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to add resource: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    resource,
		"message": "Resource added successfully",
	})
}

// UpdateResource updates a resource in a meeting template
func (c *MeetingTemplateController) UpdateResource(ctx *gin.Context) {
	id := ctx.Param("id")
	resourceID := ctx.Param("resource_id")
	if id == "" || resourceID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID and resource ID are required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Bind request body
	var req struct {
		Title     string `json:"title" binding:"required"`
		Type      string `json:"type" binding:"required"`
		URL       string `json:"url"`
		FileID    string `json:"file_id"`
		Required  bool   `json:"required"`
		SortOrder int    `json:"sort_order"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Update resource
	err := c.templateService.UpdateResource(
		resourceID, userID, req.Title, req.Type, req.URL, req.FileID, req.Required, req.SortOrder,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update resource: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Resource updated successfully",
	})
}

// RemoveResource removes a resource from a meeting template
func (c *MeetingTemplateController) RemoveResource(ctx *gin.Context) {
	id := ctx.Param("id")
	resourceID := ctx.Param("resource_id")
	if id == "" || resourceID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID and resource ID are required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Remove resource
	err := c.templateService.RemoveResource(id, userID, resourceID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to remove resource: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Resource removed successfully",
	})
}

// CloneTemplate clones a meeting template
func (c *MeetingTemplateController) CloneTemplate(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Bind request body
	var req struct {
		Name             string `json:"name" binding:"required"`
		KeepParticipants bool   `json:"keep_participants"`
		KeepResources    bool   `json:"keep_resources"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Clone template
	template, err := c.templateService.CloneTemplate(id, userID, req.Name, req.KeepParticipants, req.KeepResources)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to clone template: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    template,
		"message": "Template cloned successfully",
	})
}

// CreateMeeting creates a meeting from a template
func (c *MeetingTemplateController) CreateMeeting(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Template ID is required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Bind request body
	var req struct {
		StartTime string `json:"start_time" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Parse start time
	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid start time format. Use RFC3339 format (e.g., 2023-01-01T15:00:00Z)",
		})
		return
	}

	// Create meeting from template
	meeting, err := c.templateService.CreateMeetingFromTemplate(id, userID, startTime)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create meeting from template: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    meeting,
		"message": "Meeting created successfully from template",
	})
}

// GetUserTemplates gets templates owned by the current user
func (c *MeetingTemplateController) GetUserTemplates(ctx *gin.Context) {
	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Get templates
	templates, err := c.templateService.GetUserTemplates(userID, nil)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get templates: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": templates,
	})
}

// GetTemplatesByCategory gets templates by category
func (c *MeetingTemplateController) GetTemplatesByCategory(ctx *gin.Context) {
	category := ctx.Query("category")
	if category == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Category is required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Get templates
	templates, err := c.templateService.GetTemplatesByCategory(category, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get templates: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": templates,
	})
}

// GetDefaultTemplates gets default templates
func (c *MeetingTemplateController) GetDefaultTemplates(ctx *gin.Context) {
	// Get tenant ID from context
	tenantID := ctx.GetString("tenant_id")

	// Get templates
	templates, err := c.templateService.GetDefaultTemplates(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get templates: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": templates,
	})
}

// GetOrganizationTemplates gets organization-wide templates
func (c *MeetingTemplateController) GetOrganizationTemplates(ctx *gin.Context) {
	// Get tenant ID from context
	tenantID := ctx.GetString("tenant_id")

	// Get templates
	templates, err := c.templateService.GetOrganizationTemplates(tenantID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get templates: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": templates,
	})
}

// SearchTemplates searches for meeting templates
func (c *MeetingTemplateController) SearchTemplates(ctx *gin.Context) {
	query := ctx.Query("query")
	if query == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Search query is required",
		})
		return
	}

	// Get user ID from context
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Search templates
	templates, err := c.templateService.SearchTemplates(query, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to search templates: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": templates,
	})
}
