package middleware

import (
	"crypto/tls"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// TrustProxiesConfig represents configuration for TrustProxies middleware
type TrustProxiesConfig struct {
	// Proxies contains the trusted proxy IP addresses or CIDR blocks
	Proxies []string
	// Headers contains the proxy headers to trust
	Headers ProxyHeaders
}

// ProxyHeaders represents the proxy headers to trust
type ProxyHeaders struct {
	ForwardedFor    string
	ForwardedHost   string
	ForwardedProto  string
	ForwardedPort   string
	ForwardedPrefix string
}

// DefaultProxyHeaders returns default proxy headers
func DefaultProxyHeaders() ProxyHeaders {
	return ProxyHeaders{
		ForwardedFor:    "X-Forwarded-For",
		ForwardedHost:   "X-Forwarded-Host",
		ForwardedProto:  "X-Forwarded-Proto",
		ForwardedPort:   "X-Forwarded-Port",
		ForwardedPrefix: "X-Forwarded-Prefix",
	}
}

// DefaultTrustProxiesConfig returns default configuration
func DefaultTrustProxiesConfig() TrustProxiesConfig {
	return TrustProxiesConfig{
		Proxies: []string{
			"127.0.0.1",
			"::1",
			"10.0.0.0/8",
			"172.16.0.0/12",
			"192.168.0.0/16",
		},
		Headers: DefaultProxyHeaders(),
	}
}

// TrustProxiesMiddleware creates middleware that handles trusted proxy headers
func TrustProxiesMiddleware(config ...TrustProxiesConfig) gin.HandlerFunc {
	cfg := DefaultTrustProxiesConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	// Parse trusted proxy networks
	trustedNetworks := make([]*net.IPNet, 0, len(cfg.Proxies))
	trustedIPs := make([]net.IP, 0, len(cfg.Proxies))

	for _, proxy := range cfg.Proxies {
		if strings.Contains(proxy, "/") {
			// CIDR notation
			_, network, err := net.ParseCIDR(proxy)
			if err == nil {
				trustedNetworks = append(trustedNetworks, network)
			}
		} else {
			// Single IP
			if ip := net.ParseIP(proxy); ip != nil {
				trustedIPs = append(trustedIPs, ip)
			}
		}
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		// Get client IP
		clientIP := getClientIP(c.Request)

		// Check if the request comes from a trusted proxy
		if !isTrustedProxy(clientIP, trustedIPs, trustedNetworks) {
			c.Next()
			return
		}

		// Process forwarded headers
		processForwardedHeaders(c, cfg.Headers)

		c.Next()
	})
}

// TrustProxiesWithConfig creates TrustProxies middleware with custom configuration
func TrustProxiesWithConfig(config TrustProxiesConfig) gin.HandlerFunc {
	return TrustProxiesMiddleware(config)
}

// TrustProxies creates TrustProxies middleware with default configuration
func TrustProxies() gin.HandlerFunc {
	return TrustProxiesMiddleware()
}

// TrustAllProxies creates middleware that trusts all proxies (use with caution)
func TrustAllProxies() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		processForwardedHeaders(c, DefaultProxyHeaders())
		c.Next()
	})
}

// getClientIP extracts the client IP from the request
func getClientIP(r *http.Request) net.IP {
	// Try to get IP from RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	return net.ParseIP(host)
}

// isTrustedProxy checks if the IP is from a trusted proxy
func isTrustedProxy(ip net.IP, trustedIPs []net.IP, trustedNetworks []*net.IPNet) bool {
	if ip == nil {
		return false
	}

	// Check individual IPs
	for _, trustedIP := range trustedIPs {
		if ip.Equal(trustedIP) {
			return true
		}
	}

	// Check networks
	for _, network := range trustedNetworks {
		if network.Contains(ip) {
			return true
		}
	}

	return false
}

// processForwardedHeaders processes the forwarded headers
func processForwardedHeaders(c *gin.Context, headers ProxyHeaders) {
	r := c.Request

	// Process X-Forwarded-For
	if headers.ForwardedFor != "" {
		if forwardedFor := r.Header.Get(headers.ForwardedFor); forwardedFor != "" {
			// Get the first IP from the comma-separated list
			ips := strings.Split(forwardedFor, ",")
			if len(ips) > 0 {
				clientIP := strings.TrimSpace(ips[0])
				if ip := net.ParseIP(clientIP); ip != nil {
					// Update the RemoteAddr with the real client IP
					r.RemoteAddr = clientIP
					c.Set("client_ip", clientIP)
				}
			}
		}
	}

	// Process X-Forwarded-Host
	if headers.ForwardedHost != "" {
		if forwardedHost := r.Header.Get(headers.ForwardedHost); forwardedHost != "" {
			r.Host = forwardedHost
			c.Set("forwarded_host", forwardedHost)
		}
	}

	// Process X-Forwarded-Proto
	if headers.ForwardedProto != "" {
		if forwardedProto := r.Header.Get(headers.ForwardedProto); forwardedProto != "" {
			if forwardedProto == "https" {
				r.TLS = &tls.ConnectionState{} // Indicate HTTPS
			}
			c.Set("forwarded_proto", forwardedProto)
		}
	}

	// Process X-Forwarded-Port
	if headers.ForwardedPort != "" {
		if forwardedPort := r.Header.Get(headers.ForwardedPort); forwardedPort != "" {
			c.Set("forwarded_port", forwardedPort)
		}
	}

	// Process X-Forwarded-Prefix
	if headers.ForwardedPrefix != "" {
		if forwardedPrefix := r.Header.Get(headers.ForwardedPrefix); forwardedPrefix != "" {
			c.Set("forwarded_prefix", forwardedPrefix)
		}
	}
}

// GetRealClientIP returns the real client IP considering proxy headers
func GetRealClientIP(c *gin.Context) string {
	if clientIP, exists := c.Get("client_ip"); exists {
		if ip, ok := clientIP.(string); ok {
			return ip
		}
	}
	return c.ClientIP()
}

// GetForwardedHost returns the forwarded host header
func GetForwardedHost(c *gin.Context) string {
	if host, exists := c.Get("forwarded_host"); exists {
		if h, ok := host.(string); ok {
			return h
		}
	}
	return c.Request.Host
}

// GetForwardedProto returns the forwarded protocol
func GetForwardedProto(c *gin.Context) string {
	if proto, exists := c.Get("forwarded_proto"); exists {
		if p, ok := proto.(string); ok {
			return p
		}
	}

	if c.Request.TLS != nil {
		return "https"
	}
	return "http"
}

// GetForwardedPort returns the forwarded port
func GetForwardedPort(c *gin.Context) string {
	if port, exists := c.Get("forwarded_port"); exists {
		if p, ok := port.(string); ok {
			return p
		}
	}
	return ""
}

// GetForwardedPrefix returns the forwarded prefix
func GetForwardedPrefix(c *gin.Context) string {
	if prefix, exists := c.Get("forwarded_prefix"); exists {
		if p, ok := prefix.(string); ok {
			return p
		}
	}
	return ""
}

// IsSecure checks if the request is secure (HTTPS)
func IsSecure(c *gin.Context) bool {
	return GetForwardedProto(c) == "https"
}

// GetFullURL returns the full URL considering proxy headers
func GetFullURL(c *gin.Context) string {
	scheme := GetForwardedProto(c)
	host := GetForwardedHost(c)
	path := c.Request.URL.Path
	query := c.Request.URL.RawQuery

	url := scheme + "://" + host + path
	if query != "" {
		url += "?" + query
	}

	return url
}
