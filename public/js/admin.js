// GoLaravel Admin JavaScript
// Main admin interface functionality with Bootstrap 5 and SweetAlert2

(function() {
    'use strict';

    // Global admin object
    window.Admin = {
        init: function() {
            this.initSidebar();
            this.initDropdowns();
            this.initModals();
            this.initTables();
            this.initForms();
            this.initFlashMessages();
            this.initConfirmations();
            this.initTooltips();
            this.initNotifications();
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

        // Sidebar functionality
        initSidebar: function() {
            const sidebarToggle = document.querySelector('#sidebarToggle');
            const sidebar = document.querySelector('#sidebar');
            const mainContent = document.querySelector('#mainContent');

            if (sidebarToggle && sidebar && mainContent) {
                sidebarToggle.addEventListener('click', function() {
                    sidebar.classList.toggle('collapsed');
                    mainContent.classList.toggle('expanded');
                    
                    // Store sidebar state in localStorage
                    const isCollapsed = sidebar.classList.contains('collapsed');
                    localStorage.setItem('sidebar-collapsed', isCollapsed);
                });

                // Restore sidebar state
                const isCollapsed = localStorage.getItem('sidebar-collapsed') === 'true';
                if (isCollapsed) {
                    sidebar.classList.add('collapsed');
                    mainContent.classList.add('expanded');
                }

                // Handle mobile sidebar
                if (window.innerWidth <= 768) {
                    sidebar.classList.add('collapsed');
                    mainContent.classList.add('expanded');
                }
            }

            // Active navigation highlighting
            const currentPath = window.location.pathname;
            const navLinks = document.querySelectorAll('.sidebar-link');
            
            navLinks.forEach(link => {
                if (link.getAttribute('href') === currentPath) {
                    link.classList.add('active');
                }
            });
        },

        // Dropdown functionality (Bootstrap 5 handles most of this)
        initDropdowns: function() {
            // Custom dropdown event handlers if needed
            const dropdowns = document.querySelectorAll('.dropdown');
            
            dropdowns.forEach(dropdown => {
                dropdown.addEventListener('shown.bs.dropdown', function() {
                    // Focus first input in dropdown if any
                    const firstInput = dropdown.querySelector('input, select, textarea');
                    if (firstInput) {
                        firstInput.focus();
                    }
                });
            });
        },

        // Modal functionality (Bootstrap 5 handles most of this)
        initModals: function() {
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

        // Table functionality
        initTables: function() {
            // Select all checkboxes
            const selectAllCheckboxes = document.querySelectorAll('.select-all');
            
            selectAllCheckboxes.forEach(selectAll => {
                selectAll.addEventListener('change', function() {
                    const table = selectAll.closest('table');
                    const checkboxes = table.querySelectorAll('tbody input[type="checkbox"]');
                    
                    checkboxes.forEach(checkbox => {
                        checkbox.checked = selectAll.checked;
                    });
                    
                    Admin.updateBulkActions();
                });
            });

            // Individual checkboxes
            const rowCheckboxes = document.querySelectorAll('table tbody input[type="checkbox"]');
            
            rowCheckboxes.forEach(checkbox => {
                checkbox.addEventListener('change', function() {
                    Admin.updateBulkActions();
                    
                    // Update select all checkbox
                    const table = checkbox.closest('table');
                    const selectAll = table.querySelector('.select-all');
                    const allCheckboxes = table.querySelectorAll('tbody input[type="checkbox"]');
                    const checkedBoxes = table.querySelectorAll('tbody input[type="checkbox"]:checked');
                    
                    if (selectAll) {
                        selectAll.checked = allCheckboxes.length === checkedBoxes.length;
                        selectAll.indeterminate = checkedBoxes.length > 0 && checkedBoxes.length < allCheckboxes.length;
                    }
                });
            });

            // Sortable columns
            const sortableHeaders = document.querySelectorAll('th[data-sort]');
            
            sortableHeaders.forEach(header => {
                header.style.cursor = 'pointer';
                header.addEventListener('click', function() {
                    const sortField = header.getAttribute('data-sort');
                    const currentSort = new URLSearchParams(window.location.search).get('sort');
                    const currentOrder = new URLSearchParams(window.location.search).get('order');
                    
                    let newOrder = 'asc';
                    if (currentSort === sortField && currentOrder === 'asc') {
                        newOrder = 'desc';
                    }
                    
                    const url = new URL(window.location);
                    url.searchParams.set('sort', sortField);
                    url.searchParams.set('order', newOrder);
                    window.location.href = url.toString();
                });
            });
        },

        updateBulkActions: function() {
            const checkedBoxes = document.querySelectorAll('table tbody input[type="checkbox"]:checked');
            const bulkActions = document.querySelector('.bulk-actions');
            
            if (bulkActions) {
                if (checkedBoxes.length > 0) {
                    bulkActions.classList.remove('d-none');
                    const counter = bulkActions.querySelector('.selected-count');
                    if (counter) {
                        counter.textContent = checkedBoxes.length;
                    }
                } else {
                    bulkActions.classList.add('d-none');
                }
            }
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
            });

            // Auto-save functionality
            const autoSaveForms = document.querySelectorAll('[data-auto-save]');
            
            autoSaveForms.forEach(form => {
                const inputs = form.querySelectorAll('input, select, textarea');
                
                inputs.forEach(input => {
                    input.addEventListener('change', Admin.debounce(function() {
                        Admin.autoSave(form);
                    }, 1000));
                });
            });

            // Dynamic form fields
            const addFieldButtons = document.querySelectorAll('[data-add-field]');
            
            addFieldButtons.forEach(button => {
                button.addEventListener('click', function() {
                    const template = document.querySelector(button.dataset.template);
                    const container = document.querySelector(button.dataset.container);
                    
                    if (template && container) {
                        const newField = template.cloneNode(true);
                        newField.classList.remove('d-none');
                        container.appendChild(newField);
                    }
                });
            });
        },

        autoSave: function(form) {
            const formData = new FormData(form);
            const url = form.getAttribute('data-auto-save');
            
            fetch(url, {
                method: 'POST',
                body: formData,
                headers: {
                    'X-Requested-With': 'XMLHttpRequest'
                }
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    showSuccess('Changes saved automatically');
                } else {
                    showError('Auto-save failed');
                }
            })
            .catch(error => {
                console.error('Auto-save error:', error);
            });
        },

        // Flash messages
        initFlashMessages: function() {
            // Auto-hide flash messages after 5 seconds
            setTimeout(function() {
                const flashMessages = document.querySelectorAll('.alert:not(.alert-permanent)');
                flashMessages.forEach(function(message) {
                    const alert = new bootstrap.Alert(message);
                    alert.close();
                });
            }, 5000);
        },

        // Confirmation dialogs with SweetAlert2
        initConfirmations: function() {
            // Delete confirmations
            const deleteButtons = document.querySelectorAll('[data-confirm-delete]');
            
            deleteButtons.forEach(button => {
                button.addEventListener('click', function(e) {
                    e.preventDefault();
                    
                    const message = button.dataset.confirmDelete || 'Are you sure you want to delete this item?';
                    
                    confirmDelete(message).then((result) => {
                        if (result.isConfirmed) {
                            if (button.tagName === 'A') {
                                window.location.href = button.href;
                            } else if (button.form) {
                                button.form.submit();
                            }
                        }
                    });
                });
            });

            // Action confirmations
            const actionButtons = document.querySelectorAll('[data-confirm-action]');
            
            actionButtons.forEach(button => {
                button.addEventListener('click', function(e) {
                    e.preventDefault();
                    
                    const message = button.dataset.confirmAction || 'Are you sure you want to perform this action?';
                    
                    confirmAction(message).then((result) => {
                        if (result.isConfirmed) {
                            if (button.tagName === 'A') {
                                window.location.href = button.href;
                            } else if (button.form) {
                                button.form.submit();
                            }
                        }
                    });
                });
            });
        },

        // Tooltip functionality
        initTooltips: function() {
            // Handled in initBootstrap
        },

        // Notifications
        initNotifications: function() {
            // Real-time notifications (if WebSocket is available)
            if (window.WebSocket) {
                this.initWebSocketNotifications();
            }

            // Notification counter
            const notificationBadge = document.querySelector('.notification-badge');
            if (notificationBadge) {
                this.updateNotificationCount();
            }
        },

        initWebSocketNotifications: function() {
            // WebSocket connection for real-time notifications
            const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
            const wsUrl = `${protocol}//${window.location.host}/ws/notifications`;
            
            try {
                const ws = new WebSocket(wsUrl);
                
                ws.onmessage = function(event) {
                    const notification = JSON.parse(event.data);
                    Admin.showNotification(notification);
                };
                
                ws.onerror = function(error) {
                    console.error('WebSocket error:', error);
                };
            } catch (error) {
                console.error('WebSocket connection failed:', error);
            }
        },

        showNotification: function(notification) {
            showInfo(notification.message, notification.title);
            this.updateNotificationCount();
        },

        updateNotificationCount: function() {
            fetch('/admin/notifications/count')
                .then(response => response.json())
                .then(data => {
                    const badge = document.querySelector('.notification-badge');
                    if (badge) {
                        badge.textContent = data.count;
                        badge.style.display = data.count > 0 ? 'inline' : 'none';
                    }
                })
                .catch(error => {
                    console.error('Failed to update notification count:', error);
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
                    showError('An error occurred while processing your request.');
                    throw error;
                });
        },

        // Quick actions
        quickAction: function(action, id, callback) {
            const url = `/admin/quick-action/${action}/${id}`;
            
            this.ajax({
                url: url,
                method: 'POST'
            })
            .then(data => {
                if (data.success) {
                    showSuccess(data.message);
                    if (callback) callback(data);
                } else {
                    showError(data.message);
                }
            })
            .catch(error => {
                showError('Action failed. Please try again.');
            });
        },

        // Bulk actions
        bulkAction: function(action, ids) {
            const url = '/admin/bulk-action';
            
            this.ajax({
                url: url,
                method: 'POST',
                body: JSON.stringify({
                    action: action,
                    ids: ids
                })
            })
            .then(data => {
                if (data.success) {
                    showSuccess(data.message);
                    location.reload();
                } else {
                    showError(data.message);
                }
            })
            .catch(error => {
                showError('Bulk action failed. Please try again.');
            });
        }
    };

    // Assign to global scope
    window.Admin = Admin;

    // Initialize when DOM is ready
    document.addEventListener('DOMContentLoaded', function() {
        Admin.init();
    });

})(); 