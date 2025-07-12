package repositories

import (
	"errors"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"gorm.io/gorm"
)

// MeetingTemplateRepositoryInterface defines the interface for meeting template repository operations
type MeetingTemplateRepositoryInterface interface {
	// Basic CRUD
	FindAll(params map[string]interface{}) ([]models.MeetingTemplate, error)
	FindById(id string) (*models.MeetingTemplate, error)
	Create(template *models.MeetingTemplate) error
	Update(template *models.MeetingTemplate) error
	Delete(id string) error

	// Pagination
	Paginate(page, perPage int, params map[string]interface{}) ([]models.MeetingTemplate, int64, error)

	// Participants
	AddParticipant(templateID, userID, email, role string, required bool) error
	RemoveParticipant(templateID, participantID string) error
	GetParticipants(templateID string) ([]models.MeetingTemplateParticipant, error)

	// Resources
	AddResource(resource *models.MeetingTemplateResource) error
	UpdateResource(resource *models.MeetingTemplateResource) error
	RemoveResource(resourceID string) error
	GetResources(templateID string) ([]models.MeetingTemplateResource, error)

	// Filtering
	FindByOwner(ownerID string, params map[string]interface{}) ([]models.MeetingTemplate, error)
	FindByCategory(category string, params map[string]interface{}) ([]models.MeetingTemplate, error)
	FindDefault(tenantID string) ([]models.MeetingTemplate, error)
	FindOrganizationWide(tenantID string) ([]models.MeetingTemplate, error)

	// Search
	Search(query string) ([]models.MeetingTemplate, error)
}

// MeetingTemplateRepository implements the MeetingTemplateRepositoryInterface
type MeetingTemplateRepository struct {
	db *database.Database
}

// NewMeetingTemplateRepository creates a new meeting template repository
func NewMeetingTemplateRepository(db *database.Database) *MeetingTemplateRepository {
	return &MeetingTemplateRepository{db: db}
}

// FindAll retrieves all meeting templates with optional filtering
func (r *MeetingTemplateRepository) FindAll(params map[string]interface{}) ([]models.MeetingTemplate, error) {
	var templates []models.MeetingTemplate

	query := r.db.Default()

	// Apply filters from params
	if params != nil {
		if ownerID, ok := params["owner_id"].(string); ok && ownerID != "" {
			query = query.Where("owner_id = ?", ownerID)
		}

		if category, ok := params["category"].(string); ok && category != "" {
			query = query.Where("category = ?", category)
		}

		if tenantID, ok := params["tenant_id"].(string); ok && tenantID != "" {
			query = query.Where("tenant_id = ? OR organization_wide = true", tenantID)
		}

		if isDefault, ok := params["is_default"].(bool); ok {
			query = query.Where("is_default = ?", isDefault)
		}

		if organizationWide, ok := params["organization_wide"].(bool); ok {
			query = query.Where("organization_wide = ?", organizationWide)
		}

		if limit, ok := params["limit"].(int); ok && limit > 0 {
			query = query.Limit(limit)
		}

		if orderBy, ok := params["order_by"].(string); ok && orderBy != "" {
			direction := "ASC"
			if dir, ok := params["direction"].(string); ok && (dir == "DESC" || dir == "desc") {
				direction = "DESC"
			}
			query = query.Order(orderBy + " " + direction)
		} else {
			// Default ordering
			query = query.Order("created_at DESC")
		}
	}

	result := query.Find(&templates)
	if result.Error != nil {
		return nil, result.Error
	}

	return templates, nil
}

// FindById retrieves a meeting template by ID
func (r *MeetingTemplateRepository) FindById(id string) (*models.MeetingTemplate, error) {
	var template models.MeetingTemplate

	result := r.db.Default().
		Preload("DefaultParticipants").
		Preload("DefaultResources").
		First(&template, "id = ?", id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("meeting template not found")
		}
		return nil, result.Error
	}

	return &template, nil
}

// Create creates a new meeting template
func (r *MeetingTemplateRepository) Create(template *models.MeetingTemplate) error {
	return r.db.Default().Create(template).Error
}

// Update updates an existing meeting template
func (r *MeetingTemplateRepository) Update(template *models.MeetingTemplate) error {
	return r.db.Default().Save(template).Error
}

// Delete deletes a meeting template
func (r *MeetingTemplateRepository) Delete(id string) error {
	return r.db.Default().Delete(&models.MeetingTemplate{}, "id = ?", id).Error
}

