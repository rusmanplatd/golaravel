/**
 * CSRF Token Helper for GoLaravel
 * 
 * This module provides utilities for handling CSRF tokens in JavaScript
 * applications, especially for AJAX requests.
 */

class CSRFHelper {
    constructor() {
        this.token = null;
        this.tokenName = '_token';
        this.headerName = 'X-CSRF-Token';
        this.metaName = 'csrf-token';
        this.init();
    }

    /**
     * Initialize the CSRF helper
     */
    init() {
        this.loadTokenFromMeta();
        this.setupAjaxDefaults();
        this.setupFormInterceptor();
        this.setupTokenRefresh();
    }

    /**
     * Load CSRF token from meta tag
     */
    loadTokenFromMeta() {
        const metaTag = document.querySelector(`meta[name="${this.metaName}"]`);
        if (metaTag) {
            this.token = metaTag.getAttribute('content');
        }
    }

    /**
     * Get the current CSRF token
     */
    getToken() {
        if (!this.token) {
            this.loadTokenFromMeta();
        }
        return this.token;
    }

    /**
     * Set a new CSRF token
     */
    setToken(token) {
        this.token = token;
        
        // Update meta tag
        const metaTag = document.querySelector(`meta[name="${this.metaName}"]`);
        if (metaTag) {
            metaTag.setAttribute('content', token);
        }

        // Update all hidden form inputs
        this.updateFormTokens(token);
    }

    /**
     * Update all CSRF tokens in forms
     */
    updateFormTokens(token) {
        const tokenInputs = document.querySelectorAll(`input[name="${this.tokenName}"]`);
        tokenInputs.forEach(input => {
            input.value = token;
        });
    }

    /**
     * Setup default AJAX headers for common libraries
     */
    setupAjaxDefaults() {
        // jQuery setup
        if (typeof $ !== 'undefined' && $.ajaxSetup) {
            $.ajaxSetup({
                beforeSend: (xhr, settings) => {
                    if (!/^(GET|HEAD|OPTIONS|TRACE)$/i.test(settings.type) && !this.isCrossDomain(settings.url)) {
                        xhr.setRequestHeader(this.headerName, this.getToken());
                    }
                }
            });
        }

        // Axios setup
        if (typeof axios !== 'undefined') {
            axios.defaults.headers.common[this.headerName] = this.getToken();
            
            // Update token on each request
            axios.interceptors.request.use(config => {
                if (!['get', 'head', 'options', 'trace'].includes(config.method.toLowerCase())) {
                    config.headers[this.headerName] = this.getToken();
                }
                return config;
            });

            // Handle CSRF errors
            axios.interceptors.response.use(
                response => response,
                error => this.handleAjaxError(error)
            );
        }

        // Fetch API setup
        this.setupFetchInterceptor();
    }

    /**
     * Setup Fetch API interceptor
     */
    setupFetchInterceptor() {
        const originalFetch = window.fetch;
        
        window.fetch = (input, init = {}) => {
            // Add CSRF token to non-safe methods
            if (init.method && !['GET', 'HEAD', 'OPTIONS', 'TRACE'].includes(init.method.toUpperCase())) {
                init.headers = init.headers || {};
                
                if (init.headers instanceof Headers) {
                    init.headers.set(this.headerName, this.getToken());
                } else {
                    init.headers[this.headerName] = this.getToken();
                }
            }

            return originalFetch(input, init)
                .then(response => {
                    if (response.status === 403) {
                        return response.json().then(data => {
                            if (data.error && data.error.code === 'CSRF_ERROR') {
                                this.handleCSRFError(data);
                                throw new Error('CSRF Error: ' + data.error.message);
                            }
                            throw new Error('Forbidden');
                        });
                    }
                    return response;
                });
        };
    }

    /**
     * Setup form interceptor for automatic token injection
     */
    setupFormInterceptor() {
        document.addEventListener('submit', (event) => {
            const form = event.target;
            
            if (form.tagName === 'FORM' && this.shouldAddTokenToForm(form)) {
                this.ensureFormHasToken(form);
            }
        });
    }

    /**
     * Check if form should have CSRF token
     */
    shouldAddTokenToForm(form) {
        const method = form.method.toUpperCase();
        return !['GET', 'HEAD', 'OPTIONS', 'TRACE'].includes(method);
    }

    /**
     * Ensure form has CSRF token
     */
    ensureFormHasToken(form) {
        let tokenInput = form.querySelector(`input[name="${this.tokenName}"]`);
        
        if (!tokenInput) {
            tokenInput = document.createElement('input');
            tokenInput.type = 'hidden';
            tokenInput.name = this.tokenName;
            form.appendChild(tokenInput);
        }
        
        tokenInput.value = this.getToken();
    }

