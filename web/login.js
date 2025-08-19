// Minimal login page script - NO application logic here
(function() {
    'use strict';
    
    // Get query parameters for any messages
    const urlParams = new URLSearchParams(window.location.search);
    const sessionExpired = urlParams.get('expired') === 'true';
    const loggedOut = urlParams.get('logout') === 'true';
    
    // Show message if needed
    if (sessionExpired || loggedOut) {
        const messageEl = document.getElementById('message');
        if (messageEl) {
            messageEl.classList.remove('hidden');
            if (sessionExpired) {
                messageEl.classList.add('bg-yellow-100', 'text-yellow-700');
                messageEl.textContent = 'Your session has expired. Please log in again.';
            } else if (loggedOut) {
                messageEl.classList.add('bg-green-100', 'text-green-700');
                messageEl.textContent = 'You have been logged out successfully.';
            }
        }
    }
    
    // Handle login form submission
    document.getElementById('login-form').addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const email = document.getElementById('email').value;
        const password = document.getElementById('password').value;
        
        try {
            const response = await fetch('/api/v1/login', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                credentials: 'include',
                body: JSON.stringify({ email, password })
            });
            
            if (response.ok) {
                // Clear password from memory
                document.getElementById('password').value = '';
                
                // Redirect to the authenticated app
                window.location.href = '/webmail/app.html';
            } else {
                const messageEl = document.getElementById('message');
                messageEl.classList.remove('hidden');
                messageEl.classList.add('bg-red-100', 'text-red-700');
                messageEl.textContent = 'Invalid email or password.';
                
                // Clear password field
                document.getElementById('password').value = '';
            }
        } catch (error) {
            const messageEl = document.getElementById('message');
            messageEl.classList.remove('hidden');
            messageEl.classList.add('bg-red-100', 'text-red-700');
            messageEl.textContent = 'Network error. Please try again.';
        }
    });
})();