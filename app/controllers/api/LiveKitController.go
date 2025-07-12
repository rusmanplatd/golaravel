package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/livekit/protocol/auth"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// LiveKitController handles LiveKit WebRTC API endpoints
type LiveKitController struct {
	app            *framework.Application
	livekitMgr     *broadcasting.LiveKitManager
	meetingService services.MeetingServiceInterface
}

// NewLiveKitController creates a new LiveKitController
func NewLiveKitController(app *framework.Application) *LiveKitController {
	livekit, err := app.Make("livekit")
	if err != nil {
		app.GetLogger().Error("Failed to get LiveKit manager: " + err.Error())
		panic(err) // In production, handle this properly
	}

	// Get meeting service if available
	var meetingService services.MeetingServiceInterface
	meetingSvc, err := app.Make("meeting.service")
	if err == nil && meetingSvc != nil {
		meetingService = meetingSvc.(services.MeetingServiceInterface)
	}

	return &LiveKitController{
		app:            app,
		livekitMgr:     livekit.(*broadcasting.LiveKitManager),
		meetingService: meetingService,
	}
}

// GetRooms returns all LiveKit rooms
func (c *LiveKitController) GetRooms(ctx *gin.Context) {
	rooms, err := c.livekitMgr.ListRooms(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list rooms: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"rooms": rooms,
	})
}

// CreateRoom creates a new LiveKit room
func (c *LiveKitController) CreateRoom(ctx *gin.Context) {
	var req struct {
		Name    string                 `json:"name" binding:"required"`
		Options map[string]interface{} `json:"options"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	room, err := c.livekitMgr.CreateRoom(ctx.Request.Context(), req.Name, req.Options)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create room: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"room": room,
	})
}

// DeleteRoom deletes a LiveKit room
func (c *LiveKitController) DeleteRoom(ctx *gin.Context) {
	roomName := ctx.Param("name")
	if roomName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Room name is required",
		})
		return
	}

	err := c.livekitMgr.DeleteRoom(ctx.Request.Context(), roomName)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete room: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Room deleted successfully",
	})
}

// GetParticipants returns all participants in a room
func (c *LiveKitController) GetParticipants(ctx *gin.Context) {
	roomName := ctx.Param("name")
	if roomName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Room name is required",
		})
		return
	}

	participants, err := c.livekitMgr.ListParticipants(ctx.Request.Context(), roomName)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list participants: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"participants": participants,
	})
}

// RemoveParticipant removes a participant from a room
func (c *LiveKitController) RemoveParticipant(ctx *gin.Context) {
	roomName := ctx.Param("roomName")
	identity := ctx.Param("identity")

	if roomName == "" || identity == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Room name and identity are required",
		})
		return
	}

	err := c.livekitMgr.RemoveParticipant(ctx.Request.Context(), roomName, identity)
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

// MuteTrack mutes or unmutes a participant's track
func (c *LiveKitController) MuteTrack(ctx *gin.Context) {
	var req struct {
		RoomName string `json:"room_name" binding:"required"`
		Identity string `json:"identity" binding:"required"`
		TrackSid string `json:"track_sid" binding:"required"`
		Muted    bool   `json:"muted"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	err := c.livekitMgr.MuteParticipantTrack(
		ctx.Request.Context(),
		req.RoomName,
		req.Identity,
		req.TrackSid,
		req.Muted,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to mute/unmute track: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Track updated successfully",
	})
}

// UpdateRoomMetadata updates a room's metadata
func (c *LiveKitController) UpdateRoomMetadata(ctx *gin.Context) {
	var req struct {
		RoomName string `json:"room_name" binding:"required"`
		Metadata string `json:"metadata" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	room, err := c.livekitMgr.UpdateRoomMetadata(ctx.Request.Context(), req.RoomName, req.Metadata)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update room metadata: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"room": room,
	})
}

// CreateToken creates a token for a participant to join a room
func (c *LiveKitController) CreateToken(ctx *gin.Context) {
	var req struct {
		RoomName       string `json:"room_name" binding:"required"`
		Identity       string `json:"identity" binding:"required"`
		CanPublish     bool   `json:"can_publish"`
		CanSubscribe   bool   `json:"can_subscribe"`
		CanPublishData bool   `json:"can_publish_data"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Create permissions
	permissions := &auth.VideoGrant{
		RoomJoin: true,
		Room:     req.RoomName,
	}
	permissions.SetCanPublish(req.CanPublish)
	permissions.SetCanSubscribe(req.CanSubscribe)
	permissions.SetCanPublishData(req.CanPublishData)

	token, err := c.livekitMgr.CreateToken(req.RoomName, req.Identity, permissions)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create token: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"token": token,
		"url":   c.livekitMgr.GetLiveKitURL(),
	})
}