    /**
     * Setup automatic token refresh
     */
    setupTokenRefresh() {
        // Refresh token every 30 minutes
        setInterval(() => {
            this.refreshToken();
        }, 30 * 60 * 1000);

        // Refresh token when page becomes visible
        document.addEventListener('visibilitychange', () => {
            if (!document.hidden) {
                this.refreshToken();
            }
        });
    }

    /**
     * Refresh CSRF token from server
     */
    async refreshToken() {
        try {
            const response = await fetch('/csrf-token', {
                method: 'GET',
                headers: {
                    'Accept': 'application/json'
                }
            });

            if (response.ok) {
                const data = await response.json();
                if (data.csrf_token) {
                    this.setToken(data.csrf_token);
                }
            }
        } catch (error) {
            console.warn('Failed to refresh CSRF token:', error);
        }
    }

    /**
     * Handle AJAX errors, especially CSRF errors
     */
    handleAjaxError(error) {
        if (error.response && error.response.status === 403) {
            const data = error.response.data;
            if (data && data.error && data.error.code === 'CSRF_ERROR') {
                this.handleCSRFError(data);
            }
        }
        return Promise.reject(error);
    }

    /**
     * Handle CSRF errors
     */
    handleCSRFError(data) {
        // Update token if provided
        if (data.csrf_token) {
            this.setToken(data.csrf_token);
        }

        // Show user-friendly message
        this.showCSRFErrorMessage(data.error.message);

        // Trigger custom event
        document.dispatchEvent(new CustomEvent('csrf:error', {
            detail: data
        }));
    }

    /**
     * Show CSRF error message to user
     */
    showCSRFErrorMessage(message) {
        // Try to use existing notification system
        if (typeof toastr !== 'undefined') {
            toastr.error(message);
        } else if (typeof Swal !== 'undefined') {
            Swal.fire('Security Error', message, 'error');
        } else {
            // Fallback to alert
            alert(message);
        }
    }

    /**
     * Check if URL is cross-domain
     */
    isCrossDomain(url) {
        const link = document.createElement('a');
        link.href = url;
        return link.hostname !== window.location.hostname;
    }

    /**
     * Create CSRF field HTML
     */
    createField() {
        return `<input type="hidden" name="${this.tokenName}" value="${this.getToken()}">`;
    }

    /**
     * Create CSRF meta tag HTML
     */
    createMeta() {
        return `<meta name="${this.metaName}" content="${this.getToken()}">`;
    }

    /**
     * Add CSRF token to URL as query parameter
     */
    addTokenToUrl(url) {
        const separator = url.includes('?') ? '&' : '?';
        return `${url}${separator}${this.tokenName}=${encodeURIComponent(this.getToken())}`;
    }

    /**
     * Validate token format
     */
    isValidToken(token) {
        return token && typeof token === 'string' && token.length > 0;
    }

    /**
     * Get token for form submission
     */
    getFormToken() {
        return this.getToken();
    }

    /**
     * Get token for AJAX header
     */
    getHeaderToken() {
        return this.getToken();
    }
}

// Create global instance
const csrf = new CSRFHelper();

// Export for module systems
if (typeof module !== 'undefined' && module.exports) {
    module.exports = CSRFHelper;
}

if (typeof window !== 'undefined') {
    window.CSRF = csrf;
    window.CSRFHelper = CSRFHelper;
}

// jQuery plugin
if (typeof $ !== 'undefined') {
    $.csrf = {
        token: () => csrf.getToken(),
        field: () => csrf.createField(),
        meta: () => csrf.createMeta(),
        refresh: () => csrf.refreshToken()
    };
}

// Vue.js plugin
if (typeof Vue !== 'undefined') {
    Vue.prototype.$csrf = {
        token: () => csrf.getToken(),
        field: () => csrf.createField(),
        meta: () => csrf.createMeta(),
        refresh: () => csrf.refreshToken()
    };
}

// React hook (if React is available)
if (typeof React !== 'undefined') {
    window.useCSRF = () => {
        const [token, setToken] = React.useState(csrf.getToken());
        
        React.useEffect(() => {
            const handleTokenUpdate = () => setToken(csrf.getToken());
            document.addEventListener('csrf:token-updated', handleTokenUpdate);
            return () => document.removeEventListener('csrf:token-updated', handleTokenUpdate);
        }, []);
        
        return {
            token,
            field: () => csrf.createField(),
            meta: () => csrf.createMeta(),
            refresh: () => csrf.refreshToken()
        };
    };
}

// Utility functions for global access
window.csrfToken = () => csrf.getToken();
window.csrfField = () => csrf.createField();
window.csrfMeta = () => csrf.createMeta();
window.csrfRefresh = () => csrf.refreshToken(); 