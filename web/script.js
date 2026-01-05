// Auth State Management
const Auth = {
    getToken: () => localStorage.getItem('luhud_token'),
    getUser: () => JSON.parse(localStorage.getItem('luhud_user')),
    isLoggedIn: () => !!localStorage.getItem('luhud_token'),
    logout: () => {
        localStorage.removeItem('luhud_token');
        localStorage.removeItem('luhud_user');
        window.location.href = 'index.html';
    }
};

// Update UI based on auth status
function updateAuthUI() {
    const navActions = document.querySelector('.nav-actions');
    const heroCta = document.querySelector('.hero-cta');
    const heroNote = document.querySelector('.hero-note');
    const navLinks = document.querySelector('.nav-links');
    
    if (Auth.isLoggedIn()) {
        const user = Auth.getUser();
        if (navActions) {
            navActions.innerHTML = `
                <div style="display: flex; align-items: center; gap: 1rem;">
                    <span class="user-greeting" style="font-size: 0.875rem; color: var(--color-text-secondary); display: none; @media (min-width: 768px) { display: block; }">Hi, ${user.full_name.split(' ')[0]}</span>
                    <button class="btn btn-secondary" onclick="Auth.logout()">Sign Out</button>
                    <button class="btn btn-primary" onclick="window.location.href='dashboard.html'">Dashboard</button>
                </div>
            `;
        }
        
        if (heroCta) {
            heroCta.innerHTML = `
                <button class="btn btn-primary btn-large" style="width: 100%" onclick="window.location.href='dashboard.html'">Go to your Dashboard</button>
            `;
        }
        
        if (heroNote) {
            heroNote.style.display = 'none';
        }

        // Add dashboard link to nav if not exists
        if (navLinks && !navLinks.querySelector('a[href="dashboard.html"]')) {
            const dashLink = document.createElement('a');
            dashLink.href = 'dashboard.html';
            dashLink.className = 'nav-link';
            dashLink.textContent = 'Dashboard';
            navLinks.appendChild(dashLink);
        }
    }
}

// Chart animation for dashboard preview
function initUptimeChart() {
    const canvas = document.getElementById('uptimeChart');
    if (!canvas) return;
    
    const ctx = canvas.getContext('2d');
    canvas.width = canvas.offsetWidth;
    canvas.height = canvas.offsetHeight;
    
    const dataPoints = Array.from({ length: 24 }, () => Math.random() * 40 + 60);
    const maxValue = 100;
    const padding = 20;
    const barWidth = (canvas.width - padding * 2) / dataPoints.length;
    
    function drawChart() {
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        
        // Draw grid lines
        ctx.strokeStyle = 'rgba(99, 102, 241, 0.1)';
        ctx.lineWidth = 1;
        for (let i = 0; i <= 4; i++) {
            const y = padding + (canvas.height - padding * 2) * (i / 4);
            ctx.beginPath();
            ctx.moveTo(padding, y);
            ctx.lineTo(canvas.width - padding, y);
            ctx.stroke();
        }
        
        // Draw bars (latency/uptime simulation)
        dataPoints.forEach((value, index) => {
            const x = padding + index * barWidth;
            const barHeight = ((canvas.height - padding * 2) * value) / maxValue;
            const y = canvas.height - padding - barHeight;
            
            const gradient = ctx.createLinearGradient(0, y, 0, canvas.height - padding);
            gradient.addColorStop(0, 'rgba(99, 102, 241, 0.6)');
            gradient.addColorStop(1, 'rgba(139, 92, 246, 0.2)');
            
            ctx.fillStyle = gradient;
            ctx.fillRect(x, y, barWidth - 4, barHeight);
        });
    }
    
    drawChart();
}

// Smooth scroll for navigation links
function initSmoothScroll() {
    document.querySelectorAll('a[href^="#"]').forEach(anchor => {
        anchor.addEventListener('click', function (e) {
            if (this.getAttribute('href') === '#') return;
            e.preventDefault();
            const target = document.querySelector(this.getAttribute('href'));
            if (target) {
                const offsetTop = target.offsetTop - 80;
                window.scrollTo({
                    top: offsetTop,
                    behavior: 'smooth'
                });
            }
        });
    });
}

// Navbar scroll effect
function initNavbarScroll() {
    const navbar = document.querySelector('.navbar');
    if (!navbar) return;
    
    window.addEventListener('scroll', () => {
        if (window.pageYOffset > 50) {
            navbar.style.background = 'rgba(10, 10, 15, 0.95)';
            navbar.style.boxShadow = '0 10px 30px -10px rgba(0,0,0,0.5)';
        } else {
            navbar.style.background = 'rgba(10, 10, 15, 0.8)';
            navbar.style.boxShadow = 'none';
        }
    });
}

// Scroll Animations
function initScrollAnimations() {
    const observer = new IntersectionObserver((entries) => {
        entries.forEach(entry => {
            if (entry.isIntersecting) {
                entry.target.classList.add('visible');
            }
        });
    }, { threshold: 0.1 });

    document.querySelectorAll('.feature-card, .monitoring-card, .dashboard-card').forEach(el => {
        observer.observe(el);
    });
}

// Initialize everything
document.addEventListener('DOMContentLoaded', () => {
    updateAuthUI();
    initUptimeChart();
    initSmoothScroll();
    initNavbarScroll();
    initScrollAnimations();
    
    // Check if redirect from register
    const urlParams = new URLSearchParams(window.location.search);
    if (urlParams.has('registered')) {
        const errBox = document.getElementById('errorMessage');
        if (errBox) {
            errBox.textContent = 'Registration successful! Please sign in.';
            errBox.style.background = 'rgba(16, 185, 129, 0.1)';
            errBox.style.borderColor = 'rgba(16, 185, 129, 0.3)';
            errBox.style.color = '#34d399';
            errBox.style.display = 'block';
        }
    }
});