// GetRoom returns details about a specific room
func (c *LiveKitController) GetRoom(ctx *gin.Context) {
	roomName := ctx.Param("name")
	if roomName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Room name is required",
		})
		return
	}

	// List all rooms and find the one we want
	rooms, err := c.livekitMgr.ListRooms(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list rooms: " + err.Error(),
		})
		return
	}

	var targetRoom interface{} = nil
	for _, room := range rooms {
		if room.Name == roomName {
			targetRoom = room
			break
		}
	}

	if targetRoom == nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Room not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"room": targetRoom,
	})
}

// ListParticipants returns all participants in a room
func (c *LiveKitController) ListParticipants(ctx *gin.Context) {
	roomName := ctx.Param("name")
	if roomName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Room name is required",
		})
		return
	}

	participants, err := c.livekitMgr.ListParticipants(ctx.Request.Context(), roomName)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list participants: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"participants": participants,
	})
}

// CreateRoomForMeeting creates a LiveKit room for a specific meeting
func (c *LiveKitController) CreateRoomForMeeting(ctx *gin.Context) {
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
			"error": "Meeting service not available",
		})
		return
	}

	// Get meeting details
	meeting, err := c.meetingService.GetMeetingById(meetingID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Create room name based on meeting ID
	roomName := fmt.Sprintf("meeting-%s", meetingID)

	// Set room options
	options := map[string]interface{}{
		"metadata": fmt.Sprintf(`{"meetingId":"%s","title":"%s"}`, meetingID, meeting.Title),
	}

	// Set max participants if provided
	if maxParticipants := ctx.Query("max_participants"); maxParticipants != "" {
		if max, err := strconv.Atoi(maxParticipants); err == nil {
			options["max_participants"] = max
		}
	}

	// Create the room
	room, err := c.livekitMgr.CreateRoom(ctx.Request.Context(), roomName, options)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create room: " + err.Error(),
		})
		return
	}

	// Update meeting with room information
	meeting.IsOnline = true
	meeting.MeetingURL = c.livekitMgr.GetLiveKitURL() + "/" + roomName
	meeting.Metadata["livekit_room"] = roomName

	// Save the updated meeting
	err = c.meetingService.UpdateMeeting(meeting, ctx.GetString("user_id"))
	if err != nil {
		// Log the error but don't fail the request
		c.app.GetLogger().Error("Failed to update meeting with LiveKit room info: " + err.Error())
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"room":    room,
		"meeting": meeting,
	})
}

// CreateTokenForMeeting creates a token for a user to join a meeting's LiveKit room
func (c *LiveKitController) CreateTokenForMeeting(ctx *gin.Context) {
	meetingID := ctx.Param("id")
	if meetingID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Meeting ID is required",
		})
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
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Check if meeting service is available
	if c.meetingService == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Meeting service not available",
		})
		return
	}

	// Get meeting details
	meeting, err := c.meetingService.GetMeetingById(meetingID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Meeting not found: " + err.Error(),
		})
		return
	}

	// Check if meeting has LiveKit room
	roomName, ok := meeting.Metadata["livekit_room"].(string)
	if !ok || roomName == "" {
		// If no room exists, create one with the default name
		roomName = fmt.Sprintf("meeting-%s", meetingID)
	}

	// Create permissions
	permissions := &auth.VideoGrant{
		RoomJoin: true,
		Room:     roomName,
	}
	permissions.SetCanPublish(req.CanPublish)
	permissions.SetCanSubscribe(req.CanSubscribe)
	permissions.SetCanPublishData(req.CanPublishData)

	// Create token
	token, err := c.livekitMgr.CreateToken(roomName, req.Identity, permissions)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create token: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"token":     token,
		"url":       c.livekitMgr.GetLiveKitURL(),
		"room_name": roomName,
		"meeting":   meeting,
	})
}
