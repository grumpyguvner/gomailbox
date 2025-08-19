// GoMailbox Authenticated Application
// This script is only loaded after successful authentication

(function() {
    'use strict';
    
    const API_BASE = '/api/v1';
    
    // Application state
    let state = {
        user: null,
        currentFolder: 'INBOX',
        messages: [],
        selectedMessage: null
    };
    
    // Initialize on load
    document.addEventListener('DOMContentLoaded', async () => {
        // Verify authentication first
        const authenticated = await verifyAuth();
        
        if (!authenticated) {
            // Redirect to login if not authenticated
            window.location.href = '/webmail/login.html?expired=true';
            return;
        }
        
        // Initialize session manager
        initializeSessionManager();
        
        // Load initial data
        await loadFolder('INBOX');
    });
    
    // Verify authentication status
    async function verifyAuth() {
        try {
            const response = await fetch(`${API_BASE}/session`, {
                credentials: 'include'
            });
            
            if (response.ok) {
                const data = await response.json();
                if (data.authenticated) {
                    state.user = { email: data.email };
                    document.getElementById('user-email').textContent = data.email || '';
                    return true;
                }
            }
        } catch (error) {
            console.error('Auth verification failed:', error);
        }
        return false;
    }
    
    // Initialize session management
    function initializeSessionManager() {
        if (!window.SessionManager) return;
        
        window.sessionManager = new SessionManager();
        
        // On session expiry, redirect to login
        window.sessionManager.init(
            () => {
                // Clear sensitive data and redirect
                clearAllData();
                window.location.href = '/webmail/login.html?expired=true';
            },
            () => {
                // Show idle warning
                document.getElementById('idle-warning').classList.remove('hidden');
            }
        );
    }
    
    // Clear all sensitive data
    function clearAllData() {
        // Clear state
        state.messages = [];
        state.selectedMessage = null;
        state.user = null;
        
        // Clear DOM
        document.getElementById('message-list').innerHTML = '';
        document.getElementById('message-view').innerHTML = '';
        document.getElementById('compose-to').value = '';
        document.getElementById('compose-subject').value = '';
        document.getElementById('compose-body').value = '';
        
        // Clear session storage
        sessionStorage.clear();
    }
    
    // Authenticated fetch wrapper
    async function authFetch(url, options = {}) {
        const response = await fetch(url, {
            ...options,
            credentials: 'include'
        });
        
        if (response.status === 401) {
            // Session expired, redirect to login
            clearAllData();
            window.location.href = '/webmail/login.html?expired=true';
            return null;
        }
        
        return response;
    }
    
    // Load folder
    window.loadFolder = async function(folder) {
        state.currentFolder = folder;
        document.getElementById('folder-title').textContent = folder;
        
        // Update folder highlight
        document.querySelectorAll('.folder-link').forEach(link => {
            link.classList.remove('bg-gray-700');
        });
        event.target?.closest('.folder-link')?.classList.add('bg-gray-700');
        
        await loadMessages();
    };
    
    // Load messages
    async function loadMessages() {
        try {
            const response = await authFetch(`${API_BASE}/messages/search?folder=${state.currentFolder}`);
            if (!response) return;
            
            if (response.ok) {
                const data = await response.json();
                state.messages = data.messages || [];
            } else {
                // Use mock data for demo
                state.messages = getMockMessages(state.currentFolder);
            }
            
            renderMessageList();
        } catch (error) {
            console.error('Failed to load messages:', error);
            state.messages = getMockMessages(state.currentFolder);
            renderMessageList();
        }
    }
    
    // Get mock messages for demo
    function getMockMessages(folder) {
        if (folder === 'INBOX') {
            return [
                {
                    uid: 1,
                    from: 'welcome@gomailbox.com',
                    subject: 'Welcome to GoMailbox!',
                    date: new Date().toISOString(),
                    preview: 'Thank you for using GoMailbox...',
                    read: false
                }
            ];
        }
        return [];
    }
    
    // Render message list
    function renderMessageList() {
        const listEl = document.getElementById('message-list');
        
        if (state.messages.length === 0) {
            listEl.innerHTML = `
                <div class="p-4 text-center text-gray-500">
                    <i class="fas fa-envelope text-4xl mb-2"></i>
                    <p>No messages</p>
                </div>
            `;
            return;
        }
        
        listEl.innerHTML = state.messages.map(msg => `
            <div class="message-item border-b hover:bg-gray-50 cursor-pointer p-4 ${!msg.read ? 'bg-blue-50' : ''}" 
                 onclick="selectMessage(${msg.uid})">
                <div class="flex items-start">
                    <div class="flex-1">
                        <div class="flex items-center mb-1">
                            <span class="font-semibold text-sm ${!msg.read ? 'text-blue-600' : 'text-gray-900'}">
                                ${escapeHtml(msg.from || msg.to || 'Unknown')}
                            </span>
                            <span class="ml-auto text-xs text-gray-500">
                                ${formatDate(msg.date)}
                            </span>
                        </div>
                        <div class="text-sm font-medium text-gray-900 mb-1">${escapeHtml(msg.subject || '(No subject)')}</div>
                        <div class="text-sm text-gray-600 truncate">${escapeHtml(msg.preview || '')}</div>
                    </div>
                </div>
            </div>
        `).join('');
    }
    
    // Select message
    window.selectMessage = async function(uid) {
        const message = state.messages.find(m => m.uid === uid);
        if (!message) return;
        
        state.selectedMessage = message;
        message.read = true;
        
        const viewEl = document.getElementById('message-view');
        viewEl.innerHTML = `
            <div class="p-6">
                <h2 class="text-2xl font-semibold mb-2">${escapeHtml(message.subject || '(No subject)')}</h2>
                <div class="text-sm text-gray-600 mb-4">
                    <span class="font-medium">${escapeHtml(message.from || 'Unknown')}</span>
                    <span class="mx-2">•</span>
                    <span>${formatDate(message.date, true)}</span>
                </div>
                <div class="prose max-w-none">
                    <p class="whitespace-pre-wrap">${escapeHtml(message.body || message.preview || 'Loading...')}</p>
                </div>
            </div>
        `;
    };
    
    // Show compose
    window.showCompose = function() {
        document.getElementById('message-list').classList.add('hidden');
        document.getElementById('message-view').classList.add('hidden');
        document.getElementById('compose-view').classList.remove('hidden');
    };
    
    // Hide compose
    window.hideCompose = function() {
        document.getElementById('compose-view').classList.add('hidden');
        document.getElementById('message-list').classList.remove('hidden');
        document.getElementById('message-view').classList.remove('hidden');
    };
    
    // Send email
    window.sendEmail = async function(event) {
        event.preventDefault();
        
        const to = document.getElementById('compose-to').value;
        const subject = document.getElementById('compose-subject').value;
        const body = document.getElementById('compose-body').value;
        
        try {
            const response = await authFetch(`${API_BASE}/send`, {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({
                    from: state.user?.email,
                    to: [to],
                    subject,
                    text: body
                })
            });
            
            if (!response) return;
            
            if (response.ok) {
                alert('Message sent successfully!');
                hideCompose();
                
                // Clear form
                document.getElementById('compose-to').value = '';
                document.getElementById('compose-subject').value = '';
                document.getElementById('compose-body').value = '';
                
                loadFolder('Sent');
            } else {
                const error = await response.json();
                alert(`Failed to send: ${error.error || 'Unknown error'}`);
            }
        } catch (error) {
            alert(`Failed to send: ${error.message}`);
        }
    };
    
    // Search
    window.handleSearch = async function(event) {
        if (event.key === 'Enter') {
            const query = event.target.value;
            if (!query) {
                loadMessages();
                return;
            }
            
            const response = await authFetch(`${API_BASE}/messages/search?q=${encodeURIComponent(query)}`);
            if (!response) return;
            
            if (response.ok) {
                const data = await response.json();
                state.messages = data.messages || [];
                renderMessageList();
            }
        }
    };
    
    // Refresh messages
    window.refreshMessages = function() {
        loadMessages();
    };
    
    // Continue session
    window.continueSession = function() {
        document.getElementById('idle-warning').classList.add('hidden');
        if (window.sessionManager) {
            window.sessionManager.resetIdleTimer();
        }
    };
    
    // Logout
    window.logout = async function() {
        try {
            await fetch(`${API_BASE}/logout`, {
                method: 'POST',
                credentials: 'include'
            });
        } catch (error) {
            console.error('Logout error:', error);
        }
        
        // Clear all data
        clearAllData();
        
        // Redirect to login
        window.location.href = '/webmail/login.html?logout=true';
    };
    
    // Utility functions
    function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text || '';
        return div.innerHTML;
    }
    
    function formatDate(dateStr, full = false) {
        const date = new Date(dateStr);
        const now = new Date();
        const diff = now - date;
        
        if (!full && diff < 86400000) {
            if (diff < 3600000) {
                const mins = Math.floor(diff / 60000);
                return `${mins}m ago`;
            }
            const hours = Math.floor(diff / 3600000);
            return `${hours}h ago`;
        }
        
        return full ? date.toLocaleString() : date.toLocaleDateString();
    }
})();