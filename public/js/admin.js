// GoLaravel Admin JavaScript
// Main admin interface functionality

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
        },

        // Sidebar functionality
        initSidebar: function() {
            const sidebarToggle = document.querySelector('.sidebar-toggle');
            const sidebar = document.querySelector('.sidebar');
            const mainContent = document.querySelector('.main-content');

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
            const navLinks = document.querySelectorAll('.sidebar-nav-link');
            
            navLinks.forEach(link => {
                if (link.getAttribute('href') === currentPath) {
                    link.classList.add('active');
                }
            });
        },

        // Dropdown functionality
        initDropdowns: function() {
            const dropdowns = document.querySelectorAll('.dropdown');
            
            dropdowns.forEach(dropdown => {
                const trigger = dropdown.querySelector('[data-toggle="dropdown"]');
                const menu = dropdown.querySelector('.dropdown-menu');
                
                if (trigger && menu) {
                    trigger.addEventListener('click', function(e) {
                        e.preventDefault();
                        e.stopPropagation();
                        
                        // Close other dropdowns
                        dropdowns.forEach(d => {
                            if (d !== dropdown) {
                                d.classList.remove('active');
                            }
                        });
                        
                        dropdown.classList.toggle('active');
                    });
                }
            });

            // Close dropdowns when clicking outside
            document.addEventListener('click', function() {
                dropdowns.forEach(dropdown => {
                    dropdown.classList.remove('active');
                });
            });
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
                        Admin.showModal(targetModal);
                    }
                });
            });

            modals.forEach(modal => {
                const closeButtons = modal.querySelectorAll('.modal-close, [data-dismiss="modal"]');
                
                closeButtons.forEach(closeBtn => {
                    closeBtn.addEventListener('click', function() {
                        Admin.hideModal(modal);
                    });
                });

                // Close modal when clicking backdrop
                modal.addEventListener('click', function(e) {
                    if (e.target === modal) {
                        Admin.hideModal(modal);
                    }
                });
            });

            // Close modal with Escape key
            document.addEventListener('keydown', function(e) {
                if (e.key === 'Escape') {
                    const activeModal = document.querySelector('.modal.active');
                    if (activeModal) {
                        Admin.hideModal(activeModal);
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
            const bulkActions = document.querySelectorAll('.bulk-actions');
            
            bulkActions.forEach(bulkAction => {
                if (checkedBoxes.length > 0) {
                    bulkAction.style.display = 'block';
                    const count = bulkAction.querySelector('.selected-count');
                    if (count) {
                        count.textContent = checkedBoxes.length;
                    }
                } else {
                    bulkAction.style.display = 'none';
                }
            });
        },

        // Form functionality
        initForms: function() {
            // Auto-submit forms with data-auto-submit
            const autoSubmitForms = document.querySelectorAll('form[data-auto-submit]');
            
            autoSubmitForms.forEach(form => {
                const inputs = form.querySelectorAll('input, select, textarea');
                
                inputs.forEach(input => {
                    input.addEventListener('change', function() {
                        form.submit();
                    });
                });
            });

            // Form validation
            const forms = document.querySelectorAll('form[data-validate]');
            
            forms.forEach(form => {
                form.addEventListener('submit', function(e) {
                    if (!Admin.validateForm(form)) {
                        e.preventDefault();
                    }
                });
            });

            // Character counters
            const textareas = document.querySelectorAll('textarea[data-max-length]');
            
            textareas.forEach(textarea => {
                const maxLength = parseInt(textarea.getAttribute('data-max-length'));
                const counter = document.createElement('div');
                counter.className = 'character-counter';
                counter.style.textAlign = 'right';
                counter.style.fontSize = '0.75rem';
                counter.style.color = '#6b7280';
                counter.style.marginTop = '0.25rem';
                
                textarea.parentNode.appendChild(counter);
                
                const updateCounter = () => {
                    const remaining = maxLength - textarea.value.length;
                    counter.textContent = `${remaining} characters remaining`;
                    
                    if (remaining < 0) {
                        counter.style.color = '#ef4444';
                    } else if (remaining < maxLength * 0.1) {
                        counter.style.color = '#f59e0b';
                    } else {
                        counter.style.color = '#6b7280';
                    }
                };
                
                textarea.addEventListener('input', updateCounter);
                updateCounter();
            });
        },

        validateForm: function(form) {
            let isValid = true;
            const requiredFields = form.querySelectorAll('[required]');
            
            requiredFields.forEach(field => {
                if (!field.value.trim()) {
                    field.classList.add('is-invalid');
                    isValid = false;
                } else {
                    field.classList.remove('is-invalid');
                }
            });
            
            return isValid;
        },

        // Flash messages
        initFlashMessages: function() {
            const flashMessages = document.querySelectorAll('.flash-message');
            
            flashMessages.forEach(message => {
                // Auto-hide after 5 seconds
                setTimeout(() => {
                    Admin.hideFlashMessage(message);
                }, 5000);
                
                // Close button
                const closeBtn = message.querySelector('.close');
                if (closeBtn) {
                    closeBtn.addEventListener('click', () => {
                        Admin.hideFlashMessage(message);
                    });
                }
            });
        },

        hideFlashMessage: function(message) {
            message.style.transform = 'translateX(100%)';
            message.style.opacity = '0';
            
            setTimeout(() => {
                message.remove();
            }, 300);
        },

        showFlashMessage: function(type, text) {
            const message = document.createElement('div');
            message.className = `flash-message alert alert-${type}`;
            message.innerHTML = `
                <i class="fas fa-${this.getIconForType(type)}"></i>
                ${text}
                <button type="button" class="close" style="margin-left: auto; background: none; border: none; font-size: 1.25rem; cursor: pointer;">&times;</button>
            `;
            
            document.body.appendChild(message);
            
            // Trigger animation
            setTimeout(() => {
                message.style.transform = 'translateX(0)';
                message.style.opacity = '1';
            }, 10);
            
            // Auto-hide
            setTimeout(() => {
                this.hideFlashMessage(message);
            }, 5000);
            
            // Close button
            const closeBtn = message.querySelector('.close');
            closeBtn.addEventListener('click', () => {
                this.hideFlashMessage(message);
            });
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

        // Confirmation dialogs
        initConfirmations: function() {
            const confirmButtons = document.querySelectorAll('[data-confirm]');
            
            confirmButtons.forEach(button => {
                button.addEventListener('click', function(e) {
                    const message = button.getAttribute('data-confirm');
                    if (!confirm(message)) {
                        e.preventDefault();
                    }
                });
            });
        },

        // Tooltips
        initTooltips: function() {
            const tooltips = document.querySelectorAll('[data-tooltip]');
            
            tooltips.forEach(element => {
                element.addEventListener('mouseenter', function() {
                    Admin.showTooltip(element);
                });
                
                element.addEventListener('mouseleave', function() {
                    Admin.hideTooltip(element);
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

        // Notifications
        initNotifications: function() {
            const notificationBtn = document.querySelector('.notification-btn');
            
            if (notificationBtn) {
                notificationBtn.addEventListener('click', function() {
                    // Toggle notification dropdown or redirect to notifications page
                    console.log('Notification button clicked');
                });
            }
            
            // Update notification count
            this.updateNotificationCount();
        },

        updateNotificationCount: function() {
            // This would typically fetch from an API
            // For demo purposes, we'll simulate it
            const badge = document.querySelector('.notification-badge');
            if (badge) {
                // Simulate API call
                setTimeout(() => {
                    const count = Math.floor(Math.random() * 10);
                    if (count > 0) {
                        badge.textContent = count;
                        badge.style.display = 'block';
                    } else {
                        badge.style.display = 'none';
                    }
                }, 1000);
            }
        },

        // Utility functions
        formatNumber: function(num) {
            return num.toLocaleString();
        },

        formatDate: function(date) {
            return new Date(date).toLocaleDateString();
        },

        formatDateTime: function(date) {
            return new Date(date).toLocaleString();
        },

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
                    Admin.showFlashMessage('danger', 'An error occurred. Please try again.');
                    throw error;
                });
        },

        // Data table helpers
        reloadTable: function(tableId) {
            // Reload table data via AJAX
            const table = document.getElementById(tableId);
            if (table) {
                // Add loading state
                table.style.opacity = '0.5';
                
                // Simulate reload
                setTimeout(() => {
                    table.style.opacity = '1';
                    Admin.showFlashMessage('success', 'Table updated successfully');
                }, 1000);
            }
        },

        // Search functionality
        initSearch: function() {
            const searchInputs = document.querySelectorAll('[data-search]');
            
            searchInputs.forEach(input => {
                const debouncedSearch = this.debounce(() => {
                    this.performSearch(input.value, input.getAttribute('data-search'));
                }, 300);
                
                input.addEventListener('input', debouncedSearch);
            });
        },

        performSearch: function(query, target) {
            if (query.length < 2) return;
            
            // Perform search via AJAX
            this.ajax({
                url: `/admin/${target}/search?q=${encodeURIComponent(query)}`,
                method: 'GET'
            })
            .then(data => {
                // Update search results
                console.log('Search results:', data);
            });
        }
    };

    // Initialize when DOM is ready
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function() {
            Admin.init();
        });
    } else {
        Admin.init();
    }

    // Handle window resize
    window.addEventListener('resize', function() {
        const sidebar = document.querySelector('.sidebar');
        const mainContent = document.querySelector('.main-content');
        
        if (window.innerWidth <= 768) {
            if (sidebar && mainContent) {
                sidebar.classList.add('collapsed');
                mainContent.classList.add('expanded');
            }
        }
    });

})(); 