/**
 * GoLaravel Echo Client
 * A JavaScript library for real-time WebSocket communication
 * Similar to Laravel Echo but designed for GoLaravel framework
 */

class GoLaravelEcho {
    constructor(options) {
        this.options = {
            host: options.host || window.location.hostname,
            port: options.port || window.location.port,
            protocol: options.protocol || (window.location.protocol === 'https:' ? 'wss:' : 'ws:'),
            path: options.path || '/ws',
            authEndpoint: options.authEndpoint || '/api/broadcasting/auth',
            csrfToken: options.csrfToken || this.getCsrfToken(),
            auth: options.auth || {},
            reconnect: options.reconnect !== false,
            reconnectInterval: options.reconnectInterval || 1000,
            maxReconnectAttempts: options.maxReconnectAttempts || 5,
            ...options
        };

        this.socket = null;
        this.channels = new Map();
        this.reconnectAttempts = 0;
        this.connectionState = 'disconnected';
        this.socketId = null;
        this.eventCallbacks = new Map();
        this.presenceChannels = new Map();
        
        // Bind methods
        this.connect = this.connect.bind(this);
        this.disconnect = this.disconnect.bind(this);
        this.onOpen = this.onOpen.bind(this);
        this.onClose = this.onClose.bind(this);
        this.onMessage = this.onMessage.bind(this);
        this.onError = this.onError.bind(this);
        
        // Auto-connect if enabled
        if (this.options.autoConnect !== false) {
            this.connect();
        }
    }

    /**
     * Connect to WebSocket server
     */
    connect() {
        if (this.socket && this.socket.readyState === WebSocket.OPEN) {
            return;
        }

        const url = `${this.options.protocol}//${this.options.host}:${this.options.port}${this.options.path}`;
        
        console.log(`[GoLaravel Echo] Connecting to ${url}`);
        
        this.socket = new WebSocket(url);
        this.socket.onopen = this.onOpen;
        this.socket.onclose = this.onClose;
        this.socket.onmessage = this.onMessage;
        this.socket.onerror = this.onError;
        
        this.connectionState = 'connecting';
    }

    /**
     * Disconnect from WebSocket server
     */
    disconnect() {
        if (this.socket) {
            this.socket.close();
            this.socket = null;
        }
        this.connectionState = 'disconnected';
        this.socketId = null;
    }

    /**
     * Handle WebSocket open event
     */
    onOpen(event) {
        console.log('[GoLaravel Echo] Connected');
        this.connectionState = 'connected';
        this.reconnectAttempts = 0;
        
        // Trigger connected event
        this.trigger('connected', { event });
        
        // Re-subscribe to channels
        this.resubscribeChannels();
    }

    /**
     * Handle WebSocket close event
     */
    onClose(event) {
        console.log('[GoLaravel Echo] Disconnected', event);
        this.connectionState = 'disconnected';
        this.socketId = null;
        
        // Trigger disconnected event
        this.trigger('disconnected', { event });
        
        // Attempt reconnection
        if (this.options.reconnect && this.reconnectAttempts < this.options.maxReconnectAttempts) {
            this.reconnectAttempts++;
            console.log(`[GoLaravel Echo] Reconnecting... (${this.reconnectAttempts}/${this.options.maxReconnectAttempts})`);
            
            setTimeout(() => {
                this.connect();
            }, this.options.reconnectInterval * this.reconnectAttempts);
        }
    }

    /**
     * Handle WebSocket message event
     */
    onMessage(event) {
        try {
            const data = JSON.parse(event.data);
            this.handleMessage(data);
        } catch (error) {
            console.error('[GoLaravel Echo] Failed to parse message:', error);
        }
    }

    /**
     * Handle WebSocket error event
     */
    onError(error) {
        console.error('[GoLaravel Echo] WebSocket error:', error);
        this.trigger('error', { error });
    }

    /**
     * Handle incoming messages
     */
    handleMessage(data) {
        const { event, channel, data: messageData } = data;

        switch (event) {
            case 'pusher:connection_established':
                this.handleConnectionEstablished(messageData);
                break;
            case 'pusher:subscription_succeeded':
                this.handleSubscriptionSucceeded(channel, messageData);
                break;
            case 'pusher:subscription_error':
                this.handleSubscriptionError(channel, messageData);
                break;
            case 'pusher:member_added':
                this.handleMemberAdded(channel, messageData);
                break;
            case 'pusher:member_removed':
                this.handleMemberRemoved(channel, messageData);
                break;
            case 'pusher:pong':
                this.handlePong();
                break;
            default:
                this.handleChannelEvent(event, channel, messageData);
                break;
        }
    }