// Paginate returns a paginated list of meeting templates
func (r *MeetingTemplateRepository) Paginate(page, perPage int, params map[string]interface{}) ([]models.MeetingTemplate, int64, error) {
	var templates []models.MeetingTemplate
	var total int64

	query := r.db.Default()

	// Apply filters from params
	if params != nil {
		if ownerID, ok := params["owner_id"].(string); ok && ownerID != "" {
			query = query.Where("owner_id = ?", ownerID)
		}

		if category, ok := params["category"].(string); ok && category != "" {
			query = query.Where("category = ?", category)
		}

		if tenantID, ok := params["tenant_id"].(string); ok && tenantID != "" {
			query = query.Where("tenant_id = ? OR organization_wide = true", tenantID)
		}

		if isDefault, ok := params["is_default"].(bool); ok {
			query = query.Where("is_default = ?", isDefault)
		}

		if organizationWide, ok := params["organization_wide"].(bool); ok {
			query = query.Where("organization_wide = ?", organizationWide)
		}

		if search, ok := params["search"].(string); ok && search != "" {
			query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
		}

		if orderBy, ok := params["order_by"].(string); ok && orderBy != "" {
			direction := "ASC"
			if dir, ok := params["direction"].(string); ok && (dir == "DESC" || dir == "desc") {
				direction = "DESC"
			}
			query = query.Order(orderBy + " " + direction)
		} else {
			// Default ordering
			query = query.Order("created_at DESC")
		}
	}

	// Count total records
	query.Model(&models.MeetingTemplate{}).Count(&total)

	// Calculate offset
	offset := (page - 1) * perPage

	// Get paginated records
	result := query.Offset(offset).Limit(perPage).Find(&templates)
	if result.Error != nil {
		return nil, 0, result.Error
	}

	return templates, total, nil
}

// AddParticipant adds a participant to a meeting template
func (r *MeetingTemplateRepository) AddParticipant(templateID, userID, email, role string, required bool) error {
	participant := models.MeetingTemplateParticipant{
		TemplateID: templateID,
		UserID:     userID,
		Email:      email,
		Role:       models.MeetingParticipantRole(role),
		Required:   required,
	}

	return r.db.Default().Create(&participant).Error
}

// RemoveParticipant removes a participant from a meeting template
func (r *MeetingTemplateRepository) RemoveParticipant(templateID, participantID string) error {
	return r.db.Default().Delete(&models.MeetingTemplateParticipant{}, "template_id = ? AND id = ?", templateID, participantID).Error
}

// GetParticipants retrieves all participants for a meeting template
func (r *MeetingTemplateRepository) GetParticipants(templateID string) ([]models.MeetingTemplateParticipant, error) {
	var participants []models.MeetingTemplateParticipant

	result := r.db.Default().
		Preload("User").
		Where("template_id = ?", templateID).
		Find(&participants)

	if result.Error != nil {
		return nil, result.Error
	}

	return participants, nil
}

// AddResource adds a resource to a meeting template
func (r *MeetingTemplateRepository) AddResource(resource *models.MeetingTemplateResource) error {
	return r.db.Default().Create(resource).Error
}

// UpdateResource updates a meeting template resource
func (r *MeetingTemplateRepository) UpdateResource(resource *models.MeetingTemplateResource) error {
	return r.db.Default().Save(resource).Error
}

// RemoveResource removes a resource from a meeting template
func (r *MeetingTemplateRepository) RemoveResource(resourceID string) error {
	return r.db.Default().Delete(&models.MeetingTemplateResource{}, "id = ?", resourceID).Error
}

// GetResources retrieves all resources for a meeting template
func (r *MeetingTemplateRepository) GetResources(templateID string) ([]models.MeetingTemplateResource, error) {
	var resources []models.MeetingTemplateResource

	result := r.db.Default().
		Preload("File").
		Where("template_id = ?", templateID).
		Order("sort_order ASC").
		Find(&resources)

	if result.Error != nil {
		return nil, result.Error
	}

	return resources, nil
}

// FindByOwner retrieves meeting templates by owner ID
func (r *MeetingTemplateRepository) FindByOwner(ownerID string, params map[string]interface{}) ([]models.MeetingTemplate, error) {
	if params == nil {
		params = make(map[string]interface{})
	}
	params["owner_id"] = ownerID

	return r.FindAll(params)
}

// FindByCategory retrieves meeting templates by category
func (r *MeetingTemplateRepository) FindByCategory(category string, params map[string]interface{}) ([]models.MeetingTemplate, error) {
	if params == nil {
		params = make(map[string]interface{})
	}
	params["category"] = category

	return r.FindAll(params)
}

// FindDefault retrieves default meeting templates
func (r *MeetingTemplateRepository) FindDefault(tenantID string) ([]models.MeetingTemplate, error) {
	params := map[string]interface{}{
		"is_default": true,
	}

	if tenantID != "" {
		params["tenant_id"] = tenantID
	}

	return r.FindAll(params)
}

// FindOrganizationWide retrieves organization-wide meeting templates
func (r *MeetingTemplateRepository) FindOrganizationWide(tenantID string) ([]models.MeetingTemplate, error) {
	params := map[string]interface{}{
		"organization_wide": true,
	}

	if tenantID != "" {
		params["tenant_id"] = tenantID
	}

	return r.FindAll(params)
}

// Search searches for meeting templates
func (r *MeetingTemplateRepository) Search(query string) ([]models.MeetingTemplate, error) {
	var templates []models.MeetingTemplate

	result := r.db.Default().
		Where("name ILIKE ? OR description ILIKE ?", "%"+query+"%", "%"+query+"%").
		Order("created_at DESC").
		Find(&templates)

	if result.Error != nil {
		return nil, result.Error
	}

	return templates, nil
}
