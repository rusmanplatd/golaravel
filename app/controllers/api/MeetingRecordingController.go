package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// MeetingRecordingController handles API endpoints for meeting recordings
type MeetingRecordingController struct {
	recordingService *services.MeetingRecordingService
}

// NewMeetingRecordingController creates a new meeting recording controller
func NewMeetingRecordingController(db *database.Database) *MeetingRecordingController {
	return &MeetingRecordingController{
		recordingService: services.NewMeetingRecordingService(db),
	}
}

// GetMeetingRecordings gets all recordings for a meeting
// @Summary Get all recordings for a meeting
// @Description Get all recordings for a specific meeting
// @Tags Meetings,Recordings
// @Accept json
// @Produce json
// @Param meeting_id path string true "Meeting ID"
// @Success 200 {array} models.MeetingRecording
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /api/v1/meetings/{meeting_id}/recordings [get]
func (c *MeetingRecordingController) GetMeetingRecordings(ctx *gin.Context) {
	meetingID := ctx.Param("meeting_id")
	if meetingID == "" {
		helpers.BadRequest(ctx, "Missing meeting ID")
		return
	}

	recordings, err := c.recordingService.GetMeetingRecordings(meetingID)
	if err != nil {
		helpers.InternalServerError(ctx, err.Error())
		return
	}

	helpers.SuccessWithMessage(ctx, "Recordings retrieved successfully", recordings)
}

// GetRecording gets a recording by ID
// @Summary Get a recording by ID
// @Description Get a specific recording by ID
// @Tags Recordings
// @Accept json
// @Produce json
// @Param id path string true "Recording ID"
// @Success 200 {object} models.MeetingRecording
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /api/v1/recordings/{id} [get]
func (c *MeetingRecordingController) GetRecording(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		helpers.BadRequest(ctx, "Missing recording ID")
		return
	}

	recording, err := c.recordingService.GetRecording(id)
	if err != nil {
		helpers.NotFound(ctx, "Recording not found")
		return
	}

	helpers.SuccessWithMessage(ctx, "Recording retrieved successfully", recording)
}

// StartRecording starts a new recording for a meeting
// @Summary Start a new recording
// @Description Start a new recording for a meeting
// @Tags Meetings,Recordings
// @Accept json
// @Produce json
// @Param meeting_id path string true "Meeting ID"
// @Param recording body StartRecordingRequest true "Recording details"
// @Success 201 {object} models.MeetingRecording
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /api/v1/meetings/{meeting_id}/recordings [post]
func (c *MeetingRecordingController) StartRecording(ctx *gin.Context) {
	meetingID := ctx.Param("meeting_id")
	if meetingID == "" {
		helpers.BadRequest(ctx, "Missing meeting ID")
		return
	}

	// Get user ID from context
	userID, exists := ctx.Get("user_id")
	if !exists {
		helpers.Unauthorized(ctx, "User not authenticated")
		return
	}

	var req StartRecordingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request: "+err.Error())
		return
	}

	recording, err := c.recordingService.StartRecording(meetingID, req.Title, req.Description, userID.(string))
	if err != nil {
		helpers.InternalServerError(ctx, err.Error())
		return
	}

	helpers.CreatedWithMessage(ctx, "Recording started successfully", recording)
}

// StopRecording stops an active recording
// @Summary Stop a recording
// @Description Stop an active recording
// @Tags Recordings
// @Accept json
// @Produce json
// @Param id path string true "Recording ID"
// @Success 200 {object} models.MeetingRecording
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /api/v1/recordings/{id}/stop [post]
func (c *MeetingRecordingController) StopRecording(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		helpers.BadRequest(ctx, "Missing recording ID")
		return
	}

	// Get user ID from context
	userID, exists := ctx.Get("user_id")
	if !exists {
		helpers.Unauthorized(ctx, "User not authenticated")
		return
	}

	recording, err := c.recordingService.StopRecording(id, userID.(string))
	if err != nil {
		helpers.InternalServerError(ctx, err.Error())
		return
	}

	helpers.SuccessWithMessage(ctx, "Recording stopped successfully", recording)
}

// DeleteRecording deletes a recording
// @Summary Delete a recording
// @Description Delete a recording
// @Tags Recordings
// @Accept json
// @Produce json
// @Param id path string true "Recording ID"
// @Success 200 {object} helpers.SuccessResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /api/v1/recordings/{id} [delete]
func (c *MeetingRecordingController) DeleteRecording(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		helpers.BadRequest(ctx, "Missing recording ID")
		return
	}

	// Get user ID from context
	userID, exists := ctx.Get("user_id")
	if !exists {
		helpers.Unauthorized(ctx, "User not authenticated")
		return
	}

	err := c.recordingService.DeleteRecording(id, userID.(string))
	if err != nil {
		helpers.InternalServerError(ctx, err.Error())
		return
	}

	helpers.SuccessWithMessage(ctx, "Recording deleted successfully", nil)
}

// UpdateRecordingAccess updates the access settings for a recording
// @Summary Update recording access settings
// @Description Update the access settings for a recording
// @Tags Recordings
// @Accept json
// @Produce json
// @Param id path string true "Recording ID"
// @Param settings body UpdateAccessRequest true "Access settings"
// @Success 200 {object} helpers.SuccessResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 404 {object} helpers.ErrorResponse
// @Router /api/v1/recordings/{id}/access [put]
func (c *MeetingRecordingController) UpdateRecordingAccess(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		helpers.BadRequest(ctx, "Missing recording ID")
		return
	}

	// Get user ID from context
	userID, exists := ctx.Get("user_id")
	if !exists {
		helpers.Unauthorized(ctx, "User not authenticated")
		return
	}

	var req UpdateAccessRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request: "+err.Error())
		return
	}

	var err error
	if req.IsPublic {
		err = c.recordingService.MakeRecordingPublic(id, userID.(string))
	} else {
		err = c.recordingService.MakeRecordingPrivate(id, userID.(string))

		if err == nil && req.AccessCode != "" {
			err = c.recordingService.SetRecordingAccessCode(id, req.AccessCode, userID.(string))
		}
	}

	if err != nil {
		helpers.InternalServerError(ctx, err.Error())
		return
	}

	helpers.SuccessWithMessage(ctx, "Recording access settings updated successfully", nil)
}

// GetRecentRecordings gets recent recordings
// @Summary Get recent recordings
// @Description Get recent recordings with optional limit
// @Tags Recordings
// @Accept json
// @Produce json
// @Param limit query int false "Limit (default 10)"
// @Success 200 {array} models.MeetingRecording
// @Failure 400 {object} helpers.ErrorResponse
// @Router /api/v1/recordings/recent [get]
func (c *MeetingRecordingController) GetRecentRecordings(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}

	recordings, err := c.recordingService.GetRecentRecordings(limit)
	if err != nil {
		helpers.InternalServerError(ctx, err.Error())
		return
	}

	helpers.SuccessWithMessage(ctx, "Recent recordings retrieved successfully", recordings)
}

// StartRecordingRequest represents the request body for starting a recording
type StartRecordingRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

// UpdateAccessRequest represents the request body for updating recording access
type UpdateAccessRequest struct {
	IsPublic   bool   `json:"is_public"`
	AccessCode string `json:"access_code,omitempty"`
}
