// GoLaravel App JavaScript
// Main application functionality

(function() {
    'use strict';

    // Global app object
    window.App = {
        init: function() {
            this.initNavigation();
            this.initForms();
            this.initAlerts();
            this.initModals();
            this.initTooltips();
            this.initScrollEffects();
        },

        // Navigation functionality
        initNavigation: function() {
            // Mobile navigation toggle
            const navToggle = document.querySelector('.nav-toggle');
            const navMenu = document.querySelector('.navbar-nav');

            if (navToggle && navMenu) {
                navToggle.addEventListener('click', function() {
                    navMenu.classList.toggle('active');
                });
            }

            // Active navigation highlighting
            const currentPath = window.location.pathname;
            const navLinks = document.querySelectorAll('.nav-link');
            
            navLinks.forEach(link => {
                if (link.getAttribute('href') === currentPath) {
                    link.classList.add('active');
                }
            });

            // Smooth scrolling for anchor links
            const anchorLinks = document.querySelectorAll('a[href^="#"]');
            
            anchorLinks.forEach(link => {
                link.addEventListener('click', function(e) {
                    const targetId = link.getAttribute('href');
                    const targetElement = document.querySelector(targetId);
                    
                    if (targetElement) {
                        e.preventDefault();
                        targetElement.scrollIntoView({
                            behavior: 'smooth',
                            block: 'start'
                        });
                    }
                });
            });
        },

        // Form functionality
        initForms: function() {
            // Form validation
            const forms = document.querySelectorAll('form[data-validate]');
            
            forms.forEach(form => {
                form.addEventListener('submit', function(e) {
                    if (!App.validateForm(form)) {
                        e.preventDefault();
                    }
                });

                // Real-time validation
                const inputs = form.querySelectorAll('input, select, textarea');
                inputs.forEach(input => {
                    input.addEventListener('blur', function() {
                        App.validateField(input);
                    });
                });
            });

            // Password visibility toggle
            const passwordToggles = document.querySelectorAll('.password-toggle');
            
            passwordToggles.forEach(toggle => {
                toggle.addEventListener('click', function() {
                    const input = toggle.parentElement.querySelector('input');
                    const icon = toggle.querySelector('i');
                    
                    if (input.type === 'password') {
                        input.type = 'text';
                        icon.classList.remove('fa-eye');
                        icon.classList.add('fa-eye-slash');
                    } else {
                        input.type = 'password';
                        icon.classList.remove('fa-eye-slash');
                        icon.classList.add('fa-eye');
                    }
                });
            });

            // Auto-resize textareas
            const textareas = document.querySelectorAll('textarea[data-auto-resize]');
            
            textareas.forEach(textarea => {
                const resize = () => {
                    textarea.style.height = 'auto';
                    textarea.style.height = textarea.scrollHeight + 'px';
                };
                
                textarea.addEventListener('input', resize);
                resize(); // Initial resize
            });

            // File upload preview
            const fileInputs = document.querySelectorAll('input[type="file"][data-preview]');
            
            fileInputs.forEach(input => {
                input.addEventListener('change', function() {
                    App.previewFiles(input);
                });
            });
        },

        validateForm: function(form) {
            let isValid = true;
            const inputs = form.querySelectorAll('input[required], select[required], textarea[required]');
            
            inputs.forEach(input => {
                if (!App.validateField(input)) {
                    isValid = false;
                }
            });
            
            return isValid;
        },

        validateField: function(field) {
            const value = field.value.trim();
            const type = field.type;
            let isValid = true;
            let message = '';

            // Clear previous validation
            field.classList.remove('is-invalid');
            const feedback = field.parentElement.querySelector('.invalid-feedback');
            if (feedback) {
                feedback.remove();
            }

            // Required validation
            if (field.hasAttribute('required') && !value) {
                isValid = false;
                message = 'This field is required.';
            }

            // Email validation
            if (type === 'email' && value) {
                const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
                if (!emailRegex.test(value)) {
                    isValid = false;
                    message = 'Please enter a valid email address.';
                }
            }

            // Password validation
            if (type === 'password' && value) {
                if (value.length < 8) {
                    isValid = false;
                    message = 'Password must be at least 8 characters long.';
                }
            }

            // Confirm password validation
            if (field.name === 'password_confirmation' && value) {
                const passwordField = field.form.querySelector('input[name="password"]');
                if (passwordField && value !== passwordField.value) {
                    isValid = false;
                    message = 'Passwords do not match.';
                }
            }

            // URL validation
            if (type === 'url' && value) {
                try {
                    new URL(value);
                } catch {
                    isValid = false;
                    message = 'Please enter a valid URL.';
                }
            }

            // Show validation result
            if (!isValid) {
                field.classList.add('is-invalid');
                const feedbackElement = document.createElement('div');
                feedbackElement.className = 'invalid-feedback';
                feedbackElement.textContent = message;
                field.parentElement.appendChild(feedbackElement);
            }

            return isValid;
        },

        previewFiles: function(input) {
            const files = input.files;
            const previewContainer = input.parentElement.querySelector('.file-preview') || 
                                   this.createPreviewContainer(input);

            previewContainer.innerHTML = '';

            Array.from(files).forEach(file => {
                const previewElement = document.createElement('div');
                previewElement.className = 'file-preview-item';

                if (file.type.startsWith('image/')) {
                    const img = document.createElement('img');
                    img.src = URL.createObjectURL(file);
                    img.style.maxWidth = '200px';
                    img.style.maxHeight = '200px';
                    img.style.objectFit = 'cover';
                    previewElement.appendChild(img);
                } else {
                    const fileInfo = document.createElement('div');
                    fileInfo.textContent = `${file.name} (${this.formatFileSize(file.size)})`;
                    previewElement.appendChild(fileInfo);
                }

                previewContainer.appendChild(previewElement);
            });
        },

        createPreviewContainer: function(input) {
            const container = document.createElement('div');
            container.className = 'file-preview';
            container.style.marginTop = '1rem';
            input.parentElement.appendChild(container);
            return container;
        },

        formatFileSize: function(bytes) {
            if (bytes === 0) return '0 Bytes';
            const k = 1024;
            const sizes = ['Bytes', 'KB', 'MB', 'GB'];
            const i = Math.floor(Math.log(bytes) / Math.log(k));
            return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
        },

        // Alert functionality
        initAlerts: function() {
            // Auto-hide alerts
            const alerts = document.querySelectorAll('.alert[data-auto-hide]');
            
            alerts.forEach(alert => {
                const delay = parseInt(alert.getAttribute('data-auto-hide')) || 5000;
                setTimeout(() => {
                    this.hideAlert(alert);
                }, delay);
            });

            // Close button functionality
            const closeButtons = document.querySelectorAll('.alert .close');
            
            closeButtons.forEach(button => {
                button.addEventListener('click', function() {
                    const alert = button.closest('.alert');
                    App.hideAlert(alert);
                });
            });
        },

        hideAlert: function(alert) {
            alert.style.opacity = '0';
            alert.style.transform = 'translateY(-20px)';
            
            setTimeout(() => {
                alert.remove();
            }, 300);
        },

        showAlert: function(type, message, autoHide = true) {
            const alert = document.createElement('div');
            alert.className = `alert alert-${type}`;
            alert.innerHTML = `
                <i class="fas fa-${this.getIconForType(type)}"></i>
                ${message}
                <button type="button" class="close" style="margin-left: auto; background: none; border: none; font-size: 1.25rem; cursor: pointer;">&times;</button>
            `;

            // Insert at the top of the page
            const container = document.querySelector('.container') || document.body;
            container.insertBefore(alert, container.firstChild);

            // Close button functionality
            const closeButton = alert.querySelector('.close');
            closeButton.addEventListener('click', () => {
                this.hideAlert(alert);
            });

            // Auto-hide
            if (autoHide) {
                setTimeout(() => {
                    this.hideAlert(alert);
                }, 5000);
            }
        },

        getIconForType: function(type) {
            const icons = {
                success: 'check-circle',
                warning: 'exclamation-triangle',
                danger: 'exclamation-circle',
                info: 'info-circle'
            };
            return icons[type] || 'info-circle';
        },

        // Modal functionality
        initModals: function() {
            const modalTriggers = document.querySelectorAll('[data-toggle="modal"]');
            const modals = document.querySelectorAll('.modal');
            
            modalTriggers.forEach(trigger => {
                trigger.addEventListener('click', function(e) {
                    e.preventDefault();
                    const targetModal = document.querySelector(trigger.getAttribute('data-target'));
                    if (targetModal) {
                        App.showModal(targetModal);
                    }
                });
            });

            modals.forEach(modal => {
                const closeButtons = modal.querySelectorAll('.modal-close, [data-dismiss="modal"]');
                
                closeButtons.forEach(closeBtn => {
                    closeBtn.addEventListener('click', function() {
                        App.hideModal(modal);
                    });
                });

                // Close modal when clicking backdrop
                modal.addEventListener('click', function(e) {
                    if (e.target === modal) {
                        App.hideModal(modal);
                    }
                });
            });

            // Close modal with Escape key
            document.addEventListener('keydown', function(e) {
                if (e.key === 'Escape') {
                    const activeModal = document.querySelector('.modal.active');
                    if (activeModal) {
                        App.hideModal(activeModal);
                    }
                }
            });
        },

        showModal: function(modal) {
            modal.classList.add('active');
            document.body.style.overflow = 'hidden';
        },

        hideModal: function(modal) {
            modal.classList.remove('active');
            document.body.style.overflow = '';
        },

        // Tooltip functionality
        initTooltips: function() {
            const tooltips = document.querySelectorAll('[data-tooltip]');
            
            tooltips.forEach(element => {
                element.addEventListener('mouseenter', function() {
                    App.showTooltip(element);
                });
                
                element.addEventListener('mouseleave', function() {
                    App.hideTooltip(element);
                });
            });
        },

        showTooltip: function(element) {
            const text = element.getAttribute('data-tooltip');
            const tooltip = document.createElement('div');
            tooltip.className = 'tooltip';
            tooltip.textContent = text;
            tooltip.style.cssText = `
                position: absolute;
                background: #1f2937;
                color: white;
                padding: 0.5rem 0.75rem;
                border-radius: 0.375rem;
                font-size: 0.75rem;
                z-index: 9999;
                pointer-events: none;
                opacity: 0;
                transition: opacity 0.2s ease;
            `;
            
            document.body.appendChild(tooltip);
            
            const rect = element.getBoundingClientRect();
            tooltip.style.left = rect.left + (rect.width / 2) - (tooltip.offsetWidth / 2) + 'px';
            tooltip.style.top = rect.top - tooltip.offsetHeight - 8 + 'px';
            
            setTimeout(() => {
                tooltip.style.opacity = '1';
            }, 10);
            
            element._tooltip = tooltip;
        },

        hideTooltip: function(element) {
            if (element._tooltip) {
                element._tooltip.remove();
                delete element._tooltip;
            }
        },

        // Scroll effects
        initScrollEffects: function() {
            // Scroll to top button
            const scrollToTopBtn = document.querySelector('.scroll-to-top');
            
            if (scrollToTopBtn) {
                window.addEventListener('scroll', function() {
                    if (window.pageYOffset > 300) {
                        scrollToTopBtn.style.display = 'block';
                    } else {
                        scrollToTopBtn.style.display = 'none';
                    }
                });

                scrollToTopBtn.addEventListener('click', function() {
                    window.scrollTo({
                        top: 0,
                        behavior: 'smooth'
                    });
                });
            }

            // Parallax effect for hero sections
            const heroSections = document.querySelectorAll('.hero[data-parallax]');
            
            if (heroSections.length > 0) {
                window.addEventListener('scroll', function() {
                    const scrolled = window.pageYOffset;
                    
                    heroSections.forEach(hero => {
                        const rate = scrolled * -0.5;
                        hero.style.transform = `translateY(${rate}px)`;
                    });
                });
            }

            // Fade in animation for elements
            const fadeElements = document.querySelectorAll('[data-fade-in]');
            
            if (fadeElements.length > 0) {
                const observer = new IntersectionObserver(
                    (entries) => {
                        entries.forEach(entry => {
                            if (entry.isIntersecting) {
                                entry.target.style.opacity = '1';
                                entry.target.style.transform = 'translateY(0)';
                                observer.unobserve(entry.target);
                            }
                        });
                    },
                    { threshold: 0.1 }
                );

                fadeElements.forEach(element => {
                    element.style.opacity = '0';
                    element.style.transform = 'translateY(20px)';
                    element.style.transition = 'opacity 0.6s ease, transform 0.6s ease';
                    observer.observe(element);
                });
            }
        },

        // Utility functions
        debounce: function(func, wait) {
            let timeout;
            return function executedFunction(...args) {
                const later = () => {
                    clearTimeout(timeout);
                    func(...args);
                };
                clearTimeout(timeout);
                timeout = setTimeout(later, wait);
            };
        },

        throttle: function(func, limit) {
            let inThrottle;
            return function() {
                const args = arguments;
                const context = this;
                if (!inThrottle) {
                    func.apply(context, args);
                    inThrottle = true;
                    setTimeout(() => inThrottle = false, limit);
                }
            };
        },

        // AJAX helpers
        ajax: function(options) {
            const defaults = {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Requested-With': 'XMLHttpRequest'
                }
            };
            
            const config = Object.assign({}, defaults, options);
            
            // Add CSRF token if available
            const csrfToken = document.querySelector('meta[name="csrf-token"]');
            if (csrfToken) {
                config.headers['X-CSRF-TOKEN'] = csrfToken.getAttribute('content');
            }
            
            return fetch(config.url, config)
                .then(response => {
                    if (!response.ok) {
                        throw new Error('Network response was not ok');
                    }
                    return response.json();
                })
                .catch(error => {
                    console.error('Ajax error:', error);
                    App.showAlert('danger', 'An error occurred. Please try again.');
                    throw error;
                });
        },

        // Local storage helpers
        storage: {
            set: function(key, value) {
                try {
                    localStorage.setItem(key, JSON.stringify(value));
                } catch (e) {
                    console.error('Local storage error:', e);
                }
            },

            get: function(key, defaultValue = null) {
                try {
                    const item = localStorage.getItem(key);
                    return item ? JSON.parse(item) : defaultValue;
                } catch (e) {
                    console.error('Local storage error:', e);
                    return defaultValue;
                }
            },

            remove: function(key) {
                try {
                    localStorage.removeItem(key);
                } catch (e) {
                    console.error('Local storage error:', e);
                }
            }
        },

        // Cookie helpers
        cookies: {
            set: function(name, value, days = 7) {
                const expires = new Date(Date.now() + days * 864e5).toUTCString();
                document.cookie = `${name}=${encodeURIComponent(value)}; expires=${expires}; path=/`;
            },

            get: function(name) {
                return document.cookie.split('; ').reduce((r, v) => {
                    const parts = v.split('=');
                    return parts[0] === name ? decodeURIComponent(parts[1]) : r;
                }, '');
            },

            delete: function(name) {
                this.set(name, '', -1);
            }
        }
    };

    // Initialize when DOM is ready
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function() {
            App.init();
        });
    } else {
        App.init();
    }

    // Handle window resize
    window.addEventListener('resize', App.throttle(function() {
        // Handle responsive adjustments
        const navMenu = document.querySelector('.navbar-nav');
        if (window.innerWidth > 768 && navMenu) {
            navMenu.classList.remove('active');
        }
    }, 250));

})(); 