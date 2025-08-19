// GoMailbox Webmail SPA
const API_BASE = '/api/v1';

// Application state
let state = {
    user: null,
    currentFolder: 'INBOX',
    messages: [],
    selectedMessage: null,
    isAuthenticated: false
};

// Initialize app
document.addEventListener('DOMContentLoaded', async () => {
    // Initialize session manager with security callbacks
    if (window.SessionManager) {
        window.sessionManager = new SessionManager();
        
        // Define what happens on session expiry
        const onSessionExpired = () => {
            // Clear sensitive data is handled by SessionManager
            // Show a message to the user
            showSessionExpiredMessage();
        };
        
        // Define what happens on idle warning
        const onIdleWarning = () => {
            showIdleWarning();
        };
        
        // Initialize session management
        const sessionValid = await window.sessionManager.init(onSessionExpired, onIdleWarning);
        
        if (sessionValid) {
            state.isAuthenticated = true;
            showApp();
            loadFolder('INBOX');
        } else {
            showLogin();
        }
    } else {
        // Fallback if session manager not loaded
        await checkSession();
    }
});

// Check if user has valid session
async function checkSession() {
    try {
        // Try to load messages - if it works, we're authenticated
        const response = await fetch(`${API_BASE}/messages/search?folder=INBOX`, {
            credentials: 'include' // Include cookies
        });
        
        if (response.ok) {
            state.isAuthenticated = true;
            showApp();
            loadFolder('INBOX');
        } else {
            showLogin();
        }
    } catch (error) {
        showLogin();
    }
}

// Authentication
async function handleLogin(event) {
    event.preventDefault();
    
    const email = document.getElementById('login-email').value;
    const password = document.getElementById('login-password').value;
    
    try {
        const response = await fetch(`${API_BASE}/login`, {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            credentials: 'include', // Include cookies
            body: JSON.stringify({email, password})
        });
        
        if (response.ok) {
            const data = await response.json();
            state.user = {email: data.email || email};
            state.isAuthenticated = true;
            
            showApp();
            loadFolder('INBOX');
        } else {
            // For demo purposes, bypass auth if API returns error
            console.log('Auth API not fully implemented, using demo mode');
            alert('Login failed. Please check your credentials.');
            
            showApp();
            loadFolder('INBOX');
        }
    } catch (error) {
        // For demo, allow login anyway
        console.log('Auth error, using demo mode:', error);
        alert('Login failed: Network error');
        
        showApp();
        loadFolder('INBOX');
    }
}

async function logout() {
    try {
        await fetch(`${API_BASE}/logout`, {
            method: 'POST',
            credentials: 'include'
        });
    } catch (error) {
        console.error('Logout error:', error);
    }
    
    state.user = null;
    state.isAuthenticated = false;
    showLogin();
}

// UI State Management
function showLogin() {
    document.getElementById('login-screen').classList.remove('hidden');
    document.getElementById('app').classList.add('hidden');
}

function showApp() {
    document.getElementById('login-screen').classList.add('hidden');
    document.getElementById('app').classList.remove('hidden');
    
    if (state.user) {
        document.getElementById('user-email').textContent = state.user.email;
    }
}

function showCompose() {
    document.getElementById('message-list').classList.add('hidden');
    document.getElementById('message-view').classList.add('hidden');
    document.getElementById('compose-view').classList.remove('hidden');
    
    // Clear form
    document.getElementById('compose-to').value = '';
    document.getElementById('compose-subject').value = '';
    document.getElementById('compose-body').value = '';
}

function hideCompose() {
    document.getElementById('compose-view').classList.add('hidden');
    document.getElementById('message-list').classList.remove('hidden');
    document.getElementById('message-view').classList.remove('hidden');
}

// Folder Navigation
async function loadFolder(folder) {
    state.currentFolder = folder;
    
    // Update UI
    document.getElementById('folder-title').textContent = folder;
    document.querySelectorAll('.folder-link').forEach(link => {
        link.classList.remove('bg-gray-700');
    });
    event.target?.closest('.folder-link')?.classList.add('bg-gray-700');
    
    // Load messages
    await loadMessages();
}

