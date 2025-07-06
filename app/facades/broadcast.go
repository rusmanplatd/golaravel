package facades

import (
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/facades"
)

// BroadcastFacade provides static access to broadcasting services
type BroadcastFacade struct {
	*facades.FacadeRoot
}

// NewBroadcastFacade creates a new Broadcast facade
func NewBroadcastFacade() *BroadcastFacade {
	return &BroadcastFacade{
		FacadeRoot: facades.NewFacadeRoot("broadcasting.manager"),
	}
}

// GetFacadeAccessor returns the service container binding key
func (f *BroadcastFacade) GetFacadeAccessor() string {
	return "broadcasting.manager"
}

// Global Broadcast facade instance
var Broadcast = NewBroadcastFacade()

// Broadcast sends an event to channels
func BroadcastEvent(event broadcasting.BroadcastEvent) error {
	instance, err := Broadcast.GetInstance()
	if err != nil {
		return err
	}

	broadcaster := instance.(broadcasting.Broadcaster)
	return broadcaster.Broadcast(event)
}

// BroadcastToChannel sends an event to a specific channel
func BroadcastToChannel(channel string, event broadcasting.BroadcastEvent) error {
	instance, err := Broadcast.GetInstance()
	if err != nil {
		return err
	}

	broadcaster := instance.(broadcasting.Broadcaster)
	return broadcaster.BroadcastToChannel(channel, event)
}

// BroadcastToUser sends an event to a specific user
func BroadcastToUser(userID string, event broadcasting.BroadcastEvent) error {
	instance, err := Broadcast.GetInstance()
	if err != nil {
		return err
	}

	broadcaster := instance.(broadcasting.Broadcaster)
	return broadcaster.BroadcastToUser(userID, event)
}

// Subscribe subscribes a connection to channels
func Subscribe(conn broadcasting.Connection, channels []string) error {
	instance, err := Broadcast.GetInstance()
	if err != nil {
		return err
	}

	broadcaster := instance.(broadcasting.Broadcaster)
	return broadcaster.Subscribe(conn, channels)
}

// Unsubscribe unsubscribes a connection from channels
func Unsubscribe(conn broadcasting.Connection, channels []string) error {
	instance, err := Broadcast.GetInstance()
	if err != nil {
		return err
	}

	broadcaster := instance.(broadcasting.Broadcaster)
	return broadcaster.Unsubscribe(conn, channels)
}

// GetConnections returns all active connections
func GetConnections() []broadcasting.Connection {
	instance, err := Broadcast.GetInstance()
	if err != nil {
		return []broadcasting.Connection{}
	}

	broadcaster := instance.(broadcasting.Broadcaster)
	return broadcaster.GetConnections()
}

// GetChannelConnections returns connections for a specific channel
func GetChannelConnections(channel string) []broadcasting.Connection {
	instance, err := Broadcast.GetInstance()
	if err != nil {
		return []broadcasting.Connection{}
	}

	broadcaster := instance.(broadcasting.Broadcaster)
	return broadcaster.GetChannelConnections(channel)
}
