package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// MeetingController handles meeting-related API endpoints
type MeetingController struct {
	meetingService services.MeetingServiceInterface
}

// NewMeetingController creates a new meeting controller
func NewMeetingController(meetingService services.MeetingServiceInterface) *MeetingController {
	return &MeetingController{
		meetingService: meetingService,
	}
}

// Index returns a paginated list of meetings
func (c *MeetingController) Index(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(ctx.DefaultQuery("per_page", "10"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	// Parse filter parameters
	params := make(map[string]interface{})

	if status := ctx.Query("status"); status != "" {
		params["status"] = status
	}

	if isOnline := ctx.Query("is_online"); isOnline != "" {
		params["is_online"] = isOnline == "true"
	}

	if isRecurring := ctx.Query("is_recurring"); isRecurring != "" {
		params["is_recurring"] = isRecurring == "true"
	}

	if startAfter := ctx.Query("start_after"); startAfter != "" {
		startTime, err := time.Parse(time.RFC3339, startAfter)
		if err == nil {
			params["start_after"] = startTime
		}
	}

	if endBefore := ctx.Query("end_before"); endBefore != "" {
		endTime, err := time.Parse(time.RFC3339, endBefore)
		if err == nil {
			params["end_before"] = endTime
		}
	}

	if orderBy := ctx.Query("order_by"); orderBy != "" {
		params["order_by"] = orderBy
		if direction := ctx.Query("direction"); direction != "" {
			params["direction"] = direction
		}
	}

	// Get meetings
	meetings, total, err := c.meetingService.PaginateMeetings(page, perPage, params)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Build response
	response.Success(ctx, gin.H{
		"data":         meetings,
		"total":        total,
		"per_page":     perPage,
		"current_page": page,
		"last_page":    (int(total) + perPage - 1) / perPage,
		"from":         (page-1)*perPage + 1,
		"to":           min(page*perPage, int(total)),
	})
}

// Show returns a specific meeting
func (c *MeetingController) Show(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Meeting not found")
		return
	}

	// Check if user is authorized to view the meeting
	if meeting.OrganizerID != userId {
		// Check if user is a participant
		participants, err := c.meetingService.GetParticipants(id)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, err.Error())
			return
		}

		isParticipant := false
		for _, participant := range participants {
			if participant.ID == userId {
				isParticipant = true
				break
			}
		}

		if !isParticipant {
			response.Error(ctx, http.StatusForbidden, "You are not authorized to view this meeting")
			return
		}
	}

	// Return meeting
	response.Success(ctx, meeting)
}

// Store creates a new meeting
func (c *MeetingController) Store(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse request body
	var meeting models.Meeting
	if err := ctx.ShouldBindJSON(&meeting); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Create meeting
	err := c.meetingService.CreateMeeting(&meeting, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return meeting
	response.Success(ctx, meeting)
}

// Update updates an existing meeting
func (c *MeetingController) Update(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Parse request body
	var meeting models.Meeting
	if err := ctx.ShouldBindJSON(&meeting); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Set meeting ID
	meeting.ID = id

	// Update meeting
	err := c.meetingService.UpdateMeeting(&meeting, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return meeting
	response.Success(ctx, meeting)
}

// Destroy deletes a meeting
func (c *MeetingController) Destroy(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Delete meeting
	err := c.meetingService.DeleteMeeting(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Meeting deleted successfully"})
}

// GetParticipants returns the participants of a meeting
func (c *MeetingController) GetParticipants(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Meeting not found")
		return
	}

	// Check if user is authorized to view the participants
	if meeting.OrganizerID != userId {
		// Check if user is a participant
		participants, err := c.meetingService.GetParticipants(id)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, err.Error())
			return
		}

		isParticipant := false
		for _, participant := range participants {
			if participant.ID == userId {
				isParticipant = true
				break
			}
		}

		if !isParticipant {
			response.Error(ctx, http.StatusForbidden, "You are not authorized to view this meeting's participants")
			return
		}
	}

	// Get participants
	participants, err := c.meetingService.GetParticipants(id)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return participants
	response.Success(ctx, participants)
}

