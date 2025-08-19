// Session Manager for GoMailbox
// Handles token refresh, idle timeout, and session security

class SessionManager {
    constructor() {
        this.API_BASE = '/api/v1';
        this.IDLE_TIMEOUT = 30 * 60 * 1000; // 30 minutes
        this.REFRESH_INTERVAL = 20 * 60 * 1000; // 20 minutes (refresh before 24h expiry)
        this.WARNING_BEFORE_IDLE = 5 * 60 * 1000; // 5 minutes warning
        
        this.lastActivity = Date.now();
        this.refreshTimer = null;
        this.idleTimer = null;
        this.warningTimer = null;
        this.isAuthenticated = false;
        this.onSessionExpired = null;
        this.onIdleWarning = null;
    }

    // Initialize session management
    async init(onSessionExpired, onIdleWarning) {
        this.onSessionExpired = onSessionExpired;
        this.onIdleWarning = onIdleWarning;
        
        // Check current session
        const sessionValid = await this.checkSession();
        if (sessionValid) {
            this.startTimers();
            this.attachActivityListeners();
        }
        
        return sessionValid;
    }

    // Check if session is valid
    async checkSession() {
        try {
            const response = await fetch(`${this.API_BASE}/session`, {
                credentials: 'include'
            });
            
            if (response.ok) {
                const data = await response.json();
                this.isAuthenticated = data.authenticated;
                
                if (data.expires_in && data.expires_in > 0) {
                    // Schedule refresh before token expires
                    const refreshIn = Math.max(
                        (data.expires_in * 1000) - (5 * 60 * 1000), // 5 minutes before expiry
                        60000 // At least 1 minute
                    );
                    this.scheduleRefresh(refreshIn);
                }
                
                return data.authenticated;
            }
        } catch (error) {
            console.error('Session check failed:', error);
        }
        
        this.isAuthenticated = false;
        return false;
    }

    // Refresh the JWT token
    async refreshToken() {
        try {
            const response = await fetch(`${this.API_BASE}/refresh`, {
                method: 'POST',
                credentials: 'include'
            });
            
            if (response.ok) {
                const data = await response.json();
                console.log('Token refreshed successfully');
                
                // Reschedule next refresh
                this.scheduleRefresh(this.REFRESH_INTERVAL);
                return true;
            } else if (response.status === 401) {
                // Token too old or invalid
                this.handleSessionExpired();
                return false;
            }
        } catch (error) {
            console.error('Token refresh failed:', error);
            // Retry once after 30 seconds
            setTimeout(() => this.refreshToken(), 30000);
        }
        
        return false;
    }

    // Schedule token refresh
    scheduleRefresh(delayMs) {
        if (this.refreshTimer) {
            clearTimeout(this.refreshTimer);
        }
        
        this.refreshTimer = setTimeout(() => {
            this.refreshToken();
        }, delayMs);
    }

    // Start all timers
    startTimers() {
        this.resetIdleTimer();
        this.scheduleRefresh(this.REFRESH_INTERVAL);
    }

    // Stop all timers
    stopTimers() {
        if (this.refreshTimer) {
            clearTimeout(this.refreshTimer);
            this.refreshTimer = null;
        }
        
        if (this.idleTimer) {
            clearTimeout(this.idleTimer);
            this.idleTimer = null;
        }
        
        if (this.warningTimer) {
            clearTimeout(this.warningTimer);
            this.warningTimer = null;
        }
    }

    // Reset idle timer on user activity
    resetIdleTimer() {
        this.lastActivity = Date.now();
        
        // Clear existing timers
        if (this.idleTimer) {
            clearTimeout(this.idleTimer);
        }
        if (this.warningTimer) {
            clearTimeout(this.warningTimer);
        }
        
        // Set warning timer (5 minutes before idle timeout)
        this.warningTimer = setTimeout(() => {
            if (this.onIdleWarning) {
                this.onIdleWarning();
            }
        }, this.IDLE_TIMEOUT - this.WARNING_BEFORE_IDLE);
        
        // Set idle timeout
        this.idleTimer = setTimeout(() => {
            this.handleIdleTimeout();
        }, this.IDLE_TIMEOUT);
    }

    // Handle idle timeout
    handleIdleTimeout() {
        console.log('Session idle timeout');
        this.clearSensitiveData();
        this.logout();
    }

    // Handle session expiry
    handleSessionExpired() {
        console.log('Session expired');
        this.stopTimers();
        this.isAuthenticated = false;
        this.clearSensitiveData();
        
        if (this.onSessionExpired) {
            this.onSessionExpired();
        }
    }
    
    // Clear all sensitive data from memory and DOM
    clearSensitiveData() {
        // Clear any in-memory data
        if (window.state) {
            window.state.messages = [];
            window.state.selectedMessage = null;
            window.state.user = null;
        }
        
        // Clear DOM content that might contain sensitive data
        const sensitiveElements = [
            'message-list',
            'message-view', 
            'compose-to',
            'compose-subject',
            'compose-body',
            'user-email',
            'search-input'
        ];
        
        sensitiveElements.forEach(id => {
            const element = document.getElementById(id);
            if (element) {
                if (element.tagName === 'INPUT' || element.tagName === 'TEXTAREA') {
                    element.value = '';
                } else {
                    element.innerHTML = '';
                }
            }
        });
        
        // Clear any clipboard data if possible
        if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText('').catch(() => {});
        }
        
        // Hide the main app immediately
        const app = document.getElementById('app');
        if (app) {
            app.classList.add('hidden');
        }
        
        // Show login screen
        const loginScreen = document.getElementById('login-screen');
        if (loginScreen) {
            loginScreen.classList.remove('hidden');
        }
        
        // Clear browser autocomplete/form data for this session
        const forms = document.querySelectorAll('form');
        forms.forEach(form => form.reset());
        
        // Optional: Clear sessionStorage (but not localStorage)
        if (window.sessionStorage) {
            window.sessionStorage.clear();
        }
    }

    // Attach activity listeners
    attachActivityListeners() {
        const events = ['mousedown', 'mousemove', 'keypress', 'scroll', 'touchstart', 'click'];
        
        // Throttle activity tracking to once per second
        let activityThrottle = false;
        
        events.forEach(event => {
            document.addEventListener(event, () => {
                if (!activityThrottle && this.isAuthenticated) {
                    activityThrottle = true;
                    this.resetIdleTimer();
                    
                    setTimeout(() => {
                        activityThrottle = false;
                    }, 1000);
                }
            }, true);
        });
    }

    // Logout and cleanup
    async logout() {
        this.stopTimers();
        this.isAuthenticated = false;
        
        try {
            await fetch(`${this.API_BASE}/logout`, {
                method: 'POST',
                credentials: 'include'
            });
        } catch (error) {
            console.error('Logout error:', error);
        }
        
        if (this.onSessionExpired) {
            this.onSessionExpired();
        }
    }

    // Make authenticated request with automatic retry on 401
    async authenticatedFetch(url, options = {}) {
        const response = await fetch(url, {
            ...options,
            credentials: 'include'
        });
        
        if (response.status === 401) {
            // Try to refresh token
            const refreshed = await this.refreshToken();
            
            if (refreshed) {
                // Retry the original request
                return fetch(url, {
                    ...options,
                    credentials: 'include'
                });
            } else {
                // Session expired
                this.handleSessionExpired();
                throw new Error('Session expired');
            }
        }
        
        return response;
    }
}

// Export for use in app.js
window.SessionManager = SessionManager;