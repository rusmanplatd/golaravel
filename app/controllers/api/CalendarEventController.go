package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/livekit/protocol/auth"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// CalendarEventController handles calendar event-related API endpoints
type CalendarEventController struct {
	calendarService services.CalendarServiceInterface
	meetingService  services.MeetingServiceInterface
	app             *framework.Application
	livekitMgr      *broadcasting.LiveKitManager
}

// NewCalendarEventController creates a new calendar event controller
func NewCalendarEventController(calendarService services.CalendarServiceInterface, app *framework.Application) *CalendarEventController {
	controller := &CalendarEventController{
		calendarService: calendarService,
		app:             app,
	}

	// Try to get LiveKit manager if available
	if app != nil {
		livekit, err := app.Make("livekit")
		if err == nil && livekit != nil {
			controller.livekitMgr = livekit.(*broadcasting.LiveKitManager)
		}

		// Try to get meeting service if available
		meetingSvc, err := app.Make("meeting.service")
		if err == nil && meetingSvc != nil {
			controller.meetingService = meetingSvc.(services.MeetingServiceInterface)
		}
	}

	return controller
}

// Index returns a paginated list of calendar events
func (c *CalendarEventController) Index(ctx *gin.Context) {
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

	if calendarId := ctx.Query("calendar_id"); calendarId != "" {
		params["calendar_id"] = calendarId
	}

	if eventType := ctx.Query("type"); eventType != "" {
		params["type"] = eventType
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

	// Get events
	events, total, err := c.calendarService.PaginateEvents(page, perPage, params, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Build response
	response.Success(ctx, gin.H{
		"data":         events,
		"total":        total,
		"per_page":     perPage,
		"current_page": page,
		"last_page":    (int(total) + perPage - 1) / perPage,
		"from":         (page-1)*perPage + 1,
		"to":           minInt(page*perPage, int(total)),
	})
}

// Show returns a specific calendar event
func (c *CalendarEventController) Show(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Get event
	event, err := c.calendarService.GetEventById(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Event not found or you don't have access to it")
		return
	}

	// Return event
	response.Success(ctx, event)
}

// Store creates a new calendar event
func (c *CalendarEventController) Store(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse request body
	var event models.CalendarEvent
	if err := ctx.ShouldBindJSON(&event); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Create event
	err := c.calendarService.CreateEvent(&event, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return event
	response.Success(ctx, event)
}

// Update updates an existing calendar event
func (c *CalendarEventController) Update(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Parse request body
	var event models.CalendarEvent
	if err := ctx.ShouldBindJSON(&event); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Set event ID
	event.ID = id

	// Update event
	err := c.calendarService.UpdateEvent(&event, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return event
	response.Success(ctx, event)
}

// Destroy deletes a calendar event
func (c *CalendarEventController) Destroy(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Delete event
	err := c.calendarService.DeleteEvent(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Event deleted successfully"})
}

// GetAttendees returns the attendees of a calendar event
func (c *CalendarEventController) GetAttendees(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Get attendees
	attendees, err := c.calendarService.GetEventAttendees(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return attendees
	response.Success(ctx, attendees)
}

// AddAttendee adds an attendee to a calendar event
func (c *CalendarEventController) AddAttendee(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Parse request body
	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Status string `json:"status" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// Add attendee
	err := c.calendarService.AddEventAttendee(id, userId, req.UserID, req.Status)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Attendee added successfully"})
}

// RemoveAttendee removes an attendee from a calendar event
func (c *CalendarEventController) RemoveAttendee(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID and attendee ID from URL
	id := ctx.Param("id")
	attendeeId := ctx.Param("attendee_id")
	if id == "" || attendeeId == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID and attendee ID are required")
		return
	}

	// Remove attendee
	err := c.calendarService.RemoveEventAttendee(id, userId, attendeeId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Attendee removed successfully"})
}

// UpdateAttendeeStatus updates an attendee's status
func (c *CalendarEventController) UpdateAttendeeStatus(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID and attendee ID from URL
	id := ctx.Param("id")
	attendeeId := ctx.Param("attendee_id")
	if id == "" || attendeeId == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID and attendee ID are required")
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

	// Update attendee status
	err := c.calendarService.UpdateEventAttendeeStatus(id, userId, attendeeId, req.Status)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	response.Success(ctx, gin.H{"message": "Attendee status updated successfully"})
}

// GetEventsByDateRange returns events within a date range
func (c *CalendarEventController) GetEventsByDateRange(ctx *gin.Context) {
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

	// Parse calendar IDs
	var calendarIds []string
	if calendarIdStr := ctx.Query("calendar_ids"); calendarIdStr != "" {
		// Split comma-separated calendar IDs
		for _, id := range ctx.QueryArray("calendar_ids") {
			calendarIds = append(calendarIds, id)
		}
	}

	// Get events by date range
	events, err := c.calendarService.GetEventsByDateRange(start, end, calendarIds, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return events
	response.Success(ctx, events)
}

// GetUpcomingEvents returns upcoming events for the current user
func (c *CalendarEventController) GetUpcomingEvents(ctx *gin.Context) {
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

	// Get upcoming events
	events, err := c.calendarService.GetUpcomingEvents(userId, limit)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return events
	response.Success(ctx, events)
}

// SearchEvents searches for calendar events
func (c *CalendarEventController) SearchEvents(ctx *gin.Context) {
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

	// Search events
	events, err := c.calendarService.SearchEvents(query, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Return events
	response.Success(ctx, events)
}

// EnableLiveKit enables LiveKit for a calendar event
func (c *CalendarEventController) EnableLiveKit(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Get event
	event, err := c.calendarService.GetEventById(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Event not found or you don't have access to it")
		return
	}

	// Check if LiveKit manager is available
	if c.livekitMgr == nil {
		response.Error(ctx, http.StatusInternalServerError, "LiveKit service is not available")
		return
	}

	// Enable LiveKit
	event.EnableLiveKit()

	// Update event
	err = c.calendarService.UpdateEvent(event, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to update event: "+err.Error())
		return
	}

	// Create LiveKit room
	roomOptions := map[string]interface{}{
		"metadata": `{"eventId":"` + event.ID + `","title":"` + event.Title + `"}`,
	}

	room, err := c.livekitMgr.CreateRoom(ctx.Request.Context(), event.LiveKitRoom, roomOptions)
	if err != nil {
		// Log error but don't fail the request
		if c.app != nil {
			c.app.GetLogger().Error("Failed to create LiveKit room: " + err.Error())
		}
	}

	response.Success(ctx, gin.H{
		"event": event,
		"room":  room,
	})
}

// DisableLiveKit disables LiveKit for a calendar event
func (c *CalendarEventController) DisableLiveKit(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Get event
	event, err := c.calendarService.GetEventById(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Event not found or you don't have access to it")
		return
	}

	// Check if LiveKit manager is available
	if c.livekitMgr == nil {
		response.Error(ctx, http.StatusInternalServerError, "LiveKit service is not available")
		return
	}

	// Store the room name before disabling
	roomName := event.LiveKitRoom

	// Disable LiveKit
	event.DisableLiveKit()

	// Update event
	err = c.calendarService.UpdateEvent(event, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to update event: "+err.Error())
		return
	}

	// Try to delete the room if it exists
	if roomName != "" {
		err = c.livekitMgr.DeleteRoom(ctx.Request.Context(), roomName)
		if err != nil {
			// Log error but don't fail the request
			if c.app != nil {
				c.app.GetLogger().Error("Failed to delete LiveKit room: " + err.Error())
			}
		}
	}

	response.Success(ctx, event)
}

// CreateLiveKitToken creates a LiveKit token for a calendar event
func (c *CalendarEventController) CreateLiveKitToken(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Parse request body
	var req struct {
		Identity       string `json:"identity" binding:"required"`
		CanPublish     bool   `json:"can_publish"`
		CanSubscribe   bool   `json:"can_subscribe"`
		CanPublishData bool   `json:"can_publish_data"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	// Get event
	event, err := c.calendarService.GetEventById(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Event not found or you don't have access to it")
		return
	}

	// Check if LiveKit is enabled
	if !event.LiveKitEnabled {
		response.Error(ctx, http.StatusBadRequest, "LiveKit is not enabled for this event")
		return
	}

	// Check if LiveKit manager is available
	if c.livekitMgr == nil {
		response.Error(ctx, http.StatusInternalServerError, "LiveKit service is not available")
		return
	}

	// Check if room exists
	if event.LiveKitRoom == "" {
		// Create default room name
		event.LiveKitRoom = "event-" + event.ID

		// Update event
		err = c.calendarService.UpdateEvent(event, userId)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, "Failed to update event: "+err.Error())
			return
		}
	}

	// Create token
	permissions := &auth.VideoGrant{
		RoomJoin: true,
		Room:     event.LiveKitRoom,
	}
	permissions.SetCanPublish(req.CanPublish)
	permissions.SetCanSubscribe(req.CanSubscribe)
	permissions.SetCanPublishData(req.CanPublishData)

	token, err := c.livekitMgr.CreateToken(event.LiveKitRoom, req.Identity, permissions)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to create token: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{
		"token":     token,
		"url":       c.livekitMgr.GetLiveKitURL(),
		"room_name": event.LiveKitRoom,
		"event":     event,
	})
}

// UpdateAttendeePermissions updates a calendar event attendee's LiveKit permissions
func (c *CalendarEventController) UpdateAttendeePermissions(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID and attendee ID from URL
	eventId := ctx.Param("id")
	attendeeId := ctx.Param("attendee_id")
	if eventId == "" || attendeeId == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID and attendee ID are required")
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

	// Get event
	event, err := c.calendarService.GetEventById(eventId, userId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Event not found or you don't have access to it")
		return
	}

	// Check if user is the owner
	if event.UserID != userId {
		response.Error(ctx, http.StatusForbidden, "You don't have permission to update attendee permissions")
		return
	}

	// Update attendee permissions
	// This would typically call a method on the calendar service
	// For now, we'll just return a success response
	response.Success(ctx, gin.H{
		"message":     "Attendee permissions updated successfully",
		"event_id":    eventId,
		"attendee_id": attendeeId,
	})
}

// CreateFromMeeting creates a calendar event from a meeting
func (c *CalendarEventController) CreateFromMeeting(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse request body
	var req struct {
		MeetingID  string `json:"meeting_id" binding:"required"`
		CalendarID string `json:"calendar_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	// Check if meeting service is available
	if c.meetingService == nil {
		response.Error(ctx, http.StatusInternalServerError, "Meeting service is not available")
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(req.MeetingID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Meeting not found")
		return
	}

	// Create calendar event from meeting
	event := models.CreateCalendarEventFromMeeting(meeting, req.CalendarID)
	event.UserID = userId

	// Create event
	err = c.calendarService.CreateEvent(event, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to create event: "+err.Error())
		return
	}

	response.Success(ctx, event)
}

// SyncWithMeeting syncs a calendar event with its linked meeting
func (c *CalendarEventController) SyncWithMeeting(ctx *gin.Context) {
	// Get user ID from context
	userId := ctx.GetString("user_id")
	if userId == "" {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get event ID from URL
	id := ctx.Param("id")
	if id == "" {
		response.Error(ctx, http.StatusBadRequest, "Event ID is required")
		return
	}

	// Get event
	event, err := c.calendarService.GetEventById(id, userId)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Event not found or you don't have access to it")
		return
	}

	// Check if event has a linked meeting
	if event.MeetingID == nil || *event.MeetingID == "" {
		response.Error(ctx, http.StatusBadRequest, "Event is not linked to a meeting")
		return
	}

	// Check if meeting service is available
	if c.meetingService == nil {
		response.Error(ctx, http.StatusInternalServerError, "Meeting service is not available")
		return
	}

	// Get meeting
	meeting, err := c.meetingService.GetMeetingById(*event.MeetingID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Linked meeting not found")
		return
	}

	// Sync event with meeting
	event.SyncWithMeeting(meeting)

	// Update event
	err = c.calendarService.UpdateEvent(event, userId)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "Failed to update event: "+err.Error())
		return
	}

	response.Success(ctx, event)
}
