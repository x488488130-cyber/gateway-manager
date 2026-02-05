const API_BASE = window.location.origin;

// Redirect if already logged in
if (localStorage.getItem('auth_token')) {
    window.location.href = '/dashboard/';
}

document.getElementById('login-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    const errorMsg = document.getElementById('error-message');
    const submitBtn = e.target.querySelector('button[type="submit"]');
    
    // Reset error state
    errorMsg.classList.add('hidden');
    submitBtn.disabled = true;
    submitBtn.innerHTML = '<i class="fas fa-spinner fa-spin"></i> Signing in...';
    
    try {
        const response = await fetch(`${API_BASE}/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            throw new Error('Login failed');
        }
        
        const result = await response.json();
        
        // Store auth data
        localStorage.setItem('auth_token', result.token);
        localStorage.setItem('user_info', JSON.stringify(result.user));
        
        // Redirect
        window.location.href = '/dashboard/';
        
    } catch (error) {
        console.error('Login error:', error);
        errorMsg.classList.remove('hidden');
        submitBtn.disabled = false;
        submitBtn.textContent = 'Sign in';
    }
});