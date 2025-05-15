document.addEventListener('DOMContentLoaded', function() {
    // Initialize Feather icons
    if (typeof feather !== 'undefined') {
        feather.replace();
    }

    // Check if user is already logged in
    const token = localStorage.getItem('access_token');
    if (token) {
        validateToken(token)
            .then(valid => {
                if (valid) {
                    // Redirect to dashboard if already logged in
                    window.location.href = '/dashboard.html';
                } else {
                    // Clear invalid token
                    localStorage.removeItem('access_token');
                    localStorage.removeItem('user_data');
                }
            })
            .catch(err => {
                console.error('Token validation error:', err);
                localStorage.removeItem('access_token');
                localStorage.removeItem('user_data');
            });
    }

    // Login form handler
    const loginForm = document.getElementById('loginForm');
    if (loginForm) {
        loginForm.addEventListener('submit', function(e) {
            e.preventDefault();
            loginUser();
        });
    }

    // Register form handler
    const registerForm = document.getElementById('registerForm');
    if (registerForm) {
        registerForm.addEventListener('submit', function(e) {
            e.preventDefault();
            registerUser();
        });
    }

    // OAuth login buttons
    const googleLoginBtn = document.getElementById('googleLoginBtn');
    if (googleLoginBtn) {
        googleLoginBtn.addEventListener('click', function() {
            window.location.href = '/api/auth/oauth/google';
        });
    }

    const facebookLoginBtn = document.getElementById('facebookLoginBtn');
    if (facebookLoginBtn) {
        facebookLoginBtn.addEventListener('click', function() {
            window.location.href = '/api/auth/oauth/facebook';
        });
    }

    // SAML login button
    const samlLoginBtn = document.getElementById('samlLoginBtn');
    if (samlLoginBtn) {
        samlLoginBtn.addEventListener('click', function() {
            window.location.href = '/api/auth/saml';
        });
    }
});

/**
 * Validate JWT token with the server
 */
function validateToken(token) {
    return fetch('/api/auth/me', {
        method: 'GET',
        headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
        }
    })
    .then(response => {
        if (!response.ok) {
            return false;
        }
        return response.json()
            .then(userData => {
                // Update stored user data
                localStorage.setItem('user_data', JSON.stringify(userData));
                return true;
            });
    })
    .catch(error => {
        console.error('Token validation error:', error);
        return false;
    });
}

/**
 * Login user with email and password
 */
function loginUser() {
    const email = document.getElementById('loginEmail').value;
    const password = document.getElementById('loginPassword').value;
    const alertElement = document.getElementById('loginAlert');

    // Basic validation
    if (!email || !password) {
        showAlert(alertElement, 'danger', 'Email and password are required');
        return;
    }

    // Clear previous alerts
    alertElement.style.display = 'none';

    // Send login request
    fetch('/api/auth/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({
            email: email,
            password: password
        })
    })
    .then(response => {
        if (!response.ok) {
            return response.json().then(err => {
                throw new Error(err.error || 'Login failed');
            });
        }
        return response.json();
    })
    .then(data => {
        // Store token and user data
        localStorage.setItem('access_token', data.access_token);
        localStorage.setItem('user_data', JSON.stringify(data.user));

        // Show success message
        showAlert(alertElement, 'success', 'Login successful! Redirecting...');

        // Redirect to dashboard after a short delay
        setTimeout(() => {
            window.location.href = '/dashboard.html';
        }, 1000);
    })
    .catch(error => {
        console.error('Login error:', error);
        showAlert(alertElement, 'danger', `Error: ${error.message}`);
    });
}

/**
 * Register a new user
 */