    /**
     * Handle connection established
     */
    handleConnectionEstablished(data) {
        this.socketId = data.socket_id;
        console.log('[GoLaravel Echo] Socket ID:', this.socketId);
        this.trigger('socketId', { socketId: this.socketId });
    }

    /**
     * Handle subscription succeeded
     */
    handleSubscriptionSucceeded(channelName, data) {
        const channel = this.channels.get(channelName);
        if (channel) {
            channel.subscribed = true;
            
            // Handle presence channel data
            if (channelName.startsWith('presence-') && data.presence) {
                channel.members = new Map();
                if (data.presence.hash) {
                    Object.entries(data.presence.hash).forEach(([id, info]) => {
                        channel.members.set(id, info);
                    });
                }
                channel.trigger('pusher:subscription_succeeded', data.presence);
            } else {
                channel.trigger('pusher:subscription_succeeded', data);
            }
        }
    }

    /**
     * Handle subscription error
     */
    handleSubscriptionError(channelName, data) {
        const channel = this.channels.get(channelName);
        if (channel) {
            channel.trigger('pusher:subscription_error', data);
        }
        console.error(`[GoLaravel Echo] Subscription error for ${channelName}:`, data);
    }

    /**
     * Handle member added to presence channel
     */
    handleMemberAdded(channelName, data) {
        const channel = this.channels.get(channelName);
        if (channel && channel.members) {
            channel.members.set(data.user_info.id, data.user_info);
            channel.trigger('pusher:member_added', data);
        }
    }

    /**
     * Handle member removed from presence channel
     */
    handleMemberRemoved(channelName, data) {
        const channel = this.channels.get(channelName);
        if (channel && channel.members) {
            channel.members.delete(data.user_info.id);
            channel.trigger('pusher:member_removed', data);
        }
    }

    /**
     * Handle pong response
     */
    handlePong() {
        // Handle pong if needed
    }

    /**
     * Handle channel events
     */
    handleChannelEvent(event, channelName, data) {
        const channel = this.channels.get(channelName);
        if (channel) {
            channel.trigger(event, data);
        }
        
        // Also trigger global event
        this.trigger(event, { channel: channelName, data });
    }

    /**
     * Subscribe to a public channel
     */
    channel(channelName) {
        return this.getChannel(channelName, 'public');
    }

    /**
     * Subscribe to a private channel
     */
    private(channelName) {
        return this.getChannel(`private-${channelName}`, 'private');
    }

    /**
     * Subscribe to a presence channel
     */
    presence(channelName) {
        return this.getChannel(`presence-${channelName}`, 'presence');
    }

    /**
     * Get or create a channel
     */
    getChannel(channelName, type = 'public') {
        if (this.channels.has(channelName)) {
            return this.channels.get(channelName);
        }

        const channel = new EchoChannel(channelName, type, this);
        this.channels.set(channelName, channel);
        
        // Subscribe if connected
        if (this.connectionState === 'connected') {
            this.subscribeToChannel(channel);
        }
        
        return channel;
    }

    /**
     * Subscribe to a channel
     */
    subscribeToChannel(channel) {
        if (channel.type !== 'public') {
            // Authenticate private/presence channels
            this.authenticateChannel(channel).then(() => {
                this.sendSubscription(channel);
            }).catch(error => {
                console.error(`[GoLaravel Echo] Authentication failed for ${channel.name}:`, error);
                channel.trigger('pusher:subscription_error', { message: 'Authentication failed' });
            });
        } else {
            this.sendSubscription(channel);
        }
    }

    /**
     * Send subscription message
     */
    sendSubscription(channel) {
        const message = {
            event: 'pusher:subscribe',
            data: {
                channel: channel.name,
                auth: channel.auth,
                channel_data: channel.channelData
            }
        };
        
        this.send(message);
    }

