package notifications

import (
	"context"

	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// ConditionalNotification interface for notifications that can be conditionally sent
type ConditionalNotification interface {
	channels.Notification
	ShouldSend(recipient channels.Recipient, channel string) bool
}

// ChannelConditionalNotification interface for notifications with channel-specific conditions
type ChannelConditionalNotification interface {
	channels.Notification
	ShouldSendVia(channel string, recipient channels.Recipient) bool
}

// BaseConditionalNotification extends BaseNotification with conditional sending
type BaseConditionalNotification struct {
	*BaseNotification
	conditions      map[string]func(channels.Recipient, string) bool
	globalCondition func(channels.Recipient, string) bool
}

// NewBaseConditionalNotification creates a new conditional notification
func NewBaseConditionalNotification(base *BaseNotification) *BaseConditionalNotification {
	return &BaseConditionalNotification{
		BaseNotification: base,
		conditions:       make(map[string]func(channels.Recipient, string) bool),
	}
}

// When adds a global condition for sending the notification
func (n *BaseConditionalNotification) When(condition func(channels.Recipient, string) bool) *BaseConditionalNotification {
	n.globalCondition = condition
	return n
}

// WhenChannel adds a channel-specific condition
func (n *BaseConditionalNotification) WhenChannel(channel string, condition func(channels.Recipient, string) bool) *BaseConditionalNotification {
	n.conditions[channel] = condition
	return n
}

// Unless adds a global condition that prevents sending
func (n *BaseConditionalNotification) Unless(condition func(channels.Recipient, string) bool) *BaseConditionalNotification {
	n.globalCondition = func(recipient channels.Recipient, channel string) bool {
		return !condition(recipient, channel)
	}
	return n
}

// UnlessChannel adds a channel-specific condition that prevents sending
func (n *BaseConditionalNotification) UnlessChannel(channel string, condition func(channels.Recipient, string) bool) *BaseConditionalNotification {
	n.conditions[channel] = func(recipient channels.Recipient, ch string) bool {
		return !condition(recipient, ch)
	}
	return n
}

// ShouldSend determines if the notification should be sent
func (n *BaseConditionalNotification) ShouldSend(recipient channels.Recipient, channel string) bool {
	// Check global condition first
	if n.globalCondition != nil && !n.globalCondition(recipient, channel) {
		return false
	}

	// Check channel-specific condition
	if condition, exists := n.conditions[channel]; exists {
		return condition(recipient, channel)
	}

	// Default to true if no conditions are set
	return true
}

// ConditionalNotificationBuilder helps build conditional notifications
type ConditionalNotificationBuilder struct {
	notification *BaseConditionalNotification
}

// NewConditionalNotificationBuilder creates a new conditional notification builder
func NewConditionalNotificationBuilder(base *BaseNotification) *ConditionalNotificationBuilder {
	return &ConditionalNotificationBuilder{
		notification: NewBaseConditionalNotification(base),
	}
}

// When adds a global condition
func (b *ConditionalNotificationBuilder) When(condition func(channels.Recipient, string) bool) *ConditionalNotificationBuilder {
	b.notification.When(condition)
	return b
}

// Unless adds a global negative condition
func (b *ConditionalNotificationBuilder) Unless(condition func(channels.Recipient, string) bool) *ConditionalNotificationBuilder {
	b.notification.Unless(condition)
	return b
}

// WhenChannel adds a channel-specific condition
func (b *ConditionalNotificationBuilder) WhenChannel(channel string, condition func(channels.Recipient, string) bool) *ConditionalNotificationBuilder {
	b.notification.WhenChannel(channel, condition)
	return b
}

// UnlessChannel adds a channel-specific negative condition
func (b *ConditionalNotificationBuilder) UnlessChannel(channel string, condition func(channels.Recipient, string) bool) *ConditionalNotificationBuilder {
	b.notification.UnlessChannel(channel, condition)
	return b
}

// Build returns the conditional notification
func (b *ConditionalNotificationBuilder) Build() *BaseConditionalNotification {
	return b.notification
}

// Common conditional functions

// OnlyIfUserActive returns a condition that only sends if user is active
func OnlyIfUserActive() func(channels.Recipient, string) bool {
	return func(recipient channels.Recipient, channel string) bool {
		preferences := recipient.GetPreferences()
		if active, exists := preferences["active"]; exists {
			if activeBool, ok := active.(bool); ok {
				return activeBool
			}
		}
		return true // Default to active if not specified
	}
}

// OnlyIfChannelEnabled returns a condition that only sends if channel is enabled
func OnlyIfChannelEnabled() func(channels.Recipient, string) bool {
	return func(recipient channels.Recipient, channel string) bool {
		return recipient.IsChannelEnabled(channel)
	}
}

// OnlyIfNotInQuietHours returns a condition that only sends if not in quiet hours
func OnlyIfNotInQuietHours() func(channels.Recipient, string) bool {
	return func(recipient channels.Recipient, channel string) bool {
		return !recipient.IsInQuietHours()
	}
}

// OnlyIfPreferenceEnabled returns a condition based on a specific preference
func OnlyIfPreferenceEnabled(preferenceKey string) func(channels.Recipient, string) bool {
	return func(recipient channels.Recipient, channel string) bool {
		preferences := recipient.GetPreferences()
		if pref, exists := preferences[preferenceKey]; exists {
			if prefBool, ok := pref.(bool); ok {
				return prefBool
			}
		}
		return false
	}
}

// OnlyForChannels returns a condition that only sends for specific channels
func OnlyForChannels(allowedChannels ...string) func(channels.Recipient, string) bool {
	return func(recipient channels.Recipient, channel string) bool {
		for _, allowed := range allowedChannels {
			if channel == allowed {
				return true
			}
		}
		return false
	}
}

// ExceptForChannels returns a condition that sends for all channels except specified ones
func ExceptForChannels(excludedChannels ...string) func(channels.Recipient, string) bool {
	return func(recipient channels.Recipient, channel string) bool {
		for _, excluded := range excludedChannels {
			if channel == excluded {
				return false
			}
		}
		return true
	}
}

// OnlyIfHasRoute returns a condition that only sends if recipient has a route for the channel
func OnlyIfHasRoute() func(channels.Recipient, string) bool {
	return func(recipient channels.Recipient, channel string) bool {
		route := recipient.GetRouteFor(channel)
		return route != ""
	}
}

// ConditionalNotificationManager extends NotificationManager with conditional support
type ConditionalNotificationManager struct {
	*NotificationManager
}

// NewConditionalNotificationManager creates a new conditional notification manager
func NewConditionalNotificationManager(manager *NotificationManager) *ConditionalNotificationManager {
	return &ConditionalNotificationManager{
		NotificationManager: manager,
	}
}

// Send sends a notification with conditional checks
func (m *ConditionalNotificationManager) Send(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	// Check if notification is conditional
	if conditional, ok := notification.(ConditionalNotification); ok {
		// Get channels to send through
		channelNames := m.getNotificationChannels(notification)

		// Filter channels based on conditions
		var validChannels []string
		for _, channel := range channelNames {
			if conditional.ShouldSend(recipient, channel) {
				validChannels = append(validChannels, channel)
			}
		}

		if len(validChannels) == 0 {
			// No channels passed the conditions, skip sending
			return nil
		}

		// Send through valid channels only
		return m.NotificationManager.SendVia(ctx, notification, recipient, validChannels)
	}

	// Not conditional, send normally
	return m.NotificationManager.Send(ctx, notification, recipient)
}

// SendVia sends a notification via specific channels with conditional checks
func (m *ConditionalNotificationManager) SendVia(ctx context.Context, notification channels.Notification, recipient channels.Recipient, channelNames []string) error {
	// Check if notification is conditional
	if conditional, ok := notification.(ConditionalNotification); ok {
		// Filter channels based on conditions
		var validChannels []string
		for _, channel := range channelNames {
			if conditional.ShouldSend(recipient, channel) {
				validChannels = append(validChannels, channel)
			}
		}

		if len(validChannels) == 0 {
			// No channels passed the conditions, skip sending
			return nil
		}

		// Send through valid channels only
		return m.NotificationManager.SendVia(ctx, notification, recipient, validChannels)
	}

	// Not conditional, send normally
	return m.NotificationManager.SendVia(ctx, notification, recipient, channelNames)
}

// Example conditional notifications

// WelcomeNotification that only sends to active users
type WelcomeNotification struct {
	*BaseConditionalNotification
	UserName string
}

// NewWelcomeNotification creates a welcome notification that only sends to active users
func NewWelcomeNotification(userName string) *WelcomeNotification {
	base := NewBaseNotification(
		generateNotificationID(),
		"welcome",
		"Welcome!",
		"Welcome to our platform!",
		map[string]interface{}{"user_name": userName},
		[]string{"mail", "database"},
		0,
		false,
		0,
	)

	conditional := NewBaseConditionalNotification(base)
	conditional.When(OnlyIfUserActive())
	conditional.WhenChannel("mail", OnlyIfNotInQuietHours())

	return &WelcomeNotification{
		BaseConditionalNotification: conditional,
		UserName:                    userName,
	}
}

// PromotionalNotification that respects marketing preferences
type PromotionalNotification struct {
	*BaseConditionalNotification
	OfferDetails string
}

// NewPromotionalNotification creates a promotional notification with preference checks
func NewPromotionalNotification(offerDetails string) *PromotionalNotification {
	base := NewBaseNotification(
		generateNotificationID(),
		"promotional",
		"Special Offer",
		offerDetails,
		map[string]interface{}{"offer": offerDetails},
		[]string{"mail", "push"},
		0,
		false,
		0,
	)

	conditional := NewBaseConditionalNotification(base)
	conditional.When(OnlyIfPreferenceEnabled("marketing_emails"))
	conditional.WhenChannel("push", OnlyIfPreferenceEnabled("promotional_push"))
	conditional.Unless(func(recipient channels.Recipient, channel string) bool {
		// Don't send if user has opted out of all marketing
		preferences := recipient.GetPreferences()
		if optOut, exists := preferences["marketing_opt_out"]; exists {
			if optOutBool, ok := optOut.(bool); ok {
				return optOutBool
			}
		}
		return false
	})

	return &PromotionalNotification{
		BaseConditionalNotification: conditional,
		OfferDetails:                offerDetails,
	}
}
