package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// RecordingController handles recording API endpoints
type RecordingController struct {
	app              *framework.Application
	recordingService *broadcasting.RecordingService
	meetingService   services.MeetingServiceInterface
}

// NewRecordingController creates a new RecordingController
func NewRecordingController(app *framework.Application) *RecordingController {
	recordingSvc, err := app.Make("recording")
	if err != nil {
		app.GetLogger().Error("Failed to get Recording service: " + err.Error())
		panic(err) // In production, handle this properly
	}

	// Get meeting service if available
	var meetingService services.MeetingServiceInterface
	meetingSvc, err := app.Make("meeting.service")
	if err == nil && meetingSvc != nil {
		meetingService = meetingSvc.(services.MeetingServiceInterface)
	}

	return &RecordingController{
		app:              app,
		recordingService: recordingSvc.(*broadcasting.RecordingService),
		meetingService:   meetingService,
	}
}

// StartRecording starts recording a room
func (c *RecordingController) StartRecording(ctx *gin.Context) {
	var req struct {
		RoomName string                 `json:"room_name" binding:"required"`
		Options  map[string]interface{} `json:"options"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Convert options to RecordingOptions
	options := &broadcasting.RecordingOptions{}
	if req.Options != nil {
		if layout, ok := req.Options["layout"].(string); ok {
			options.Layout = layout
		}
		if audioOnly, ok := req.Options["audio_only"].(bool); ok {
			options.AudioOnly = audioOnly
		}
		if videoOnly, ok := req.Options["video_only"].(bool); ok {
			options.VideoOnly = videoOnly
		}
		if fileFormat, ok := req.Options["file_format"].(string); ok {
			options.FileFormat = fileFormat
		}
		if width, ok := req.Options["width"].(float64); ok {
			options.Width = int(width)
		}
		if height, ok := req.Options["height"].(float64); ok {
			options.Height = int(height)
		}
		if outputMode, ok := req.Options["output_mode"].(string); ok {
			options.OutputMode = outputMode
		}
		if metadata, ok := req.Options["metadata"].(map[string]string); ok {
			options.Metadata = metadata
		}
		if autoDelete, ok := req.Options["auto_delete"].(bool); ok {
			options.AutoDelete = autoDelete
		}
	}

	// Start recording
	recordingInfo, err := c.recordingService.StartRecording(ctx.Request.Context(), req.RoomName, options)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to start recording: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"recording": recordingInfo,
	})
}

// StopRecording stops recording a room
func (c *RecordingController) StopRecording(ctx *gin.Context) {
	var req struct {
		RoomName    string `json:"room_name" binding:"required"`
		RecordingID string `json:"recording_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Stop recording
	recordingInfo, err := c.recordingService.StopRecording(ctx.Request.Context(), req.RoomName, req.RecordingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to stop recording: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"recording": recordingInfo,
	})
}

// GetRecording gets information about a recording
func (c *RecordingController) GetRecording(ctx *gin.Context) {
	recordingID := ctx.Param("id")
	if recordingID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Recording ID is required",
		})
		return
	}

	// Get recording
	recordingInfo, err := c.recordingService.GetRecording(ctx.Request.Context(), recordingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get recording: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"recording": recordingInfo,
	})
}

// ListRecordings lists all recordings for a room
func (c *RecordingController) ListRecordings(ctx *gin.Context) {
	roomName := ctx.Query("room")
	if roomName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Room name is required",
		})
		return
	}

	// List recordings
	recordings, err := c.recordingService.ListRecordings(ctx.Request.Context(), roomName)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list recordings: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"recordings": recordings,
	})
}

// DeleteRecording deletes a recording
func (c *RecordingController) DeleteRecording(ctx *gin.Context) {
	recordingID := ctx.Param("id")
	if recordingID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Recording ID is required",
		})
		return
	}

	// Delete recording
	err := c.recordingService.DeleteRecording(ctx.Request.Context(), recordingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete recording: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Recording deleted successfully",
	})
}

// GenerateTranscript generates a transcript for a recording
func (c *RecordingController) GenerateTranscript(ctx *gin.Context) {
	recordingID := ctx.Param("id")
	if recordingID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Recording ID is required",
		})
		return
	}

	// Generate transcript
	transcriptURL, err := c.recordingService.GenerateTranscript(ctx.Request.Context(), recordingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate transcript: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"transcript_url": transcriptURL,
	})
}

// GetRecordingStats gets statistics for a recording
func (c *RecordingController) GetRecordingStats(ctx *gin.Context) {
	recordingID := ctx.Param("id")
	if recordingID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Recording ID is required",
		})
		return
	}

	// Get recording stats
	stats, err := c.recordingService.GetRecordingStats(ctx.Request.Context(), recordingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get recording stats: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"stats": stats,
	})
}

// StartMeetingRecording starts recording a meeting
func (c *RecordingController) StartMeetingRecording(ctx *gin.Context) {
	meetingID := ctx.Param("id")
	if meetingID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
		})
		return
	}

	// Check if meeting service is available
	if c.meetingService == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Meeting service is not available",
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
	meeting, err := c.meetingService.GetMeetingById(meetingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get meeting: " + err.Error(),
		})
		return
	}

	// Check if meeting has LiveKit room
	if !meeting.LiveKitEnabled || meeting.LiveKitRoom == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting does not have LiveKit enabled",
		})
		return
	}

	var req struct {
		Options map[string]interface{} `json:"options"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		// Continue with default options
	}

	// Convert options to RecordingOptions
	options := &broadcasting.RecordingOptions{}
	if req.Options != nil {
		if layout, ok := req.Options["layout"].(string); ok {
			options.Layout = layout
		}
		if audioOnly, ok := req.Options["audio_only"].(bool); ok {
			options.AudioOnly = audioOnly
		}
		if videoOnly, ok := req.Options["video_only"].(bool); ok {
			options.VideoOnly = videoOnly
		}
		// ... other options
	}

	// Start recording
	recordingInfo, err := c.recordingService.StartRecording(ctx.Request.Context(), meeting.LiveKitRoom, options)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to start recording: " + err.Error(),
		})
		return
	}

	// Update meeting with recording info
	meeting.EnableRecording()
	meeting.StartRecording()
	meeting.SetRecordingURL(recordingInfo.URL)

	// Save meeting
	if err := c.meetingService.UpdateMeeting(meeting, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update meeting: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"recording": recordingInfo,
		"meeting":   meeting,
	})
}

// StopMeetingRecording stops recording a meeting
func (c *RecordingController) StopMeetingRecording(ctx *gin.Context) {
	meetingID := ctx.Param("id")
	if meetingID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
		})
		return
	}

	var req struct {
		RecordingID string `json:"recording_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Check if meeting service is available
	if c.meetingService == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Meeting service is not available",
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
	meeting, err := c.meetingService.GetMeetingById(meetingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get meeting: " + err.Error(),
		})
		return
	}

	// Check if meeting has LiveKit room
	if !meeting.LiveKitEnabled || meeting.LiveKitRoom == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting does not have LiveKit enabled",
		})
		return
	}

	// Stop recording
	recordingInfo, err := c.recordingService.StopRecording(ctx.Request.Context(), meeting.LiveKitRoom, req.RecordingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to stop recording: " + err.Error(),
		})
		return
	}

	// Update meeting with recording info
	meeting.EndRecording()
	if recordingInfo.URL != "" {
		meeting.SetRecordingURL(recordingInfo.URL)
	}

	// Save meeting
	if err := c.meetingService.UpdateMeeting(meeting, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update meeting: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"recording": recordingInfo,
		"meeting":   meeting,
	})
}