    /**
     * Authenticate a private/presence channel
     */
    async authenticateChannel(channel) {
        const response = await fetch(this.options.authEndpoint, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'X-CSRF-TOKEN': this.options.csrfToken,
                'Authorization': `Bearer ${this.options.auth.token || ''}`,
                ...this.options.auth.headers
            },
            body: JSON.stringify({
                socket_id: this.socketId,
                channel_name: channel.name,
                ...this.options.auth.params
            })
        });

        if (!response.ok) {
            throw new Error(`Authentication failed: ${response.status}`);
        }

        const authData = await response.json();
        channel.auth = authData.auth;
        channel.channelData = authData.channel_data;
    }

    /**
     * Re-subscribe to all channels after reconnection
     */
    resubscribeChannels() {
        this.channels.forEach(channel => {
            channel.subscribed = false;
            this.subscribeToChannel(channel);
        });
    }

    /**
     * Leave a channel
     */
    leave(channelName) {
        const channel = this.channels.get(channelName);
        if (channel) {
            this.send({
                event: 'pusher:unsubscribe',
                data: {
                    channel: channelName
                }
            });
            
            this.channels.delete(channelName);
        }
    }

    /**
     * Send a message to the server
     */
    send(message) {
        if (this.socket && this.socket.readyState === WebSocket.OPEN) {
            this.socket.send(JSON.stringify(message));
        } else {
            console.warn('[GoLaravel Echo] Cannot send message: not connected');
        }
    }

    /**
     * Send a ping to keep connection alive
     */
    ping() {
        this.send({ event: 'pusher:ping', data: {} });
    }

    /**
     * Register event callback
     */
    on(event, callback) {
        if (!this.eventCallbacks.has(event)) {
            this.eventCallbacks.set(event, []);
        }
        this.eventCallbacks.get(event).push(callback);
        return this;
    }

    /**
     * Unregister event callback
     */
    off(event, callback) {
        if (this.eventCallbacks.has(event)) {
            const callbacks = this.eventCallbacks.get(event);
            const index = callbacks.indexOf(callback);
            if (index > -1) {
                callbacks.splice(index, 1);
            }
        }
        return this;
    }

    /**
     * Trigger event
     */
    trigger(event, data) {
        if (this.eventCallbacks.has(event)) {
            this.eventCallbacks.get(event).forEach(callback => {
                try {
                    callback(data);
                } catch (error) {
                    console.error(`[GoLaravel Echo] Error in event callback for ${event}:`, error);
                }
            });
        }
    }

    /**
     * Get CSRF token from meta tag
     */
    getCsrfToken() {
        const token = document.querySelector('meta[name="csrf-token"]');
        return token ? token.getAttribute('content') : null;
    }

    /**
     * Get connection state
     */
    getConnectionState() {
        return this.connectionState;
    }

    /**
     * Get socket ID
     */
    getSocketId() {
        return this.socketId;
    }
}

/**
 * Echo Channel class
 */
class EchoChannel {
    constructor(name, type, echo) {
        this.name = name;
        this.type = type;
        this.echo = echo;
        this.subscribed = false;
        this.eventCallbacks = new Map();
        this.auth = null;
        this.channelData = null;
        this.members = null; // For presence channels
    }

    /**
     * Listen for an event on this channel
     */
    listen(event, callback) {
        return this.on(event, callback);
    }

    /**
     * Register event callback
     */
    on(event, callback) {
        if (!this.eventCallbacks.has(event)) {
            this.eventCallbacks.set(event, []);
        }
        this.eventCallbacks.get(event).push(callback);
        return this;
    }

    /**
     * Unregister event callback
     */
    off(event, callback) {
        if (this.eventCallbacks.has(event)) {
            const callbacks = this.eventCallbacks.get(event);
            const index = callbacks.indexOf(callback);
            if (index > -1) {
                callbacks.splice(index, 1);
            }
        }
        return this;
    }

    /**
     * Trigger event on this channel
     */
    trigger(event, data) {
        if (this.eventCallbacks.has(event)) {
            this.eventCallbacks.get(event).forEach(callback => {
                try {
                    callback(data);
                } catch (error) {
                    console.error(`[GoLaravel Echo] Error in channel callback for ${event}:`, error);
                }
            });
        }
    }

