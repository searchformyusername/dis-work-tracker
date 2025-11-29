let usersData = [];
let chartData = [];
let incomeChart = null;
let currentUserId = null;

document.addEventListener('DOMContentLoaded', () => {
    if (!isLoggedIn()) {
        window.location.href = 'index.html';
        return;
    }

    if (!isAdmin()) {
        window.location.href = 'dashboard.html';
        return;
    }

    const user = getUser();
    document.getElementById('user-name').textContent = `Welcome, ${user.name}`;

    loadAdminData();
});

async function loadAdminData() {
    showUsersLoading(true);

    try {
        const [users, dashboard] = await Promise.all([
            api.get('/admin/users'),
            api.get('/admin/dashboard')
        ]);

        usersData = users || [];
        chartData = dashboard || [];

        renderStats();
        renderUsersList();
        renderChart();
    } catch (error) {
        console.error('Failed to load admin data:', error);
    } finally {
        showUsersLoading(false);
    }
}

function renderStats() {
    let totalRevenue = 0;
    let pendingPayments = 0;
    let receivedPayments = 0;

    usersData.forEach(user => {
        totalRevenue += user.twentyFivePct || 0;
        pendingPayments += user.pendingPayment || 0;
        receivedPayments += user.receivedPayment || 0;
    });

    document.getElementById('total-users').textContent = usersData.length;
    document.getElementById('total-revenue').textContent = formatCurrency(totalRevenue);
    document.getElementById('pending-payments').textContent = formatCurrency(pendingPayments);
    document.getElementById('received-payments').textContent = formatCurrency(receivedPayments);
}

function renderUsersList() {
    const container = document.getElementById('users-list');
    const emptyState = document.getElementById('users-empty');

    if (usersData.length === 0) {
        container.style.display = 'none';
        emptyState.style.display = 'block';
        return;
    }

    container.style.display = 'grid';
    emptyState.style.display = 'none';

    container.innerHTML = usersData.map(user => `
        <div class="user-item" onclick="viewUserIncome('${user.id}')">
            <div class="user-info">
                <h4>${user.name}</h4>
                <p>${user.email}</p>
            </div>
            <div class="user-stats">
                <div class="amount">${formatCurrency(user.twentyFivePct || 0)}</div>
                <div class="pending">Pending: ${formatCurrency(user.pendingPayment || 0)}</div>
            </div>
        </div>
    `).join('');
}

function renderChart() {
    const ctx = document.getElementById('income-chart').getContext('2d');

    const sortedData = chartData.sort((a, b) => {
        if (a.year !== b.year) return a.year - b.year;
        return a.month - b.month;
    });

    const labels = sortedData.map(d => `${d.monthName} ${d.year}`);
    const totals = sortedData.map(d => d.total);

    const userNames = new Set();
    sortedData.forEach(d => {
        if (d.userData) {
            d.userData.forEach(u => userNames.add(u.userName));
        }
    });

    const colors = [
        '#6366f1', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6',
        '#06b6d4', '#ec4899', '#84cc16', '#f97316', '#14b8a6'
    ];

    const datasets = [{
        label: 'Total 25%',
        data: totals,
        borderColor: '#6366f1',
        backgroundColor: 'rgba(99, 102, 241, 0.1)',
        fill: true,
        tension: 0.4,
        borderWidth: 3
    }];

    let colorIndex = 1;
    userNames.forEach(userName => {
        const userData = sortedData.map(d => {
            const userEntry = d.userData?.find(u => u.userName === userName);
            return userEntry ? userEntry.twentyFivePct : 0;
        });

        datasets.push({
            label: userName,
            data: userData,
            borderColor: colors[colorIndex % colors.length],
            backgroundColor: 'transparent',
            tension: 0.4,
            borderWidth: 2
        });
        colorIndex++;
    });

    if (incomeChart) {
        incomeChart.destroy();
    }

    incomeChart = new Chart(ctx, {
        type: 'line',
        data: {
            labels: labels,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: 'top',
                },
                tooltip: {
                    callbacks: {
                        label: function(context) {
                            return `${context.dataset.label}: ${formatCurrency(context.raw)}`;
                        }
                    }
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    ticks: {
                        callback: function(value) {
                            return formatCurrency(value);
                        }
                    }
                }
            }
        }
    });
}

async function viewUserIncome(userId) {
    currentUserId = userId;
    document.getElementById('admin-main').style.display = 'none';
    document.getElementById('user-detail').style.display = 'block';

    showUserIncomeLoading(true);

    try {
        const data = await api.get(`/admin/users/${userId}/income`);
        renderUserDetail(data);
    } catch (error) {
        console.error('Failed to load user income:', error);
    } finally {
        showUserIncomeLoading(false);
    }
}

function renderUserDetail(data) {
    document.getElementById('user-detail-title').textContent = `${data.user.name}'s Income`;
    document.getElementById('user-total-income').textContent = formatCurrency(data.totalIncome);
    document.getElementById('user-25-percent').textContent = formatCurrency(data.twentyFivePct);
    document.getElementById('user-pending').textContent = formatCurrency(data.pendingPayment);
    document.getElementById('user-taken').textContent = formatCurrency(data.paymentTaken);

    const tbody = document.getElementById('user-income-tbody');
    const tableContainer = document.getElementById('user-income-table');
    const emptyState = document.getElementById('user-income-empty');

    if (!data.incomes || data.incomes.length === 0) {
        tableContainer.style.display = 'none';
        emptyState.style.display = 'block';
        return;
    }

    tableContainer.style.display = 'block';
    emptyState.style.display = 'none';

    tbody.innerHTML = data.incomes.map(income => `
        <tr>
            <td>${formatDate(income.createdAt)}</td>
            <td><strong>${formatCurrency(income.money)}</strong></td>
            <td><span class="badge badge-primary">${formatCurrency(income.twentyFivePct)}</span></td>
            <td>${income.comment || '-'}</td>
            <td>${income.url ? `<a href="${income.url}" target="_blank" class="link">View</a>` : '-'}</td>
            <td>
                <span class="badge ${income.received ? 'badge-success' : 'badge-warning'}">
                    ${income.received ? 'Payment Taken' : 'Pending Payment'}
                </span>
            </td>
            <td>
                <input type="checkbox" 
                       class="toggle-checkbox" 
                       ${income.received ? 'checked' : ''} 
                       onchange="toggleReceived('${income.id}')"
                       title="${income.received ? 'Mark as pending' : 'Mark as received'}">
            </td>
        </tr>
    `).join('');
}

async function toggleReceived(incomeId) {
    try {
        await api.patch(`/admin/income/${incomeId}/received`);
        viewUserIncome(currentUserId);
        loadAdminData();
    } catch (error) {
        console.error('Failed to toggle received status:', error);
        alert('Failed to update payment status');
    }
}

function showMainView() {
    document.getElementById('admin-main').style.display = 'block';
    document.getElementById('user-detail').style.display = 'none';
    currentUserId = null;
}

function showUsersLoading(show) {
    document.getElementById('users-loading').style.display = show ? 'block' : 'none';
    if (show) {
        document.getElementById('users-list').style.display = 'none';
        document.getElementById('users-empty').style.display = 'none';
    }
}

function showUserIncomeLoading(show) {
    document.getElementById('user-income-loading').style.display = show ? 'block' : 'none';
    if (show) {
        document.getElementById('user-income-table').style.display = 'none';
        document.getElementById('user-income-empty').style.display = 'none';
    }
}
