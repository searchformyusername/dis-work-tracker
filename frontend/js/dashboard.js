let currentYear = new Date().getFullYear();
let incomeData = null;

document.addEventListener('DOMContentLoaded', () => {
    if (!isLoggedIn()) {
        window.location.href = 'index.html';
        return;
    }

    if (isAdmin()) {
        window.location.href = 'admin.html';
        return;
    }

    const user = getUser();
    document.getElementById('user-name').textContent = `Welcome, ${user.name}`;

    document.getElementById('income-form').addEventListener('submit', handleAddIncome);
    document.getElementById('year-select').addEventListener('change', handleYearChange);

    loadIncomeData();
});

async function loadIncomeData() {
    showLoading(true);

    try {
        incomeData = await api.get(`/income?year=${currentYear}`);
        renderIncomeData();
        populateYearSelect();
    } catch (error) {
        console.error('Failed to load income data:', error);
        showError('Failed to load income data');
    } finally {
        showLoading(false);
    }
}

function renderIncomeData() {
    if (!incomeData) return;

    document.getElementById('yearly-total').textContent = formatCurrency(incomeData.yearlySummary.totalIncome);

    const currentMonth = new Date().getMonth() + 1;
    const currentMonthData = incomeData.monthlySummary.find(m => m.month === currentMonth);
    document.getElementById('monthly-total').textContent = formatCurrency(currentMonthData ? currentMonthData.totalIncome : 0);

    document.getElementById('total-entries').textContent = incomeData.incomes.length;

    renderIncomeTable();
    renderMonthlySummary();
}

function renderIncomeTable() {
    const tbody = document.getElementById('income-tbody');
    const tableContainer = document.getElementById('income-table');
    const emptyState = document.getElementById('income-empty');

    if (incomeData.incomes.length === 0) {
        tableContainer.style.display = 'none';
        emptyState.style.display = 'block';
        return;
    }

    tableContainer.style.display = 'block';
    emptyState.style.display = 'none';

    tbody.innerHTML = incomeData.incomes.map(income => `
        <tr>
            <td>${formatDate(income.createdAt)}</td>
            <td><strong>${formatCurrency(income.money)}</strong></td>
            <td>${income.comment || '-'}</td>
            <td>${income.url ? `<a href="${income.url}" target="_blank" class="link">View</a>` : '-'}</td>
        </tr>
    `).join('');
}

function renderMonthlySummary() {
    const container = document.getElementById('monthly-summary');

    container.innerHTML = incomeData.monthlySummary.map(month => `
        <div class="month-item">
            <div class="month-name">${monthNames[month.month - 1]}</div>
            <div class="month-value">${formatCurrency(month.totalIncome)}</div>
        </div>
    `).join('');
}

function populateYearSelect() {
    const select = document.getElementById('year-select');
    const years = incomeData.years || [currentYear];

    select.innerHTML = years.map(year => `
        <option value="${year}" ${year === currentYear ? 'selected' : ''}>${year}</option>
    `).join('');
}

function handleYearChange(e) {
    currentYear = parseInt(e.target.value);
    loadIncomeData();
}

async function handleAddIncome(e) {
    e.preventDefault();
    const messageEl = document.getElementById('form-message');
    messageEl.textContent = '';
    messageEl.className = 'success-message';

    const money = parseFloat(document.getElementById('income-money').value);
    const comment = document.getElementById('income-comment').value;
    const url = document.getElementById('income-url').value;

    try {
        await api.post('/income', { money, comment, url });
        messageEl.textContent = 'Income added successfully!';
        
        document.getElementById('income-money').value = '';
        document.getElementById('income-comment').value = '';
        document.getElementById('income-url').value = '';

        loadIncomeData();
    } catch (error) {
        messageEl.textContent = error.message;
        messageEl.className = 'error-message';
    }
}

function showLoading(show) {
    document.getElementById('income-loading').style.display = show ? 'block' : 'none';
    if (show) {
        document.getElementById('income-table').style.display = 'none';
        document.getElementById('income-empty').style.display = 'none';
    }
}

function showError(message) {
    const tbody = document.getElementById('income-tbody');
    tbody.innerHTML = `<tr><td colspan="4" class="error-message">${message}</td></tr>`;
    document.getElementById('income-table').style.display = 'block';
}
