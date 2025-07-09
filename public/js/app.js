// GoLaravel App JavaScript
// Main application functionality with Bootstrap 5 and SweetAlert2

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
            this.initBootstrap();
        },

        // Initialize Bootstrap 5 components
        initBootstrap: function() {
            // Initialize tooltips
            const tooltipTriggerList = [].slice.call(document.querySelectorAll('[data-bs-toggle="tooltip"]'));
            const tooltipList = tooltipTriggerList.map(function (tooltipTriggerEl) {
                return new bootstrap.Tooltip(tooltipTriggerEl);
            });

            // Initialize popovers
            const popoverTriggerList = [].slice.call(document.querySelectorAll('[data-bs-toggle="popover"]'));
            const popoverList = popoverTriggerList.map(function (popoverTriggerEl) {
                return new bootstrap.Popover(popoverTriggerEl);
            });

            // Initialize toasts
            const toastElList = [].slice.call(document.querySelectorAll('.toast'));
            const toastList = toastElList.map(function (toastEl) {
                return new bootstrap.Toast(toastEl);
            });
        },

        // Navigation functionality
        initNavigation: function() {
            // Mobile navigation toggle (handled by Bootstrap 5)
            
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
            // Bootstrap 5 form validation
            const forms = document.querySelectorAll('.needs-validation');
            
            forms.forEach(form => {
                form.addEventListener('submit', function(event) {
                    if (!form.checkValidity()) {
                        event.preventDefault();
                        event.stopPropagation();
                    }
                    form.classList.add('was-validated');
                }, false);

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

        validateField: function(field) {
            const value = field.value.trim();
            const type = field.type;
            let isValid = true;

            // Clear previous validation
            field.classList.remove('is-invalid');
            const feedback = field.parentElement.querySelector('.invalid-feedback');
            if (feedback) {
                feedback.remove();
            }

            // Required validation
            if (field.hasAttribute('required') && !value) {
                isValid = false;
                this.showFieldError(field, 'This field is required.');
            }

            // Email validation
            if (type === 'email' && value) {
                const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
                if (!emailRegex.test(value)) {
                    isValid = false;
                    this.showFieldError(field, 'Please enter a valid email address.');
                }
            }

            // Password validation
            if (type === 'password' && value) {
                if (value.length < 8) {
                    isValid = false;
                    this.showFieldError(field, 'Password must be at least 8 characters long.');
                }
            }

            // Confirm password validation
            if (field.name === 'password_confirmation' && value) {
                const passwordField = field.form.querySelector('input[name="password"]');
                if (passwordField && value !== passwordField.value) {
                    isValid = false;
                    this.showFieldError(field, 'Passwords do not match.');
                }
            }

            // URL validation
            if (type === 'url' && value) {
                try {
                    new URL(value);
                } catch {
                    isValid = false;
                    this.showFieldError(field, 'Please enter a valid URL.');
                }
            }

            return isValid;
        },

        showFieldError: function(field, message) {
            field.classList.add('is-invalid');
            const feedbackElement = document.createElement('div');
            feedbackElement.className = 'invalid-feedback';
            feedbackElement.textContent = message;
            field.parentElement.appendChild(feedbackElement);
        },

        // Alert functionality with SweetAlert2
        initAlerts: function() {
            // Auto-hide Bootstrap alerts after 5 seconds
            setTimeout(function() {
                const alerts = document.querySelectorAll('.alert:not(.alert-permanent)');
                alerts.forEach(function(alert) {
                    const bootstrapAlert = new bootstrap.Alert(alert);
                    bootstrapAlert.close();
                });
            }, 5000);
        },

        // Modal functionality (Bootstrap 5 handles most of this)
        initModals: function() {
            // Custom modal event handlers if needed
            const modals = document.querySelectorAll('.modal');
            modals.forEach(modal => {
                modal.addEventListener('shown.bs.modal', function() {
                    // Focus first input in modal
                    const firstInput = modal.querySelector('input, select, textarea');
                    if (firstInput) {
                        firstInput.focus();
                    }
                });
            });
        },

        // Tooltip functionality
        initTooltips: function() {
            // Handled in initBootstrap
        },

        // Scroll effects
        initScrollEffects: function() {
            // Scroll to top button
            const scrollToTopBtn = document.querySelector('.scroll-to-top');
            if (scrollToTopBtn) {
                window.addEventListener('scroll', function() {
                    if (window.pageYOffset > 300) {
                        scrollToTopBtn.classList.add('show');
                    } else {
                        scrollToTopBtn.classList.remove('show');
                    }
                });

                scrollToTopBtn.addEventListener('click', function() {
                    window.scrollTo({
                        top: 0,
                        behavior: 'smooth'
                    });
                });
            }

            // Navbar scroll effect
            const navbar = document.querySelector('.navbar');
            if (navbar && navbar.classList.contains('navbar-scroll')) {
                window.addEventListener('scroll', function() {
                    if (window.pageYOffset > 50) {
                        navbar.classList.add('scrolled');
                    } else {
                        navbar.classList.remove('scrolled');
                    }
                });
            }
        },

        // File preview functionality
        previewFiles: function(input) {
            const files = input.files;
            const previewContainer = document.querySelector(input.dataset.preview);
            
            if (!previewContainer) return;
            
            previewContainer.innerHTML = '';
            
            Array.from(files).forEach(file => {
                const reader = new FileReader();
                
                reader.onload = function(e) {
                    const preview = document.createElement('div');
                    preview.className = 'file-preview';
                    
                    if (file.type.startsWith('image/')) {
                        preview.innerHTML = `
                            <img src="${e.target.result}" alt="${file.name}" class="img-thumbnail">
                            <p class="small mt-1">${file.name}</p>
                        `;
                    } else {
                        preview.innerHTML = `
                            <div class="file-icon">
                                <i class="fas fa-file"></i>
                            </div>
                            <p class="small mt-1">${file.name}</p>
                        `;
                    }
                    
                    previewContainer.appendChild(preview);
                };
                
                reader.readAsDataURL(file);
            });
        },

        // Utility functions
        debounce: function(func, wait, immediate) {
            let timeout;
            return function executedFunction(...args) {
                const later = () => {
                    timeout = null;
                    if (!immediate) func(...args);
                };
                const callNow = immediate && !timeout;
                clearTimeout(timeout);
                timeout = setTimeout(later, wait);
                if (callNow) func(...args);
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

            return fetch(config.url, config)
                .then(response => {
                    if (!response.ok) {
                        throw new Error(`HTTP error! status: ${response.status}`);
                    }
                    return response.json();
                })
                .catch(error => {
                    console.error('AJAX Error:', error);
                    App.showError('An error occurred while processing your request.');
                    throw error;
                });
        }
    };

    // SweetAlert2 helper functions
    window.showSuccess = function(message, title = 'Success!') {
        Swal.fire({
            icon: 'success',
            title: title,
            text: message,
            toast: true,
            position: 'top-end',
            showConfirmButton: false,
            timer: 3000,
            timerProgressBar: true
        });
    };

    window.showError = function(message, title = 'Error!') {
        Swal.fire({
            icon: 'error',
            title: title,
            text: message,
            toast: true,
            position: 'top-end',
            showConfirmButton: false,
            timer: 5000,
            timerProgressBar: true
        });
    };

    window.showWarning = function(message, title = 'Warning!') {
        Swal.fire({
            icon: 'warning',
            title: title,
            text: message,
            toast: true,
            position: 'top-end',
            showConfirmButton: false,
            timer: 4000,
            timerProgressBar: true
        });
    };

    window.showInfo = function(message, title = 'Info') {
        Swal.fire({
            icon: 'info',
            title: title,
            text: message,
            toast: true,
            position: 'top-end',
            showConfirmButton: false,
            timer: 3000,
            timerProgressBar: true
        });
    };

    window.confirmDelete = function(message = 'Are you sure you want to delete this item?') {
        return Swal.fire({
            title: 'Are you sure?',
            text: message,
            icon: 'warning',
            showCancelButton: true,
            confirmButtonColor: '#d33',
            cancelButtonColor: '#6c757d',
            confirmButtonText: 'Yes, delete it!',
            cancelButtonText: 'Cancel'
        });
    };

    window.confirmAction = function(message = 'Are you sure you want to perform this action?', title = 'Confirm Action') {
        return Swal.fire({
            title: title,
            text: message,
            icon: 'question',
            showCancelButton: true,
            confirmButtonColor: '#0d6efd',
            cancelButtonColor: '#6c757d',
            confirmButtonText: 'Yes, proceed!',
            cancelButtonText: 'Cancel'
        });
    };

    // Assign to global scope
    window.App = App;

    // Initialize when DOM is ready
    document.addEventListener('DOMContentLoaded', function() {
        App.init();
    });

})(); 