    /**
     * Send a client event (private/presence channels only)
     */
    whisper(event, data) {
        if (this.type === 'public') {
            console.warn('[GoLaravel Echo] Cannot whisper on public channels');
            return this;
        }

        this.echo.send({
            event: `client-${event}`,
            channel: this.name,
            data: data
        });

        return this;
    }

    /**
     * Listen for whispered events
     */
    listenForWhisper(event, callback) {
        return this.listen(`client-${event}`, callback);
    }

    /**
     * Get channel members (presence channels only)
     */
    getMembers() {
        if (this.type !== 'presence' || !this.members) {
            return [];
        }
        return Array.from(this.members.values());
    }

    /**
     * Check if user is in channel (presence channels only)
     */
    isMember(userId) {
        if (this.type !== 'presence' || !this.members) {
            return false;
        }
        return this.members.has(userId);
    }

    /**
     * Get member count (presence channels only)
     */
    getMemberCount() {
        if (this.type !== 'presence' || !this.members) {
            return 0;
        }
        return this.members.size;
    }

    /**
     * Listen for members joining (presence channels only)
     */
    joining(callback) {
        if (this.type === 'presence') {
            return this.listen('pusher:member_added', callback);
        }
        return this;
    }

    /**
     * Listen for members leaving (presence channels only)
     */
    leaving(callback) {
        if (this.type === 'presence') {
            return this.listen('pusher:member_removed', callback);
        }
        return this;
    }

    /**
     * Listen for successful subscription
     */
    subscribed(callback) {
        return this.listen('pusher:subscription_succeeded', callback);
    }

    /**
     * Listen for subscription errors
     */
    error(callback) {
        return this.listen('pusher:subscription_error', callback);
    }

    /**
     * Leave this channel
     */
    leave() {
        this.echo.leave(this.name);
    }
}

/**
 * Notification helper class
 */
class EchoNotifications {
    constructor(echo) {
        this.echo = echo;
        this.channel = null;
    }

    /**
     * Listen for notifications for a user
     */
    forUser(userId) {
        this.channel = this.echo.private(`user.${userId}`);
        return this;
    }

    /**
     * Listen for notification events
     */
    notification(callback) {
        if (this.channel) {
            this.channel.listen('notification.received', callback);
        }
        return this;
    }

    /**
     * Listen for notification read events
     */
    read(callback) {
        if (this.channel) {
            this.channel.listen('notification.read', callback);
        }
        return this;
    }

    /**
     * Listen for all notifications read events
     */
    allRead(callback) {
        if (this.channel) {
            this.channel.listen('notifications.all_read', callback);
        }
        return this;
    }
}

// Export for different module systems
if (typeof module !== 'undefined' && module.exports) {
    module.exports = { GoLaravelEcho, EchoChannel, EchoNotifications };
} else if (typeof define === 'function' && define.amd) {
    define(function() {
        return { GoLaravelEcho, EchoChannel, EchoNotifications };
    });
} else {
    window.GoLaravelEcho = GoLaravelEcho;
    window.EchoChannel = EchoChannel;
    window.EchoNotifications = EchoNotifications;
}

/**
 * Usage Examples:
 * 
 * // Initialize Echo
 * const echo = new GoLaravelEcho({
 *     host: 'localhost',
 *     port: 8080,
 *     auth: {
 *         token: 'your-jwt-token'
 *     }
 * });
 * 
 * // Listen to public channel
 * echo.channel('public-updates')
 *     .listen('UserOnline', (data) => {
 *         console.log('User came online:', data);
 *     });
 * 
 * // Listen to private channel
 * echo.private('user.123')
 *     .listen('MessageSent', (data) => {
 *         console.log('New message:', data);
 *     });
 * 
 * // Listen to presence channel
 * echo.presence('chat.room.1')
 *     .joining((member) => {
 *         console.log('Member joined:', member);
 *     })
 *     .leaving((member) => {
 *         console.log('Member left:', member);
 *     })
 *     .listen('MessageSent', (data) => {
 *         console.log('Chat message:', data);
 *     });
 * 
 * // Notifications
 * const notifications = new EchoNotifications(echo);
 * notifications.forUser('123')
 *     .notification((data) => {
 *         console.log('New notification:', data);
 *         // Show notification in UI
 *     });
 */ 