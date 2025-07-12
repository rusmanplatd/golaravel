package services

import (
	"errors"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// MeetingTemplateServiceInterface defines the interface for meeting template service operations
type MeetingTemplateServiceInterface interface {
	// Basic CRUD
	GetAllTemplates(params map[string]interface{}) ([]models.MeetingTemplate, error)
	GetTemplateById(id string) (*models.MeetingTemplate, error)
	CreateTemplate(template *models.MeetingTemplate, userID string) error
	UpdateTemplate(template *models.MeetingTemplate, userID string) error
	DeleteTemplate(id string, userID string) error

	// Pagination
	PaginateTemplates(page, perPage int, params map[string]interface{}) ([]models.MeetingTemplate, int64, error)

	// Participants
	AddParticipant(templateID, userID, participantUserID, email, role string, required bool) error
	RemoveParticipant(templateID, userID, participantID string) error
	GetParticipants(templateID string) ([]models.MeetingTemplateParticipant, error)

	// Resources
	AddResource(templateID, userID, title, resourceType, url, fileID string, required bool, sortOrder int) (*models.MeetingTemplateResource, error)
	UpdateResource(resourceID, userID, title, resourceType, url, fileID string, required bool, sortOrder int) error
	RemoveResource(templateID, userID, resourceID string) error
	GetResources(templateID string) ([]models.MeetingTemplateResource, error)

	// Template operations
	CloneTemplate(templateID, userID, newName string, keepParticipants, keepResources bool) (*models.MeetingTemplate, error)
	CreateMeetingFromTemplate(templateID, userID string, startTime time.Time) (*models.Meeting, error)

	// Filtering
	GetUserTemplates(userID string, params map[string]interface{}) ([]models.MeetingTemplate, error)
	GetTemplatesByCategory(category string, userID string) ([]models.MeetingTemplate, error)
	GetDefaultTemplates(tenantID string) ([]models.MeetingTemplate, error)
	GetOrganizationTemplates(tenantID string) ([]models.MeetingTemplate, error)

	// Search
	SearchTemplates(query string, userID string) ([]models.MeetingTemplate, error)
}

// MeetingTemplateService implements the MeetingTemplateServiceInterface
type MeetingTemplateService struct {
	templateRepository repositories.MeetingTemplateRepositoryInterface
	userRepository     repositories.UserRepositoryInterface
	meetingRepository  repositories.MeetingRepositoryInterface
	logger             logger.Logger
}

// NewMeetingTemplateService creates a new meeting template service
func NewMeetingTemplateService(
	templateRepository repositories.MeetingTemplateRepositoryInterface,
	userRepository repositories.UserRepositoryInterface,
	meetingRepository repositories.MeetingRepositoryInterface,
	logger logger.Logger,
) *MeetingTemplateService {
	return &MeetingTemplateService{
		templateRepository: templateRepository,
		userRepository:     userRepository,
		meetingRepository:  meetingRepository,
		logger:             logger,
	}
}

// GetAllTemplates retrieves all meeting templates with optional filtering
func (s *MeetingTemplateService) GetAllTemplates(params map[string]interface{}) ([]models.MeetingTemplate, error) {
	return s.templateRepository.FindAll(params)
}

// GetTemplateById retrieves a meeting template by ID
func (s *MeetingTemplateService) GetTemplateById(id string) (*models.MeetingTemplate, error) {
	return s.templateRepository.FindById(id)
}

// CreateTemplate creates a new meeting template
func (s *MeetingTemplateService) CreateTemplate(template *models.MeetingTemplate, userID string) error {
	// Set creator
	template.CreatedBy = userID
	template.UpdatedBy = userID
	template.OwnerID = userID

	// Validate template
	if err := s.validateTemplate(template); err != nil {
		return err
	}

	// Create template
	return s.templateRepository.Create(template)
}

// UpdateTemplate updates an existing meeting template
func (s *MeetingTemplateService) UpdateTemplate(template *models.MeetingTemplate, userID string) error {
	// Get existing template
	existingTemplate, err := s.templateRepository.FindById(template.ID)
	if err != nil {
		return err
	}

	// Check if user is authorized to update the template
	if existingTemplate.OwnerID != userID {
		return errors.New("unauthorized to update this template")
	}

	// Preserve fields that shouldn't be updated
	template.CreatedAt = existingTemplate.CreatedAt
	template.CreatedBy = existingTemplate.CreatedBy
	template.UpdatedBy = userID

	// Validate template
	if err := s.validateTemplate(template); err != nil {
		return err
	}

	return s.templateRepository.Update(template)
}

// DeleteTemplate deletes a meeting template
func (s *MeetingTemplateService) DeleteTemplate(id string, userID string) error {
	// Get existing template
	existingTemplate, err := s.templateRepository.FindById(id)
	if err != nil {
		return err
	}

	// Check if user is authorized to delete the template
	if existingTemplate.OwnerID != userID {
		return errors.New("unauthorized to delete this template")
	}

	return s.templateRepository.Delete(id)
}

// PaginateTemplates returns a paginated list of meeting templates
func (s *MeetingTemplateService) PaginateTemplates(page, perPage int, params map[string]interface{}) ([]models.MeetingTemplate, int64, error) {
	return s.templateRepository.Paginate(page, perPage, params)
}

// AddParticipant adds a participant to a meeting template
func (s *MeetingTemplateService) AddParticipant(templateID, userID, participantUserID, email, role string, required bool) error {
	// Get existing template
	existingTemplate, err := s.templateRepository.FindById(templateID)
	if err != nil {
		return err
	}

	// Check if user is authorized to add participants
	if existingTemplate.OwnerID != userID {
		return errors.New("unauthorized to add participants to this template")
	}

	// If user ID is provided, check if user exists
	if participantUserID != "" {
		var user models.User
		err = s.userRepository.FindByID(participantUserID, &user)
		if err != nil {
			return errors.New("participant user not found")
		}
	}

	// Add participant
	return s.templateRepository.AddParticipant(templateID, participantUserID, email, role, required)
}

// RemoveParticipant removes a participant from a meeting template
func (s *MeetingTemplateService) RemoveParticipant(templateID, userID, participantID string) error {
	// Get existing template
	existingTemplate, err := s.templateRepository.FindById(templateID)
	if err != nil {
		return err
	}

	// Check if user is authorized to remove participants
	if existingTemplate.OwnerID != userID {
		return errors.New("unauthorized to remove participants from this template")
	}

	return s.templateRepository.RemoveParticipant(templateID, participantID)
}

// GetParticipants retrieves all participants for a meeting template
func (s *MeetingTemplateService) GetParticipants(templateID string) ([]models.MeetingTemplateParticipant, error) {
	return s.templateRepository.GetParticipants(templateID)
}

// AddResource adds a resource to a meeting template
func (s *MeetingTemplateService) AddResource(templateID, userID, title, resourceType, url, fileID string, required bool, sortOrder int) (*models.MeetingTemplateResource, error) {
	// Get existing template
	existingTemplate, err := s.templateRepository.FindById(templateID)
	if err != nil {
		return nil, err
	}

	// Check if user is authorized to add resources
	if existingTemplate.OwnerID != userID {
		return nil, errors.New("unauthorized to add resources to this template")
	}

	// Create resource
	resource := &models.MeetingTemplateResource{
		TemplateID: templateID,
		Title:      title,
		Type:       models.ResourceType(resourceType),
		URL:        url,
		FileID:     fileID,
		Required:   required,
		SortOrder:  sortOrder,
		CreatedBy:  userID,
		UpdatedBy:  userID,
	}

	// Add resource
	err = s.templateRepository.AddResource(resource)
	if err != nil {
		return nil, err
	}

	return resource, nil
}

// UpdateResource updates a meeting template resource
func (s *MeetingTemplateService) UpdateResource(resourceID, userID, title, resourceType, url, fileID string, required bool, sortOrder int) error {
	// Get existing resource
	resources, err := s.templateRepository.GetResources(resourceID)
	if err != nil {
		return err
	}

	// Find the resource
	var resource *models.MeetingTemplateResource
	for _, r := range resources {
		if r.ID == resourceID {
			resource = &r
			break
		}
	}

	if resource == nil {
		return errors.New("resource not found")
	}

	// Get template to check ownership
	template, err := s.templateRepository.FindById(resource.TemplateID)
	if err != nil {
		return err
	}

	// Check if user is authorized to update resources
	if template.OwnerID != userID {
		return errors.New("unauthorized to update resources for this template")
	}

	// Update resource
	resource.Title = title
	resource.Type = models.ResourceType(resourceType)
	resource.URL = url
	resource.FileID = fileID
	resource.Required = required
	resource.SortOrder = sortOrder
	resource.UpdatedBy = userID

	return s.templateRepository.UpdateResource(resource)
}

// RemoveResource removes a resource from a meeting template
func (s *MeetingTemplateService) RemoveResource(templateID, userID, resourceID string) error {
	// Get existing template
	existingTemplate, err := s.templateRepository.FindById(templateID)
	if err != nil {
		return err
	}

	// Check if user is authorized to remove resources
	if existingTemplate.OwnerID != userID {
		return errors.New("unauthorized to remove resources from this template")
	}

	return s.templateRepository.RemoveResource(resourceID)
}

// GetResources retrieves all resources for a meeting template
func (s *MeetingTemplateService) GetResources(templateID string) ([]models.MeetingTemplateResource, error) {
	return s.templateRepository.GetResources(templateID)
}

// CloneTemplate clones a meeting template
func (s *MeetingTemplateService) CloneTemplate(templateID, userID, newName string, keepParticipants, keepResources bool) (*models.MeetingTemplate, error) {
	// Get existing template
	existingTemplate, err := s.templateRepository.FindById(templateID)
	if err != nil {
		return nil, err
	}

	// Create new template
	newTemplate := &models.MeetingTemplate{
		Name:             newName,
		Description:      existingTemplate.Description,
		Category:         existingTemplate.Category,
		Duration:         existingTemplate.Duration,
		Location:         existingTemplate.Location,
		MeetingType:      existingTemplate.MeetingType,
		IsOnline:         existingTemplate.IsOnline,
		IsPrivate:        existingTemplate.IsPrivate,
		LiveKitEnabled:   existingTemplate.LiveKitEnabled,
		TimeZone:         existingTemplate.TimeZone,
		AgendaTemplate:   existingTemplate.AgendaTemplate,
		OwnerID:          userID,
		OrganizationWide: false, // Clone is not organization-wide by default
		TenantID:         existingTemplate.TenantID,
		CreatedBy:        userID,
		UpdatedBy:        userID,
		Metadata:         make(map[string]interface{}),
	}

	// Set audit fields
	newTemplate.BaseModel.SetCreatedBy(userID)
	newTemplate.BaseModel.SetUpdatedBy(userID)

	// Copy metadata
	if existingTemplate.Metadata != nil {
		for k, v := range existingTemplate.Metadata {
			newTemplate.Metadata[k] = v
		}
	}

	// Add reference to original template
	newTemplate.Metadata["cloned_from"] = existingTemplate.ID

	// Create new template
	err = s.templateRepository.Create(newTemplate)
	if err != nil {
		return nil, err
	}

	// Clone participants if requested
	if keepParticipants {
		participants, err := s.templateRepository.GetParticipants(templateID)
		if err != nil {
			s.logger.Error("Failed to get participants for cloning",
				logger.String("template_id", templateID),
				logger.ErrorField(err))
		} else {
			for _, participant := range participants {
				err = s.templateRepository.AddParticipant(
					newTemplate.ID,
					participant.UserID,
					participant.Email,
					string(participant.Role),
					participant.Required,
				)
				if err != nil {
					s.logger.Error("Failed to clone participant",
						logger.String("template_id", templateID),
						logger.String("participant_id", participant.ID),
						logger.ErrorField(err))
				}
			}
		}
	}

	// Clone resources if requested
	if keepResources {
		resources, err := s.templateRepository.GetResources(templateID)
		if err != nil {
			s.logger.Error("Failed to get resources for cloning",
				logger.String("template_id", templateID),
				logger.ErrorField(err))
		} else {
			for _, resource := range resources {
				newResource := &models.MeetingTemplateResource{
					TemplateID: newTemplate.ID,
					Title:      resource.Title,
					Type:       resource.Type,
					URL:        resource.URL,
					FileID:     resource.FileID,
					Required:   resource.Required,
					SortOrder:  resource.SortOrder,
					CreatedBy:  userID,
					UpdatedBy:  userID,
				}

				err = s.templateRepository.AddResource(newResource)
				if err != nil {
					s.logger.Error("Failed to clone resource",
						logger.String("template_id", templateID),
						logger.String("resource_id", resource.ID),
						logger.ErrorField(err))
				}
			}
		}
	}

	return newTemplate, nil
}

// CreateMeetingFromTemplate creates a new meeting from a template
func (s *MeetingTemplateService) CreateMeetingFromTemplate(templateID, userID string, startTime time.Time) (*models.Meeting, error) {
	// Get template
	template, err := s.templateRepository.FindById(templateID)
	if err != nil {
		return nil, err
	}

	// Create meeting from template
	meeting := template.CreateMeetingFromTemplate(startTime, userID)

	// Create meeting
	err = s.meetingRepository.Create(meeting)
	if err != nil {
		return nil, err
	}

	// Add participants from template
	participants, err := s.templateRepository.GetParticipants(templateID)
	if err != nil {
		s.logger.Error("Failed to get participants for meeting creation",
			logger.String("template_id", templateID),
			logger.ErrorField(err))
	} else {
		for _, participant := range participants {
			// Skip if no user ID or email
			if participant.UserID == "" && participant.Email == "" {
				continue
			}

			participantID := participant.UserID
			status := "pending"

			// Add participant to meeting
			err = s.meetingRepository.AddParticipant(meeting.ID, participantID, status, string(participant.Role))
			if err != nil {
				s.logger.Error("Failed to add participant to meeting",
					logger.String("meeting_id", meeting.ID),
					logger.String("participant_id", participant.ID),
					logger.ErrorField(err))
			}
		}
	}

	return meeting, nil
}

// GetUserTemplates retrieves meeting templates for a specific user
func (s *MeetingTemplateService) GetUserTemplates(userID string, params map[string]interface{}) ([]models.MeetingTemplate, error) {
	return s.templateRepository.FindByOwner(userID, params)
}

// GetTemplatesByCategory retrieves meeting templates by category
func (s *MeetingTemplateService) GetTemplatesByCategory(category string, userID string) ([]models.MeetingTemplate, error) {
	// Get user's templates in this category
	params := map[string]interface{}{
		"owner_id": userID,
	}
	return s.templateRepository.FindByCategory(category, params)
}

// GetDefaultTemplates retrieves default meeting templates
func (s *MeetingTemplateService) GetDefaultTemplates(tenantID string) ([]models.MeetingTemplate, error) {
	return s.templateRepository.FindDefault(tenantID)
}

// GetOrganizationTemplates retrieves organization-wide meeting templates
func (s *MeetingTemplateService) GetOrganizationTemplates(tenantID string) ([]models.MeetingTemplate, error) {
	return s.templateRepository.FindOrganizationWide(tenantID)
}

// SearchTemplates searches for meeting templates
func (s *MeetingTemplateService) SearchTemplates(query string, userID string) ([]models.MeetingTemplate, error) {
	// Search all templates
	allTemplates, err := s.templateRepository.Search(query)
	if err != nil {
		return nil, err
	}

	// Filter to only include templates where user is owner or organization-wide templates
	var userTemplates []models.MeetingTemplate
	for _, template := range allTemplates {
		if template.OwnerID == userID || template.OrganizationWide {
			userTemplates = append(userTemplates, template)
		}
	}

	return userTemplates, nil
}

// validateTemplate validates a meeting template
func (s *MeetingTemplateService) validateTemplate(template *models.MeetingTemplate) error {
	// Name is required
	if template.Name == "" {
		return errors.New("template name is required")
	}

	// Duration must be positive
	if template.Duration <= 0 {
		return errors.New("template duration must be positive")
	}

	// Owner is required
	if template.OwnerID == "" {
		return errors.New("template owner is required")
	}

	return nil
}
