# GoLaravel Real-Time Features Documentation

## Overview

The GoLaravel framework now includes a comprehensive real-time event system with broadcasting capabilities, inspired by Laravel's event broadcasting and Laravel Echo. This system provides WebSocket connections, presence channels, real-time notifications, and a complete client-side JavaScript library.

## Features Implemented

### 1. Event System (`internal/events/`)

- **Event Dispatcher**: Core event dispatching with support for synchronous and queued listeners
- **Broadcasting Integration**: Automatic broadcasting of events that implement `ShouldBroadcast`
- **Queue Integration**: Asynchronous event processing with configurable delays and retries
- **Event Listeners**: Support for both immediate and queued event listeners
- **Wildcard Listeners**: Pattern-based event listening (e.g., `user.*`)

#### Basic Usage

```go
// Create an event
event := events.NewBaseBroadcastEvent(
    "user.created",
    []string{"users", "admin"},
    map[string]interface{}{
        "id": "user-123",
        "name": "John Doe",
        "email": "john@example.com",
    },
)

// Dispatch the event
dispatcher.Dispatch(event)
```

### 2. Broadcasting System (`internal/broadcasting/`)

- **Broadcast Manager**: Central hub for managing WebSocket connections and channels
- **Channel Management**: Support for public, private, and presence channels
- **Connection Management**: Thread-safe connection tracking with automatic cleanup
- **Presence Channels**: Real-time user presence tracking with join/leave events
- **WebSocket Handler**: Complete WebSocket connection handling with authentication

#### Channel Types

1. **Public Channels**: Open to all connections
   ```go
   broadcaster.BroadcastToChannel("public-updates", event)
   ```

2. **Private Channels**: Require authentication
   ```go
   broadcaster.BroadcastToChannel("private-user-123", event)
   ```

3. **Presence Channels**: Track user presence
   ```go
   broadcaster.JoinPresenceChannel("presence-chat", connID, userID, userInfo)
   ```

### 3. WebSocket API (`app/controllers/api/WebSocketController.go`)

Complete REST API for WebSocket management:

- `GET /ws` - WebSocket connection endpoint
- `POST /broadcasting/auth` - Channel authentication
- `GET /broadcasting/ws/:app_key` - Laravel Echo compatible endpoint
- `POST /broadcasting/trigger` - Manual event triggering
- `GET /broadcasting/channels` - List active channels
- `GET /broadcasting/channels/:channel` - Channel information
- `GET /broadcasting/channels/:channel/users` - Presence channel users
- `POST /broadcasting/channels/:channel/join` - Join presence channel
- `POST /broadcasting/channels/:channel/leave` - Leave presence channel
- `GET /events/stream` - Server-sent events
- `POST /events/batch` - Batch event processing

### 4. Real-Time Notifications (`app/services/notification_service.go`)

Comprehensive notification system with real-time broadcasting:

#### Features
- **Individual Notifications**: Send to specific users
- **Bulk Notifications**: Send to multiple users
- **Template System**: Reusable notification templates with variable substitution
- **User Preferences**: Customizable notification preferences per user
- **Delivery Tracking**: Track notification delivery status and attempts
- **Real-time Broadcasting**: Automatic WebSocket broadcasting of notifications
- **Cleanup Management**: Automatic cleanup of old notifications

#### Models
- `Notification`: Core notification model with ULID and audit fields
- `NotificationTemplate`: Reusable templates with Go template syntax
- `NotificationPreference`: User-specific notification preferences
- `NotificationDelivery`: Delivery tracking and retry logic

#### Usage Examples

```go
// Send individual notification
err := notificationService.SendToUser(
    "user-123",
    "message",
    "New Message",
    "You have a new message from John",
    map[string]interface{}{"sender_id": "user-456"},
)

// Send from template
err := notificationService.SendFromTemplate(
    "user-123",
    "welcome",
    map[string]interface{}{"Name": "John Doe"},
)

// Bulk operations
err := notificationService.BulkMarkAsRead(notificationIDs, userID)
```

### 5. Laravel Echo-like Server (`internal/broadcasting/echo_server.go`)

Laravel Echo protocol compatibility:

- **Echo Server**: Full Laravel Echo protocol implementation
- **Echo Apps**: Multi-application support with app keys
- **Echo Connections**: WebSocket connection management
- **Authentication**: Private and presence channel authentication
- **Statistics**: Channel and connection statistics
- **Pusher Protocol**: Compatible with Pusher protocol messages

### 6. Client-Side JavaScript Library (`resources/assets/js/echo-client.js`)

Complete JavaScript client library:

#### Features
- **Connection Management**: Automatic connection and reconnection
- **Channel Subscription**: Support for all channel types
- **Event Handling**: Comprehensive event system with callbacks
- **Authentication**: Automatic authentication for private/presence channels
- **Notifications**: Built-in notification handling
- **Error Handling**: Robust error handling and recovery

#### Usage Examples

```javascript
// Initialize Echo client
const echo = new GoLaravelEcho({
    wsUrl: 'ws://localhost:8080/ws',
    authUrl: '/broadcasting/auth',
    authHeaders: {
        'Authorization': 'Bearer ' + token
    }
});

// Subscribe to public channel
echo.channel('updates')
    .listen('UserCreated', (data) => {
        console.log('New user:', data);
    });

// Subscribe to private channel
echo.private('user.123')
    .listen('MessageReceived', (data) => {
        console.log('New message:', data);
    });

// Subscribe to presence channel
echo.join('chat.room.1')
    .here((users) => {
        console.log('Users currently in room:', users);
    })
    .joining((user) => {
        console.log('User joined:', user);
    })
    .leaving((user) => {
        console.log('User left:', user);
    });

// Listen for notifications
echo.notifications((notification) => {
    console.log('New notification:', notification);
});
```

### 7. Middleware System

#### Event Broadcasting Middleware (`internal/middleware/event_broadcasting.go`)
- **Automatic Broadcasting**: Middleware for automatic event broadcasting
- **Event Dispatcher Middleware**: Integration with HTTP request lifecycle
- **Broadcasting Event Listener**: Listener-based broadcasting approach

#### Channel Authentication Middleware (`internal/middleware/channel_auth.go`)
- **JWT Authentication**: Token-based authentication for channels
- **Channel Authorization**: User-specific channel access control
- **CORS Support**: Cross-origin request handling
- **Pusher Protocol**: HMAC signature generation for Pusher compatibility

### 8. Queue Integration (`internal/events/listener_job.go`)

Asynchronous event processing:

- **Event Listener Jobs**: Queue jobs for processing event listeners
- **Broadcast Event Jobs**: Queue jobs for broadcasting events
- **Job Registry**: Management of event listener jobs
- **Queued Event Dispatcher**: Extended dispatcher with queue support

## Architecture

### Event Flow

1. **Event Creation**: Events are created implementing the `Event` interface
2. **Event Dispatch**: Events are dispatched through the `EventDispatcher`
3. **Listener Execution**: Registered listeners are executed (sync or async)
4. **Broadcasting Check**: Events implementing `ShouldBroadcast` are broadcasted
5. **Channel Distribution**: Events are sent to appropriate WebSocket channels
6. **Client Delivery**: Connected clients receive events in real-time

### Database Schema

All models use ULID for IDs and include comprehensive audit fields:

```sql
-- Notifications table
CREATE TABLE notifications (
    id CHAR(26) PRIMARY KEY,
    recipient_id CHAR(26) NOT NULL,
    recipient_type VARCHAR(255) NOT NULL DEFAULT 'user',
    type VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    data JSONB,
    priority VARCHAR(50) DEFAULT 'normal',
    status VARCHAR(50) DEFAULT 'pending',
    read_at TIMESTAMP NULL,
    archived_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Notification templates table
CREATE TABLE notification_templates (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    type VARCHAR(255) NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    data JSONB,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL
);

-- User notification preferences
CREATE TABLE notification_preferences (
    id CHAR(26) PRIMARY KEY,
    user_id CHAR(26) UNIQUE NOT NULL,
    preferences JSONB NOT NULL,
    created_at TIMESTAMP NOT NULL,
    created_by CHAR(26) NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    updated_by CHAR(26) NOT NULL
);
```

## Testing

Comprehensive test suite covering:

### Broadcasting Tests (`tests/broadcasting_test.go`)
- Event broadcasting and channel management
- WebSocket connection handling
- Presence channel functionality
- Channel subscription/unsubscription
- Multi-connection scenarios
- Authentication and authorization

### Event System Tests (`tests/events_test.go`)
- Event dispatching and listener execution
- Queue integration and async processing
- Error handling and retry logic
- Wildcard listener patterns
- Concurrent event processing

### Notification Tests (`tests/notification_test.go`)
- Notification creation and delivery
- Template system functionality
- User preference management
- Bulk operations and cleanup
- Real-time broadcasting integration

### WebSocket Tests (`tests/websocket_test.go`)
- WebSocket connection lifecycle
- Message serialization/deserialization
- Channel validation and management
- Authentication flow testing
- Error handling and recovery

## Performance Considerations

### Connection Management
- Thread-safe connection tracking with RWMutex
- Automatic cleanup of inactive connections
- Connection pooling for high-traffic scenarios

### Broadcasting Optimization
- Efficient channel-based message distribution
- Batch processing for multiple recipients
- Memory-efficient event serialization

### Database Performance
- ULID-based ordering for efficient queries
- Indexed fields for fast lookups
- Automatic cleanup of old records

## Security Features

### Authentication
- JWT token validation for private channels
- User-specific channel authorization
- HMAC signature generation for Pusher compatibility

### Authorization
- Role-based channel access control
- User presence verification
- Cross-origin request validation

### Data Protection
- Secure WebSocket connections (WSS support)
- Encrypted token transmission
- Audit trail for all operations

## Configuration

### Environment Variables
```bash
# WebSocket Configuration
WS_HOST=localhost
WS_PORT=8080
WS_PATH=/ws

# Broadcasting Configuration
BROADCAST_DRIVER=websocket
BROADCAST_APP_KEY=your-app-key
BROADCAST_SECRET=your-secret-key

# Pusher Compatibility
PUSHER_APP_ID=your-app-id
PUSHER_KEY=your-key
PUSHER_SECRET=your-secret
PUSHER_CLUSTER=your-cluster
```

### Service Provider Registration
```go
// Register broadcasting services
app.Register(&providers.BroadcastingServiceProvider{})

// Register notification services  
app.Register(&providers.NotificationServiceProvider{})
```

## Future Enhancements

### Planned Features
1. **Redis Integration**: Horizontal scaling with Redis pub/sub
2. **Webhook Support**: HTTP webhook broadcasting
3. **Push Notifications**: Mobile push notification integration
4. **Analytics**: Real-time analytics and monitoring
5. **Rate Limiting**: Connection and message rate limiting
6. **Clustering**: Multi-server WebSocket clustering

### Performance Improvements
1. **Message Compression**: WebSocket message compression
2. **Connection Sharding**: Distribute connections across multiple servers
3. **Caching Layer**: Redis-based caching for presence data
4. **Load Balancing**: WebSocket load balancing strategies

## Troubleshooting

### Common Issues

1. **Connection Drops**: Check network stability and implement reconnection logic
2. **Authentication Failures**: Verify JWT tokens and channel permissions
3. **Message Delivery**: Check channel subscriptions and connection status
4. **Performance Issues**: Monitor connection counts and message throughput

### Debug Mode
Enable debug logging to troubleshoot issues:
```go
logger := logger.NewLogger(&logger.Config{
    Level: logger.DebugLevel,
    Environment: "development",
})
```

## API Reference

### Event Interface
```go
type Event interface {
    GetEventName() string
    GetData() map[string]interface{}
}

type BroadcastEvent interface {
    Event
    GetChannels() []string
    ShouldBroadcast() bool
    GetBroadcastAs() string
}
```

### Broadcasting Interface
```go
type Broadcaster interface {
    Broadcast(event BroadcastEvent) error
    BroadcastToChannel(channel string, event BroadcastEvent) error
    BroadcastToUser(userID string, event BroadcastEvent) error
}
```

### Connection Interface
```go
type Connection interface {
    GetID() string
    GetUserID() string
    Send(data []byte) error
    Close() error
    IsActive() bool
}
```

This comprehensive real-time event system provides a solid foundation for building modern, interactive applications with GoLaravel. 