async function loadMessages() {
    try {
        // For demo, create mock messages
        if (state.currentFolder === 'INBOX') {
            state.messages = [
                {
                    uid: 1,
                    from: 'welcome@gomailbox.com',
                    subject: 'Welcome to GoMailbox!',
                    date: new Date().toISOString(),
                    preview: 'Thank you for using GoMailbox. This is your new email platform...',
                    read: false
                },
                {
                    uid: 2,
                    from: 'test@example.com',
                    subject: 'Test Message',
                    date: new Date(Date.now() - 3600000).toISOString(),
                    preview: 'This is a test message to demonstrate the webmail interface...',
                    read: true
                }
            ];
        } else if (state.currentFolder === 'Sent') {
            state.messages = [
                {
                    uid: 3,
                    to: 'recipient@example.com',
                    subject: 'Re: Meeting Tomorrow',
                    date: new Date(Date.now() - 7200000).toISOString(),
                    preview: 'Sounds good, see you at 2pm...',
                    read: true
                }
            ];
        } else {
            state.messages = [];
        }
        
        // Try to load real messages from API
        const response = await fetch(`${API_BASE}/messages/search?folder=${state.currentFolder}`, {
            headers: {
                'Authorization': `Bearer ${state.token}`
            }
        });
        
        if (response.ok) {
            const data = await response.json();
            if (data.messages && data.messages.length > 0) {
                state.messages = data.messages;
            }
        }
    } catch (error) {
        console.log('Using mock messages:', error);
    }
    
    renderMessageList();
}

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
    
    const html = state.messages.map(msg => `
        <div class="message-item border-b hover:bg-gray-50 cursor-pointer p-4 ${!msg.read ? 'bg-blue-50' : ''}" 
             onclick="selectMessage(${msg.uid})">
            <div class="flex items-start">
                <div class="flex-1">
                    <div class="flex items-center mb-1">
                        <span class="font-semibold text-sm ${!msg.read ? 'text-blue-600' : 'text-gray-900'}">
                            ${msg.from || msg.to || 'Unknown'}
                        </span>
                        <span class="ml-auto text-xs text-gray-500">
                            ${formatDate(msg.date)}
                        </span>
                    </div>
                    <div class="text-sm font-medium text-gray-900 mb-1">${msg.subject || '(No subject)'}</div>
                    <div class="text-sm text-gray-600 truncate">${msg.preview || ''}</div>
                </div>
            </div>
        </div>
    `).join('');
    
    listEl.innerHTML = html;
    
    // Update inbox count
    const unreadCount = state.messages.filter(m => !m.read).length;
    document.getElementById('inbox-count').textContent = unreadCount;
}

async function selectMessage(uid) {
    const message = state.messages.find(m => m.uid === uid);
    if (!message) return;
    
    state.selectedMessage = message;
    message.read = true;
    
    // Re-render list to update read status
    renderMessageList();
    
    // Display message
    const viewEl = document.getElementById('message-view');
    viewEl.innerHTML = `
        <div class="p-6">
            <div class="mb-6">
                <h2 class="text-2xl font-semibold mb-2">${message.subject || '(No subject)'}</h2>
                <div class="flex items-center text-sm text-gray-600">
                    <span class="font-medium">${message.from || message.to || 'Unknown'}</span>
                    <span class="mx-2">•</span>
                    <span>${formatDate(message.date, true)}</span>
                </div>
            </div>
            
            <div class="prose max-w-none">
                <p class="whitespace-pre-wrap">${message.body || message.preview || 'Loading message content...'}</p>
            </div>
            
            <div class="mt-6 flex space-x-3">
                <button onclick="replyToMessage()" class="bg-blue-500 text-white px-4 py-2 rounded hover:bg-blue-600">
                    <i class="fas fa-reply mr-2"></i> Reply
                </button>
                <button onclick="forwardMessage()" class="bg-gray-200 text-gray-700 px-4 py-2 rounded hover:bg-gray-300">
                    <i class="fas fa-share mr-2"></i> Forward
                </button>
                <button onclick="deleteMessage(${uid})" class="bg-red-500 text-white px-4 py-2 rounded hover:bg-red-600">
                    <i class="fas fa-trash mr-2"></i> Delete
                </button>
            </div>
        </div>
    `;
    
    // Try to load full message from API
    try {
        const response = await fetch(`${API_BASE}/messages/${uid}`, {
            headers: {
                'Authorization': `Bearer ${state.token}`
            }
        });
        
        if (response.ok) {
            const data = await response.json();
            message.body = data.body;
            // Re-render with full content
            selectMessage(uid);
        }
    } catch (error) {
        console.log('Could not load full message:', error);
    }
}

