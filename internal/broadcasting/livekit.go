package broadcasting

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/livekit/protocol/auth"
	livekit "github.com/livekit/protocol/livekit"
	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// LiveKitManager handles LiveKit WebRTC functionality
type LiveKitManager struct {
	apiKey      string
	apiSecret   string
	livekitURL  string
	roomClient  *lksdk.RoomServiceClient
	logger      logger.Logger
	tokenExpiry time.Duration
}

// NewLiveKitManager creates a new LiveKit manager
func NewLiveKitManager(apiKey, apiSecret, livekitURL string, logger logger.Logger) *LiveKitManager {
	roomClient := lksdk.NewRoomServiceClient(livekitURL, apiKey, apiSecret)

	return &LiveKitManager{
		apiKey:      apiKey,
		apiSecret:   apiSecret,
		livekitURL:  livekitURL,
		roomClient:  roomClient,
		logger:      logger,
		tokenExpiry: 24 * time.Hour, // Default token expiry
	}
}

// CreateRoom creates a new LiveKit room
func (lkm *LiveKitManager) CreateRoom(ctx context.Context, roomName string, options map[string]interface{}) (*livekit.Room, error) {
	req := &livekit.CreateRoomRequest{
		Name: roomName,
	}

	// Apply options if provided
	if options != nil {
		if emptyTimeout, ok := options["empty_timeout"]; ok {
			if timeout, ok := emptyTimeout.(int); ok {
				req.EmptyTimeout = uint32(timeout)
			}
		}

		if maxParticipants, ok := options["max_participants"]; ok {
			if max, ok := maxParticipants.(int); ok {
				req.MaxParticipants = uint32(max)
			}
		}

		if metadata, ok := options["metadata"]; ok {
			if meta, ok := metadata.(string); ok {
				req.Metadata = meta
			}
		}
	}

	room, err := lkm.roomClient.CreateRoom(ctx, req)
	if err != nil {
		lkm.logger.Error("Failed to create LiveKit room",
			logger.String("room_name", roomName),
			logger.ErrorField(err))
		return nil, fmt.Errorf("failed to create LiveKit room: %w", err)
	}

	return room, nil
}

// DeleteRoom deletes a LiveKit room
func (lkm *LiveKitManager) DeleteRoom(ctx context.Context, roomName string) error {
	req := &livekit.DeleteRoomRequest{
		Room: roomName,
	}

	_, err := lkm.roomClient.DeleteRoom(ctx, req)
	if err != nil {
		lkm.logger.Error("Failed to delete LiveKit room",
			logger.String("room_name", roomName),
			logger.ErrorField(err))
		return fmt.Errorf("failed to delete LiveKit room: %w", err)
	}

	return nil
}