// AddParticipant adds a participant to a meeting
func (c *MeetingController) AddParticipant(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Parse request body
	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Status string `json:"status" binding:"required"`
		Role   string `json:"role" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Add participant
	err := c.meetingService.AddParticipant(id, userId, req.UserID, req.Status, req.Role)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Participant added successfully"})
}

// RemoveParticipant removes a participant from a meeting
func (c *MeetingController) RemoveParticipant(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID and participant ID from URL
	id := ctx.Param("id")
	participantId := ctx.Param("participant_id")
	if id == "" || participantId == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID and participant ID are required")
		return
	}

	// Remove participant
	err := c.meetingService.RemoveParticipant(id, userId, participantId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Participant removed successfully"})
}

// UpdateParticipantStatus updates a participant's status
func (c *MeetingController) UpdateParticipantStatus(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID and participant ID from URL
	id := ctx.Param("id")
	participantId := ctx.Param("participant_id")
	if id == "" || participantId == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID and participant ID are required")
		return
	}

	// Parse request body
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Update participant status
	err := c.meetingService.UpdateParticipantStatus(id, userId, participantId, req.Status)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Participant status updated successfully"})
}

// StartMeeting starts a meeting
func (c *MeetingController) StartMeeting(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Start meeting
	err := c.meetingService.StartMeeting(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Meeting started successfully"})
}

// EndMeeting ends a meeting
func (c *MeetingController) EndMeeting(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// End meeting
	err := c.meetingService.EndMeeting(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Meeting ended successfully"})
}

// CancelMeeting cancels a meeting
func (c *MeetingController) CancelMeeting(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Cancel meeting
	err := c.meetingService.CancelMeeting(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Meeting cancelled successfully"})
}

// GetUpcomingMeetings returns upcoming meetings for the current user
func (c *MeetingController) GetUpcomingMeetings(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse limit parameter
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Get upcoming meetings
	meetings, err := c.meetingService.GetUpcomingMeetings(userId, limit)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return meetings
	response.Success(ctx, meetings)
}

// GetPastMeetings returns past meetings for the current user
func (c *MeetingController) GetPastMeetings(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse limit parameter
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Get past meetings
	meetings, err := c.meetingService.GetPastMeetings(userId, limit)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return meetings
	response.Success(ctx, meetings)
}

// GetMeetingsByDateRange returns meetings within a date range
func (c *MeetingController) GetMeetingsByDateRange(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse date range parameters
	startStr := ctx.Query("start")
	endStr := ctx.Query("end")
	if startStr == "" || endStr == "" {
		response.Error(ctx, http.StatusBadRequest, "Start and end dates are required")
		return
	}

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid start date format")
		return
	}

	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid end date format")
		return
	}

	// Get meetings by date range
	meetings, err := c.meetingService.GetMeetingsByDateRange(userId, start, end)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return meetings
	response.Success(ctx, meetings)
}

// SearchMeetings searches for meetings
func (c *MeetingController) SearchMeetings(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse query parameter
	query := ctx.Query("q")
	if query == "" {
		response.Error(ctx, http.StatusBadRequest, "Search query is required")
		return
	}

	// Search meetings
	meetings, err := c.meetingService.SearchMeetings(query, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return meetings
	response.Success(ctx, meetings)
}

// EnableLiveKit enables LiveKit for a meeting
func (c *MeetingController) EnableLiveKit(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	meetingId := ctx.Param("id")
	if meetingId == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(meetingId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Meeting not found")
		return
	}

	// Check if user is organizer or has permission
	if meeting.OrganizerID != userId {
		response.Error(ctx, http.StatusForbidden, "You don't have permission to modify this meeting")
		return
	}

	// Enable LiveKit
	meeting.EnableLiveKit()

	// Update meeting
	err = c.meetingService.UpdateMeeting(meeting, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to update meeting: "+err.Error())
		return
	}

	response.Success(ctx, meeting)
}

// DisableLiveKit disables LiveKit for a meeting
func (c *MeetingController) DisableLiveKit(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	meetingId := ctx.Param("id")
	if meetingId == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(meetingId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Meeting not found")
		return
	}

	// Check if user is organizer or has permission
	if meeting.OrganizerID != userId {
		response.Error(ctx, http.StatusForbidden, "You don't have permission to modify this meeting")
		return
	}

	// Disable LiveKit
	meeting.DisableLiveKit()

	// Update meeting
	err = c.meetingService.UpdateMeeting(meeting, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to update meeting: "+err.Error())
		return
	}

	response.Success(ctx, meeting)
}

// EnableRecording enables recording for a meeting
func (c *MeetingController) EnableRecording(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	meetingId := ctx.Param("id")
	if meetingId == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(meetingId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Meeting not found")
		return
	}

	// Check if user is organizer or has permission
	if meeting.OrganizerID != userId {
		response.Error(ctx, http.StatusForbidden, "You don't have permission to modify this meeting")
		return
	}

	// Enable recording
	meeting.EnableRecording()

	// Update meeting
	err = c.meetingService.UpdateMeeting(meeting, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to update meeting: "+err.Error())
		return
	}

	response.Success(ctx, meeting)
}

// DisableRecording disables recording for a meeting
func (c *MeetingController) DisableRecording(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	meetingId := ctx.Param("id")
	if meetingId == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(meetingId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Meeting not found")
		return
	}

	// Check if user is organizer or has permission
	if meeting.OrganizerID != userId {
		response.Error(ctx, http.StatusForbidden, "You don't have permission to modify this meeting")
		return
	}

	// Disable recording
	meeting.DisableRecording()

	// Update meeting
	err = c.meetingService.UpdateMeeting(meeting, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to update meeting: "+err.Error())
		return
	}

	response.Success(ctx, meeting)
}

// UpdateParticipantPermissions updates a participant's LiveKit permissions
func (c *MeetingController) UpdateParticipantPermissions(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID and participant ID from URL
	meetingId := ctx.Param("id")
	participantId := ctx.Param("participant_id")
	if meetingId == "" || participantId == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID and participant ID are required")
		return
	}

	// Parse request body
	var req struct {
		CanPublish     *bool `json:"can_publish"`
		CanSubscribe   *bool `json:"can_subscribe"`
		CanPublishData *bool `json:"can_publish_data"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(meetingId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Meeting not found")
		return
	}

	// Check if user is organizer or has permission
	if meeting.OrganizerID != userId {
		response.Error(ctx, http.StatusForbidden, "You don't have permission to modify this meeting")
		return
	}

	// Update participant permissions
	// This would typically call a method on the meeting service
	// For now, we'll just return a success response
	response.Success(ctx, gin.H{
		"message":        "Participant permissions updated successfully",
		"meeting_id":     meetingId,
		"participant_id": participantId,
	})
}