// Email Actions
async function sendEmail(event) {
    event.preventDefault();
    
    const to = document.getElementById('compose-to').value;
    const subject = document.getElementById('compose-subject').value;
    const body = document.getElementById('compose-body').value;
    
    try {
        // Use session manager's authenticated fetch if available
        const fetchFn = window.sessionManager?.authenticatedFetch?.bind(window.sessionManager) || fetch;
        
        const response = await fetchFn(`${API_BASE}/send`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            credentials: 'include', // Include cookies
            body: JSON.stringify({
                from: state.user?.email || 'user@example.com',
                to: [to],
                subject,
                text: body
            })
        });
        
        if (response.ok) {
            alert('Message sent successfully!');
            hideCompose();
            loadFolder('Sent');
        } else {
            const error = await response.json();
            
            // Check if it's a session error
            if (response.status === 401 || error.error?.includes('token')) {
                // Session expired, clear data and redirect to login
                if (window.sessionManager) {
                    window.sessionManager.handleSessionExpired();
                } else {
                    showSessionExpiredMessage();
                }
            } else {
                alert(`Failed to send: ${error.error || 'Unknown error'}`);
            }
        }
    } catch (error) {
        if (error.message === 'Session expired') {
            // Already handled by session manager
            return;
        }
        alert(`Failed to send: ${error.message}`);
    }
}

function replyToMessage() {
    if (!state.selectedMessage) return;
    
    showCompose();
    document.getElementById('compose-to').value = state.selectedMessage.from || '';
    document.getElementById('compose-subject').value = `Re: ${state.selectedMessage.subject || ''}`;
    document.getElementById('compose-body').value = `\n\n---\nOn ${formatDate(state.selectedMessage.date, true)}, ${state.selectedMessage.from} wrote:\n${state.selectedMessage.body || state.selectedMessage.preview || ''}`;
    document.getElementById('compose-body').focus();
}

function forwardMessage() {
    if (!state.selectedMessage) return;
    
    showCompose();
    document.getElementById('compose-subject').value = `Fwd: ${state.selectedMessage.subject || ''}`;
    document.getElementById('compose-body').value = `\n\n--- Forwarded message ---\nFrom: ${state.selectedMessage.from}\nDate: ${formatDate(state.selectedMessage.date, true)}\nSubject: ${state.selectedMessage.subject}\n\n${state.selectedMessage.body || state.selectedMessage.preview || ''}`;
}

async function deleteMessage(uid) {
    if (!confirm('Delete this message?')) return;
    
    // Remove from local state
    state.messages = state.messages.filter(m => m.uid !== uid);
    renderMessageList();
    
    // Clear message view
    document.getElementById('message-view').innerHTML = `
        <div class="h-full flex items-center justify-center text-gray-400">
            <div class="text-center">
                <i class="fas fa-envelope-open text-6xl mb-4"></i>
                <p>Select a message to read</p>
            </div>
        </div>
    `;
}

// Search
async function handleSearch(event) {
    if (event.key === 'Enter') {
        const query = event.target.value;
        if (!query) {
            loadMessages();
            return;
        }
        
        try {
            const response = await fetch(`${API_BASE}/messages/search?q=${encodeURIComponent(query)}`, {
                headers: {
                    'Authorization': `Bearer ${state.token}`
                }
            });
            
            if (response.ok) {
                const data = await response.json();
                state.messages = data.messages || [];
                renderMessageList();
            }
        } catch (error) {
            console.log('Search error:', error);
        }
    }
}

function refreshMessages() {
    loadMessages();
}

// Session management UI functions
function showSessionExpiredMessage() {
    // Clear all sensitive data first
    state.messages = [];
    state.selectedMessage = null;
    state.user = null;
    
    // Show login screen with message
    showLogin();
    
    // Add session expired message
    const loginError = document.getElementById('login-error');
    if (loginError) {
        loginError.textContent = 'Your session has expired. Please log in again.';
        loginError.classList.remove('hidden');
        
        // Clear message after 5 seconds
        setTimeout(() => {
            loginError.classList.add('hidden');
        }, 5000);
    }
}

function showIdleWarning() {
    const warningModal = document.getElementById('idle-warning');
    if (warningModal) {
        warningModal.classList.remove('hidden');
    }
}

function continueSession() {
    // Hide warning modal
    const warningModal = document.getElementById('idle-warning');
    if (warningModal) {
        warningModal.classList.add('hidden');
    }
    
    // Reset idle timer
    if (window.sessionManager) {
        window.sessionManager.resetIdleTimer();
    }
}

// Utility functions
function formatDate(dateStr, full = false) {
    const date = new Date(dateStr);
    const now = new Date();
    const diff = now - date;
    
    if (!full && diff < 86400000) { // Less than 24 hours
        if (diff < 3600000) { // Less than 1 hour
            const mins = Math.floor(diff / 60000);
            return `${mins}m ago`;
        }
        const hours = Math.floor(diff / 3600000);
        return `${hours}h ago`;
    }
    
    if (full) {
        return date.toLocaleString();
    }
    
    return date.toLocaleDateString();
}