function registerUser() {
    const fullName = document.getElementById('registerFullName').value;
    const email = document.getElementById('registerEmail').value;
    const password = document.getElementById('registerPassword').value;
    const confirmPassword = document.getElementById('registerConfirmPassword').value;
    const alertElement = document.getElementById('registerAlert');

    // Basic validation
    if (!fullName || !email || !password || !confirmPassword) {
        showAlert(alertElement, 'danger', 'All fields are required');
        return;
    }

    if (password !== confirmPassword) {
        showAlert(alertElement, 'danger', 'Passwords do not match');
        return;
    }

    if (password.length < 8) {
        showAlert(alertElement, 'danger', 'Password must be at least 8 characters');
        return;
    }

    // Clear previous alerts
    alertElement.style.display = 'none';

    // Send registration request
    fetch('/api/auth/register', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({
            full_name: fullName,
            email: email,
            password: password,
            confirm_password: confirmPassword
        })
    })
    .then(response => {
        if (!response.ok) {
            return response.json().then(err => {
                throw new Error(err.error || 'Registration failed');
            });
        }
        return response.json();
    })
    .then(data => {
        // Store token and user data
        localStorage.setItem('access_token', data.access_token);
        localStorage.setItem('user_data', JSON.stringify(data.user));

        // Show success message
        showAlert(alertElement, 'success', 'Registration successful! Redirecting...');

        // Redirect to dashboard after a short delay
        setTimeout(() => {
            window.location.href = '/dashboard.html';
        }, 1000);
    })
    .catch(error => {
        console.error('Registration error:', error);
        showAlert(alertElement, 'danger', `Error: ${error.message}`);
    });
}

/**
 * Show alert message
 */
function showAlert(element, type, message) {
    element.className = `alert alert-${type}`;
    element.textContent = message;
    element.style.display = 'block';

    // Auto hide success alerts after 5 seconds
    if (type === 'success') {
        setTimeout(() => {
            element.style.display = 'none';
        }, 5000);
    }
}

/**
 * Logout user
 */
function logoutUser() {
    const token = localStorage.getItem('access_token');
    
    if (!token) {
        // If no token, just redirect to login
        window.location.href = '/api/auth/login';
        return;
    }

    // Call logout API
    fetch('/api/auth/logout', {
        method: 'POST',
        headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
        }
    })
    .then(response => {
        // Clear local storage regardless of response
        localStorage.removeItem('access_token');
        localStorage.removeItem('user_data');
        
        // Redirect to login page
        window.location.href = '/api/auth/login';
    })
    .catch(error => {
        console.error('Logout error:', error);
        // Still clear local storage and redirect
        localStorage.removeItem('access_token');
        localStorage.removeItem('user_data');
        window.location.href = '/api/auth/login';
    });
}

/**
 * Refresh the access token using refresh token
 */
function refreshToken() {
    return fetch('/api/auth/refresh', {
        method: 'POST',
        credentials: 'include', // Include cookies
        headers: {
            'Content-Type': 'application/json'
        }
    })
    .then(response => {
        if (!response.ok) {
            throw new Error('Failed to refresh token');
        }
        return response.json();
    })
    .then(data => {
        // Update stored access token
        localStorage.setItem('access_token', data.access_token);
        return data.access_token;
    });
}

/**
 * Handle API calls with automatic token refresh
 */
async function apiCall(url, options = {}) {
    const token = localStorage.getItem('access_token');
    
    if (!token) {
        throw new Error('No authentication token');
    }
    
    // Set default headers
    if (!options.headers) {
        options.headers = {};
    }
    
    options.headers['Authorization'] = `Bearer ${token}`;
    
    if (!options.headers['Content-Type'] && !options.formData) {
        options.headers['Content-Type'] = 'application/json';
    }
    
    // Make request
    let response = await fetch(url, options);
    
    // If unauthorized, try to refresh token
    if (response.status === 401) {
        try {
            const newToken = await refreshToken();
            
            // Update authorization header with new token
            options.headers['Authorization'] = `Bearer ${newToken}`;
            
            // Retry request with new token
            response = await fetch(url, options);
        } catch (error) {
            console.error('Token refresh failed:', error);
            
            // Clear tokens and redirect to login
            localStorage.removeItem('access_token');
            localStorage.removeItem('user_data');
            window.location.href = '/api/auth/login';
            
            throw new Error('Authentication failed');
        }
    }
    
    if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || 'API request failed');
    }
    
    return response.json();
}