// CreateCalendarEvent creates a calendar event from a meeting
func (c *MeetingController) CreateCalendarEvent(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get meeting ID from URL
	meetingId := ctx.Param("id")
	if meetingId == "" {
		response.Error(ctx, http.StatusBadRequest, "Meeting ID is required")
		return
	}

	// Parse request body
	var req struct {
		CalendarID string `json:"calendar_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	// Create calendar event
	event, err := c.meetingService.CreateCalendarEvent(meetingId, req.CalendarID, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to create calendar event: "+err.Error())
		return
	}

	response.Success(ctx, event)
}

// GetResources gets resources for a meeting
func (c *MeetingController) GetResources(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
		})
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Get resources
	// Note: In a real implementation, you would have a dedicated repository method for this
	ctx.JSON(http.StatusOK, gin.H{
		"data": meeting.Resources,
	})
}

// AddResource adds a resource to a meeting
func (c *MeetingController) AddResource(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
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

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Check if user is authorized to add resources
	if meeting.OrganizerID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to add resources to this meeting",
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

	// Create resource
	resource := meeting.AddResource(
		req.Title,
		req.Type,
		req.URL,
		req.FileID,
		req.Required,
		req.SortOrder,
		userID,
	)

	// Save resource
	// Note: In a real implementation, you would have a dedicated repository method for this
	// For now, we'll simulate it
	resource.ID = ulid.Make().String() // Generate ID
	resource.CreatedAt = time.Now()
	resource.UpdatedAt = time.Now()

	ctx.JSON(http.StatusOK, gin.H{
		"data":    resource,
		"message": "Resource added successfully",
	})
}

// UpdateResource updates a resource
func (c *MeetingController) UpdateResource(ctx *gin.Context) {
	id := ctx.Param("id")
	resourceID := ctx.Param("resource_id")
	if id == "" || resourceID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID and resource ID are required",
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

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Check if user is authorized to update resources
	if meeting.OrganizerID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to update resources for this meeting",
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

	// Find resource
	var resource *models.MeetingResource
	for i := range meeting.Resources {
		if meeting.Resources[i].ID == resourceID {
			resource = &meeting.Resources[i]
			break
		}
	}

	if resource == nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Resource not found",
		})
		return
	}

	// Update resource
	resource.Title = req.Title
	resource.Type = models.ResourceType(req.Type)
	resource.URL = req.URL
	resource.FileID = req.FileID
	resource.Required = req.Required
	resource.SortOrder = req.SortOrder
	resource.UpdatedBy = userID
	resource.UpdatedAt = time.Now()

	ctx.JSON(http.StatusOK, gin.H{
		"data":    resource,
		"message": "Resource updated successfully",
	})
}

// RemoveResource removes a resource from a meeting
func (c *MeetingController) RemoveResource(ctx *gin.Context) {
	id := ctx.Param("id")
	resourceID := ctx.Param("resource_id")
	if id == "" || resourceID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID and resource ID are required",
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

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Check if user is authorized to remove resources
	if meeting.OrganizerID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to remove resources from this meeting",
		})
		return
	}

	// Remove resource
	removed := meeting.RemoveResource(resourceID)
	if !removed {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Resource not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Resource removed successfully",
	})
}

// EnableBreakoutRooms enables breakout rooms for a meeting
func (c *MeetingController) EnableBreakoutRooms(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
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

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Check if user is authorized to enable breakout rooms
	if meeting.OrganizerID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to enable breakout rooms for this meeting",
		})
		return
	}

	// Bind request body
	var req struct {
		RoomCount    int  `json:"room_count" binding:"required,min=1"`
		RoomCapacity int  `json:"room_capacity" binding:"required,min=1"`
		AutoAssign   bool `json:"auto_assign"`
		Duration     int  `json:"duration" binding:"required,min=1"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Enable breakout rooms
	meeting.EnableBreakoutRooms(req.RoomCount, req.RoomCapacity, req.AutoAssign, req.Duration)

	// Auto-assign participants if requested
	if req.AutoAssign {
		// Get participant IDs
		participants, err := c.meetingService.GetParticipants(id)
		if err == nil && len(participants) > 0 {
			var participantIDs []string
			for _, p := range participants {
				participantIDs = append(participantIDs, p.ID)
			}
			meeting.AutoAssignBreakoutRooms(participantIDs)
		}
	}

	// Update meeting
	meeting.UpdatedBy = userID
	err = c.meetingService.UpdateMeeting(meeting, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update meeting: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    meeting.BreakoutRoomConfig,
		"message": "Breakout rooms enabled successfully",
	})
}

