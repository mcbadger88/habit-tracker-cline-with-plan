// Global variables
let habits = [];
let categories = [];
let currentEditingHabit = null;

// API functions
const API = {
    async get(url) {
        const response = await fetch(url);
        if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
        return response.json();
    },

    async post(url, data) {
        const response = await fetch(url, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
        return response.json();
    },

    async put(url, data) {
        const response = await fetch(url, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
        return response.json();
    },

    async delete(url) {
        const response = await fetch(url, { method: 'DELETE' });
        if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
        return response.json();
    }
};

// Utility functions
function showMessage(message, type = 'success') {
    const messageDiv = document.createElement('div');
    messageDiv.className = `message ${type}`;
    messageDiv.textContent = message;
    
    const container = document.querySelector('.container');
    container.insertBefore(messageDiv, container.firstChild);
    
    setTimeout(() => messageDiv.remove(), 3000);
}

function formatDate(date) {
    return new Date(date).toLocaleDateString();
}

function getTodayString() {
    return new Date().toISOString().split('T')[0];
}

function isCompletedToday(habit) {
    const today = getTodayString();
    return habit.completions && habit.completions.some(completion => 
        completion.completed_date.startsWith(today)
    );
}

// Dashboard functions
async function loadDashboard() {
    try {
        const data = await API.get('/api/dashboard');
        document.getElementById('total-habits').textContent = data.total_habits || 0;
        document.getElementById('completed-today').textContent = data.completed_today || 0;
        document.getElementById('total-streak').textContent = data.total_streak || 0;
        document.getElementById('completion-rate').textContent = 
            `${Math.round(data.completion_rate || 0)}%`;
    } catch (error) {
        console.error('Error loading dashboard:', error);
    }
}

// Category functions
async function loadCategories() {
    try {
        categories = await API.get('/api/categories');
        populateCategorySelects();
    } catch (error) {
        console.error('Error loading categories:', error);
        showMessage('Error loading categories', 'error');
    }
}

function populateCategorySelects() {
    const selects = ['habit-category', 'edit-habit-category'];
    selects.forEach(selectId => {
        const select = document.getElementById(selectId);
        select.innerHTML = '<option value="">Select a category</option>';
        categories.forEach(category => {
            const option = document.createElement('option');
            option.value = category.id;
            option.textContent = category.name;
            select.appendChild(option);
        });
    });
}

// Habit functions
async function loadHabits() {
    try {
        habits = await API.get('/api/habits');
        renderHabits();
        loadDashboard();
    } catch (error) {
        console.error('Error loading habits:', error);
        showMessage('Error loading habits', 'error');
    }
}

function renderHabits() {
    const container = document.getElementById('habits-container');
    
    if (habits.length === 0) {
        container.innerHTML = `
            <div class="empty-state">
                <h3>No habits yet</h3>
                <p>Add your first habit above to get started!</p>
            </div>
        `;
        return;
    }

    container.innerHTML = habits.map(habit => createHabitCard(habit)).join('');
}

function createHabitCard(habit) {
    const completedToday = isCompletedToday(habit);
    const category = categories.find(c => c.id === habit.category_id);
    const weeklyProgress = getWeeklyProgress(habit);
    const progressPercentage = (weeklyProgress / habit.weekly_target) * 100;

    return `
        <div class="habit-card ${completedToday ? 'completed' : ''}" onclick="showHabitDetails(${habit.id})">
            <div class="habit-header">
                <div>
                    <div class="habit-name">${habit.name}</div>
                    ${category ? `<span class="habit-category" style="background-color: ${category.color}">${category.name}</span>` : ''}
                </div>
            </div>
            
            ${habit.description ? `<div class="habit-description">${habit.description}</div>` : ''}
            
            <div class="habit-progress">
                <div class="progress-bar">
                    <div class="progress-fill" style="width: ${Math.min(progressPercentage, 100)}%"></div>
                </div>
                <div class="progress-text">${weeklyProgress}/${habit.weekly_target} this week</div>
            </div>
            
            <div class="habit-stats">
                <div class="stat">
                    <div class="stat-value">${habit.completions ? habit.completions.length : 0}</div>
                    <div class="stat-label">Total</div>
                </div>
                <div class="stat">
                    <div class="stat-value">${getCurrentStreak(habit)}</div>
                    <div class="stat-label">Streak</div>
                </div>
                <div class="stat">
                    <div class="stat-value">${Math.round(progressPercentage)}%</div>
                    <div class="stat-label">Weekly</div>
                </div>
            </div>
            
            <div class="habit-actions" onclick="event.stopPropagation()">
                <button class="btn ${completedToday ? 'btn-secondary' : 'btn-success'} complete-btn" 
                        onclick="${completedToday ? `uncompleteHabit(${habit.id})` : `completeHabit(${habit.id})`}">
                    ${completedToday ? '✓ Completed' : 'Mark Complete'}
                </button>
            </div>
        </div>
    `;
}

function getWeeklyProgress(habit) {
    if (!habit.completions) return 0;
    
    const now = new Date();
    const weekStart = new Date(now);
    weekStart.setDate(now.getDate() - now.getDay());
    weekStart.setHours(0, 0, 0, 0);
    
    return habit.completions.filter(completion => {
        const completionDate = new Date(completion.completed_date);
        return completionDate >= weekStart;
    }).length;
}

function getCurrentStreak(habit) {
    if (!habit.completions || habit.completions.length === 0) return 0;
    
    const sortedCompletions = habit.completions
        .map(c => new Date(c.completed_date))
        .sort((a, b) => b - a);
    
    let streak = 0;
    let currentDate = new Date();
    currentDate.setHours(0, 0, 0, 0);
    
    // Check if today is completed
    const todayCompleted = sortedCompletions.some(date => 
        date.toDateString() === currentDate.toDateString()
    );
    
    if (!todayCompleted) {
        currentDate.setDate(currentDate.getDate() - 1);
    }
    
    for (const completionDate of sortedCompletions) {
        if (completionDate.toDateString() === currentDate.toDateString()) {
            streak++;
            currentDate.setDate(currentDate.getDate() - 1);
        } else {
            break;
        }
    }
    
    return streak;
}

async function completeHabit(habitId) {
    try {
        await API.post(`/api/habits/${habitId}/complete`, {
            date: getTodayString(),
            notes: ''
        });
        showMessage('Habit completed!');
        loadHabits();
    } catch (error) {
        console.error('Error completing habit:', error);
        showMessage('Error completing habit', 'error');
    }
}

async function uncompleteHabit(habitId) {
    try {
        await API.delete(`/api/habits/${habitId}/complete?date=${getTodayString()}`);
        showMessage('Habit uncompleted');
        loadHabits();
    } catch (error) {
        console.error('Error uncompleting habit:', error);
        showMessage('Error uncompleting habit', 'error');
    }
}

async function showHabitDetails(habitId) {
    try {
        const habit = await API.get(`/api/habits/${habitId}`);
        const stats = await API.get(`/api/habits/${habitId}/stats`);
        
        document.getElementById('modal-habit-name').textContent = habit.name;
        document.getElementById('modal-habit-stats').innerHTML = `
            <div class="habit-stats">
                <div class="stat">
                    <div class="stat-value">${stats.total_completions}</div>
                    <div class="stat-label">Total Completions</div>
                </div>
                <div class="stat">
                    <div class="stat-value">${stats.current_streak}</div>
                    <div class="stat-label">Current Streak</div>
                </div>
                <div class="stat">
                    <div class="stat-value">${stats.longest_streak}</div>
                    <div class="stat-label">Longest Streak</div>
                </div>
                <div class="stat">
                    <div class="stat-value">${Math.round(stats.completion_rate)}%</div>
                    <div class="stat-label">Completion Rate</div>
                </div>
            </div>
            <div class="habit-progress">
                <div class="progress-text">Weekly Progress: ${stats.weekly_progress}/${habit.weekly_target}</div>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: ${Math.min((stats.weekly_progress / habit.weekly_target) * 100, 100)}%"></div>
                </div>
            </div>
        `;
        
        currentEditingHabit = habit;
        document.getElementById('edit-habit-btn').onclick = () => showEditModal(habit);
        document.getElementById('delete-habit-btn').onclick = () => deleteHabit(habit.id);
        
        showModal('habit-modal');
    } catch (error) {
        console.error('Error loading habit details:', error);
        showMessage('Error loading habit details', 'error');
    }
}

function showEditModal(habit) {
    document.getElementById('edit-habit-name').value = habit.name;
    document.getElementById('edit-habit-description').value = habit.description || '';
    document.getElementById('edit-habit-category').value = habit.category_id;
    document.getElementById('edit-habit-target').value = habit.weekly_target;
    
    closeModal('habit-modal');
    showModal('edit-modal');
}

async function deleteHabit(habitId) {
    if (!confirm('Are you sure you want to delete this habit? This action cannot be undone.')) {
        return;
    }
    
    try {
        await API.delete(`/api/habits/${habitId}`);
        showMessage('Habit deleted successfully');
        closeModal('habit-modal');
        loadHabits();
    } catch (error) {
        console.error('Error deleting habit:', error);
        showMessage('Error deleting habit', 'error');
    }
}

// Modal functions
function showModal(modalId) {
    document.getElementById(modalId).style.display = 'block';
}

function closeModal(modalId) {
    document.getElementById(modalId).style.display = 'none';
}

// Form handlers
async function handleAddHabit(event) {
    event.preventDefault();
    
    const formData = new FormData(event.target);
    const habitData = {
        name: formData.get('name'),
        description: formData.get('description'),
        category_id: parseInt(formData.get('category_id')),
        weekly_target: parseInt(formData.get('weekly_target'))
    };
    
    try {
        await API.post('/api/habits', habitData);
        showMessage('Habit added successfully!');
        event.target.reset();
        loadHabits();
    } catch (error) {
        console.error('Error adding habit:', error);
        showMessage('Error adding habit', 'error');
    }
}

async function handleEditHabit(event) {
    event.preventDefault();
    
    if (!currentEditingHabit) return;
    
    const formData = new FormData(event.target);
    const habitData = {
        name: formData.get('name'),
        description: formData.get('description'),
        category_id: parseInt(formData.get('category_id')),
        weekly_target: parseInt(formData.get('weekly_target'))
    };
    
    try {
        await API.put(`/api/habits/${currentEditingHabit.id}`, habitData);
        showMessage('Habit updated successfully!');
        closeModal('edit-modal');
        loadHabits();
    } catch (error) {
        console.error('Error updating habit:', error);
        showMessage('Error updating habit', 'error');
    }
}

// Event listeners
document.addEventListener('DOMContentLoaded', function() {
    // Load initial data
    loadCategories();
    loadHabits();
    
    // Form event listeners
    document.getElementById('add-habit-form').addEventListener('submit', handleAddHabit);
    document.getElementById('edit-habit-form').addEventListener('submit', handleEditHabit);
    
    // Modal event listeners
    document.querySelectorAll('.close').forEach(closeBtn => {
        closeBtn.addEventListener('click', function() {
            const modal = this.closest('.modal');
            modal.style.display = 'none';
        });
    });
    
    // Close modal when clicking outside
    window.addEventListener('click', function(event) {
        if (event.target.classList.contains('modal')) {
            event.target.style.display = 'none';
        }
    });
});