// ListRooms lists all LiveKit rooms
func (lkm *LiveKitManager) ListRooms(ctx context.Context) ([]*livekit.Room, error) {
	req := &livekit.ListRoomsRequest{}

	resp, err := lkm.roomClient.ListRooms(ctx, req)
	if err != nil {
		lkm.logger.Error("Failed to list LiveKit rooms", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to list LiveKit rooms: %w", err)
	}

	return resp.Rooms, nil
}

// ListParticipants lists participants in a room
func (lkm *LiveKitManager) ListParticipants(ctx context.Context, roomName string) ([]*livekit.ParticipantInfo, error) {
	req := &livekit.ListParticipantsRequest{
		Room: roomName,
	}

	resp, err := lkm.roomClient.ListParticipants(ctx, req)
	if err != nil {
		lkm.logger.Error("Failed to list participants",
			logger.String("room_name", roomName),
			logger.ErrorField(err))
		return nil, fmt.Errorf("failed to list participants: %w", err)
	}

	return resp.Participants, nil
}

// RemoveParticipant removes a participant from a room
func (lkm *LiveKitManager) RemoveParticipant(ctx context.Context, roomName, identity string) error {
	req := &livekit.RoomParticipantIdentity{
		Room:     roomName,
		Identity: identity,
	}

	_, err := lkm.roomClient.RemoveParticipant(ctx, req)
	if err != nil {
		lkm.logger.Error("Failed to remove participant",
			logger.String("room_name", roomName),
			logger.String("identity", identity),
			logger.ErrorField(err))
		return fmt.Errorf("failed to remove participant: %w", err)
	}

	return nil
}

// MuteParticipantTrack mutes or unmutes a participant's track
func (lkm *LiveKitManager) MuteParticipantTrack(ctx context.Context, roomName, identity, trackSid string, muted bool) error {
	req := &livekit.MuteRoomTrackRequest{
		Room:     roomName,
		Identity: identity,
		TrackSid: trackSid,
		Muted:    muted,
	}

	_, err := lkm.roomClient.MutePublishedTrack(ctx, req)
	if err != nil {
		lkm.logger.Error("Failed to mute/unmute track",
			logger.String("room_name", roomName),
			logger.String("identity", identity),
			logger.String("track_sid", trackSid),
			logger.Bool("muted", muted),
			logger.ErrorField(err))
		return fmt.Errorf("failed to mute/unmute track: %w", err)
	}

	return nil
}

// UpdateRoomMetadata updates a room's metadata
func (lkm *LiveKitManager) UpdateRoomMetadata(ctx context.Context, roomName, metadata string) (*livekit.Room, error) {
	req := &livekit.UpdateRoomMetadataRequest{
		Room:     roomName,
		Metadata: metadata,
	}

	room, err := lkm.roomClient.UpdateRoomMetadata(ctx, req)
	if err != nil {
		lkm.logger.Error("Failed to update room metadata",
			logger.String("room_name", roomName),
			logger.ErrorField(err))
		return nil, fmt.Errorf("failed to update room metadata: %w", err)
	}

	return room, nil
}

// SendData sends data to participants in a room
func (lkm *LiveKitManager) SendData(ctx context.Context, roomName string, data []byte, kind livekit.DataPacket_Kind, destinationIdentities []string) error {
	req := &livekit.SendDataRequest{
		Room:                  roomName,
		Data:                  data,
		Kind:                  kind,
		DestinationIdentities: destinationIdentities,
	}

	_, err := lkm.roomClient.SendData(ctx, req)
	if err != nil {
		lkm.logger.Error("Failed to send data",
			logger.String("room_name", roomName),
			logger.ErrorField(err))
		return fmt.Errorf("failed to send data: %w", err)
	}

	return nil
}

// CreateToken creates a token for a participant to join a room
func (lkm *LiveKitManager) CreateToken(roomName, identity string, permissions *auth.VideoGrant) (string, error) {
	if roomName == "" || identity == "" {
		return "", errors.New("room name and identity are required")
	}

	// Create a new token
	at := auth.NewAccessToken(lkm.apiKey, lkm.apiSecret)

	// If no permissions provided, create default permissions
	if permissions == nil {
		permissions = &auth.VideoGrant{
			RoomJoin: true,
			Room:     roomName,
		}
	}

	// Set token details
	at.SetIdentity(identity).
		SetValidFor(lkm.tokenExpiry).
		SetVideoGrant(permissions)

	// Generate JWT token
	token, err := at.ToJWT()
	if err != nil {
		lkm.logger.Error("Failed to create token",
			logger.String("room_name", roomName),
			logger.String("identity", identity),
			logger.ErrorField(err))
		return "", fmt.Errorf("failed to create token: %w", err)
	}

	return token, nil
}

// SetTokenExpiry sets the token expiry duration
func (lkm *LiveKitManager) SetTokenExpiry(expiry time.Duration) {
	lkm.tokenExpiry = expiry
}

// GetLiveKitURL returns the LiveKit server URL
func (lkm *LiveKitManager) GetLiveKitURL() string {
	return lkm.livekitURL
}
