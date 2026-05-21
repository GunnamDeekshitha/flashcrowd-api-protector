// Initialize Chart.js
Chart.defaults.color = '#94a3b8';
Chart.defaults.font.family = "'Inter', sans-serif";

const ctx = document.getElementById('trafficChart').getContext('2d');
const trafficChart = new Chart(ctx, {
    type: 'line',
    data: {
        labels: Array(60).fill(''), // 60 seconds of history
        datasets: [
            {
                label: 'Allowed req/s',
                data: Array(60).fill(0),
                borderColor: '#10b981',
                backgroundColor: 'rgba(16, 185, 129, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
                pointRadius: 0
            },
            {
                label: 'Blocked req/s',
                data: Array(60).fill(0),
                borderColor: '#ef4444',
                backgroundColor: 'rgba(239, 68, 68, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
                pointRadius: 0
            }
        ]
    },
    options: {
        responsive: true,
        maintainAspectRatio: false,
        animation: { duration: 0 },
        scales: {
            y: {
                beginAtZero: true,
                grid: { color: 'rgba(255, 255, 255, 0.1)' }
            },
            x: {
                grid: { display: false }
            }
        },
        plugins: {
            legend: { position: 'top' }
        }
    }
});

// Add message to event log
function addLogEvent(message, type = 'normal') {
    const logContent = document.getElementById('log_content');
    const entry = document.createElement('div');
    entry.className = `log-entry ${type}`;
    
    const now = new Date();
    const timeStr = now.toTimeString().split(' ')[0];
    
    entry.innerText = `[${timeStr}] ${message}`;
    logContent.appendChild(entry);
    
    // Auto scroll to bottom
    logContent.scrollTop = logContent.scrollHeight;
    
    // Keep max 50 logs
    if (logContent.children.length > 50) {
        logContent.removeChild(logContent.firstChild);
    }
}

// Animate value changes
function animateValue(obj, start, end, duration) {
    let startTimestamp = null;
    const step = (timestamp) => {
        if (!startTimestamp) startTimestamp = timestamp;
        const progress = Math.min((timestamp - startTimestamp) / duration, 1);
        const ease = 1 - Math.pow(1 - progress, 4);
        obj.innerHTML = Math.floor(progress * (end - start) + start).toLocaleString();
        if (progress < 1) {
            window.requestAnimationFrame(step);
        }
    };
    window.requestAnimationFrame(step);
}

let lastMetrics = {
    total_requests: 0,
    allowed_requests: 0,
    blocked_requests: 0,
    active_limit_per_second: 50
};

let isFirstLoad = true;

async function fetchMetrics() {
    try {
        const response = await fetch('/metrics');
        if (!response.ok) return;
        const data = await response.json();

        // Calculate RPS
        const totalRPS = data.total_requests - lastMetrics.total_requests;
        const allowedRPS = data.allowed_requests - lastMetrics.allowed_requests;
        const blockedRPS = data.blocked_requests - lastMetrics.blocked_requests;

        // Only animate DOM if not first load, otherwise set immediately
        if (!isFirstLoad) {
            updateDOM('total_requests', lastMetrics.total_requests, data.total_requests);
            updateDOM('allowed_requests', lastMetrics.allowed_requests, data.allowed_requests);
            updateDOM('blocked_requests', lastMetrics.blocked_requests, data.blocked_requests);
            updateDOM('active_limit', lastMetrics.active_limit_per_second, data.active_limit_per_second);
            
            document.getElementById('total_rps').innerText = `+${totalRPS.toLocaleString()} req/s`;
            document.getElementById('allowed_rps').innerText = `+${allowedRPS.toLocaleString()} req/s`;
            document.getElementById('blocked_rps').innerText = `+${blockedRPS.toLocaleString()} req/s`;
            
            document.getElementById('memory_usage').innerText = data.memory_mb.toFixed(2);
            
            // Update Chart
            trafficChart.data.datasets[0].data.push(allowedRPS);
            trafficChart.data.datasets[0].data.shift();
            trafficChart.data.datasets[1].data.push(blockedRPS);
            trafficChart.data.datasets[1].data.shift();
            trafficChart.update();
        }

        // Event Logging Logic
        if (!isFirstLoad && lastMetrics.active_limit_per_second !== data.active_limit_per_second) {
            if (data.active_limit_per_second < 50) {
                addLogEvent(`SPIKE DETECTED: Clamping active limits to ${data.active_limit_per_second} req/s`, 'danger');
            } else {
                addLogEvent(`TRAFFIC NORMAL: Restoring limits to ${data.active_limit_per_second} req/s`, 'success');
            }
        }

        lastMetrics = data;
        isFirstLoad = false;

        // Dynamic styling for active limit and global attack state
        const limitEl = document.getElementById('active_limit');
        const statusEl = document.querySelector('.status');
        if (data.active_limit_per_second < 50) {
            limitEl.classList.remove('text-highlight');
            limitEl.classList.add('text-danger');
            limitEl.parentElement.classList.remove('highlight');
            limitEl.parentElement.classList.add('danger');
            limitEl.nextElementSibling.innerText = "THROTTLED: Protecting Backend";
            
            document.body.classList.add('under-attack');
            statusEl.classList.add('danger');
            statusEl.innerHTML = '<span class="indicator active" style="background-color: var(--danger)"></span> ⚠️ SYSTEM UNDER HEAVY LOAD';
        } else {
            limitEl.classList.add('text-highlight');
            limitEl.classList.remove('text-danger');
            limitEl.parentElement.classList.add('highlight');
            limitEl.parentElement.classList.remove('danger');
            limitEl.nextElementSibling.innerText = "NORMAL: Requests per second per client";
            
            document.body.classList.remove('under-attack');
            statusEl.classList.remove('danger');
            statusEl.innerHTML = '<span class="indicator active"></span> System Online';
        }

    } catch (error) {
        console.error("Error fetching metrics:", error);
    }
}

function updateDOM(id, oldValue, newValue) {
    if (oldValue !== newValue) {
        const el = document.getElementById(id);
        animateValue(el, oldValue, newValue, 800);
    }
}

async function resetMetrics() {
    try {
        await fetch('/api/reset', { method: 'POST' });
        lastMetrics.total_requests = 0;
        lastMetrics.allowed_requests = 0;
        lastMetrics.blocked_requests = 0;
        document.getElementById('total_requests').innerText = "0";
        document.getElementById('allowed_requests').innerText = "0";
        document.getElementById('blocked_requests').innerText = "0";
        
        document.getElementById('total_rps').innerText = "+0 req/s";
        document.getElementById('allowed_rps').innerText = "+0 req/s";
        document.getElementById('blocked_rps').innerText = "+0 req/s";
        
        trafficChart.data.datasets[0].data = Array(60).fill(0);
        trafficChart.data.datasets[1].data = Array(60).fill(0);
        trafficChart.update();
        
        addLogEvent("System metrics manually reset.", "normal");
    } catch (error) {
        console.error("Error resetting metrics:", error);
    }
}

// Initialize system log
addLogEvent("System initialized and listening for traffic...", "normal");

// Fetch metrics every 1 second
setInterval(fetchMetrics, 1000);
fetchMetrics();