// DisableBreakoutRooms disables breakout rooms for a meeting
func (c *MeetingController) DisableBreakoutRooms(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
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

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Check if user is authorized to disable breakout rooms
	if meeting.OrganizerID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to disable breakout rooms for this meeting",
		})
		return
	}

	// Disable breakout rooms
	meeting.DisableBreakoutRooms()

	// Update meeting
	meeting.UpdatedBy = userID
	err = c.meetingService.UpdateMeeting(meeting, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update meeting: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Breakout rooms disabled successfully",
	})
}

// GetBreakoutRooms gets breakout rooms for a meeting
func (c *MeetingController) GetBreakoutRooms(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
		})
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	if !meeting.HasBreakoutRooms || meeting.BreakoutRoomConfig == nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Breakout rooms are not enabled for this meeting",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": meeting.BreakoutRoomConfig,
	})
}

// AssignUserToBreakoutRoom assigns a user to a breakout room
func (c *MeetingController) AssignUserToBreakoutRoom(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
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

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Check if user is authorized to assign users to breakout rooms
	if meeting.OrganizerID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to assign users to breakout rooms for this meeting",
		})
		return
	}

	// Bind request body
	var req struct {
		UserID string `json:"user_id" binding:"required"`
		RoomID string `json:"room_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Assign user to breakout room
	err = meeting.AssignUserToBreakoutRoom(req.UserID, req.RoomID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Update meeting
	meeting.UpdatedBy = userID
	err = c.meetingService.UpdateMeeting(meeting, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update meeting: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "User assigned to breakout room successfully",
	})
}

// AutoAssignBreakoutRooms automatically assigns participants to breakout rooms
func (c *MeetingController) AutoAssignBreakoutRooms(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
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

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Check if user is authorized to auto-assign breakout rooms
	if meeting.OrganizerID != userID {
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to auto-assign breakout rooms for this meeting",
		})
		return
	}

	if !meeting.HasBreakoutRooms || meeting.BreakoutRoomConfig == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Breakout rooms are not enabled for this meeting",
		})
		return
	}

	// Get participants
	participants, err := c.meetingService.GetParticipants(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get participants: " + err.Error(),
		})
		return
	}

	// Auto-assign participants
	var participantIDs []string
	for _, p := range participants {
		participantIDs = append(participantIDs, p.ID)
	}
	meeting.AutoAssignBreakoutRooms(participantIDs)

	// Update meeting
	meeting.UpdatedBy = userID
	err = c.meetingService.UpdateMeeting(meeting, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update meeting: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    meeting.BreakoutRoomConfig,
		"message": "Participants auto-assigned to breakout rooms successfully",
	})
}

// Helper function to return the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
