// ============================================================================
// TASK AGENT DESKTOP - FRONTEND JAVASCRIPT
// ============================================================================
//
// JAVASCRIPT LEARNING: Wails Bindings
// Wails automatically generates JavaScript bindings for all exported Go methods.
// These are imported from the wailsjs folder and return Promises.
//
// Example:
//   Go:   func (a *App) GetTasks() ([]Task, error)
//   JS:   await GetTasks()  → returns array of tasks
//
// ============================================================================

// Import Wails-generated Go bindings
import { GetTasks, CreateTask, ToggleTaskComplete, DeleteTask, GetImportantTasks } from '../wailsjs/go/main/App';
import { GetFlashCards, CreateFlashCard, DeleteFlashCard, GetTopics, TestNotification } from '../wailsjs/go/main/App';

// ============================================================================
// STATE MANAGEMENT
// ============================================================================

let flashCards = [];
let currentCardIndex = 0;

// ============================================================================
// INITIALIZATION
// ============================================================================

document.addEventListener('DOMContentLoaded', () => {
    console.log('Task Agent Desktop loaded!');
    
    // Initialize tabs
    initTabs();
    
    // Initialize modals
    initModals();
    
    // Initialize flash cards
    initFlashCards();
    
    // Initialize forms
    initForms();
    
    // Load initial data
    loadTasks();
    loadTopics();
    loadFlashCards('');
});

// ============================================================================
// TAB NAVIGATION
// ============================================================================

function initTabs() {
    const tabs = document.querySelectorAll('.tab');
    
    tabs.forEach(tab => {
        tab.addEventListener('click', () => {
            // Remove active from all tabs
            tabs.forEach(t => t.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
            
            // Add active to clicked tab
            tab.classList.add('active');
            const tabId = tab.dataset.tab + '-tab';
            document.getElementById(tabId).classList.add('active');
            
            // Reload data for specific tabs
            if (tab.dataset.tab === 'important') {
                loadImportantTasks();
            }
        });
    });
}

// ============================================================================
// MODAL HANDLING
// ============================================================================

function initModals() {
    const modal = document.getElementById('add-task-modal');
    const addBtn = document.getElementById('add-task-btn');
    const closeBtn = modal.querySelector('.close');
    
    addBtn.addEventListener('click', () => modal.classList.add('show'));
    closeBtn.addEventListener('click', () => modal.classList.remove('show'));
    
    // Close on outside click
    modal.addEventListener('click', (e) => {
        if (e.target === modal) modal.classList.remove('show');
    });
}

// ============================================================================
// TASK FUNCTIONS
// ============================================================================

async function loadTasks() {
    try {
        const tasks = await GetTasks();
        renderTasks(tasks || []);
    } catch (error) {
        console.error('Failed to load tasks:', error);
        renderTasks([]);
    }
}

function renderTasks(tasks) {
    const taskList = document.getElementById('task-list');
    
    if (tasks.length === 0) {
        taskList.innerHTML = `
            <div class="empty-state">
                <div class="icon">📋</div>
                <p>No tasks yet. Click "Add Task" to create one!</p>
            </div>
        `;
        return;
    }
    
    taskList.innerHTML = tasks.map(task => `
        <div class="task-item ${task.isCompleted ? 'completed' : ''}">
            <input type="checkbox" class="task-checkbox" 
                   ${task.isCompleted ? 'checked' : ''} 
                   onchange="toggleTask(${task.id})">
            <div class="task-content">
                <div class="task-title">${escapeHtml(task.title)}</div>
                ${task.description ? `<div class="task-desc">${escapeHtml(task.description)}</div>` : ''}
            </div>
            <div class="task-badges">
                ${task.isImportant ? '<span class="badge">⭐ Important</span>' : ''}
            </div>
            <div class="task-actions">
                <button class="btn btn-danger" onclick="deleteTask(${task.id})">✕</button>
            </div>
        </div>
    `).join('');
}

async function loadImportantTasks() {
    try {
        const tasks = await GetImportantTasks();
        renderImportantTasks(tasks || []);
    } catch (error) {
        console.error('Failed to load important tasks:', error);
        renderImportantTasks([]);
    }
}

function renderImportantTasks(tasks) {
    const taskList = document.getElementById('important-task-list');
    
    if (tasks.length === 0) {
        taskList.innerHTML = `
            <div class="empty-state">
                <div class="icon">⭐</div>
                <p>No important tasks. Mark a task as important to see it here!</p>
            </div>
        `;
        return;
    }
    
    taskList.innerHTML = tasks.map(task => `
        <div class="task-item">
            <input type="checkbox" class="task-checkbox" onchange="toggleTask(${task.id})">
            <div class="task-content">
                <div class="task-title">${escapeHtml(task.title)}</div>
                ${task.description ? `<div class="task-desc">${escapeHtml(task.description)}</div>` : ''}
            </div>
            <div class="task-badges">
                <span class="badge">⭐ Important</span>
            </div>
        </div>
    `).join('');
}

// Make functions available globally for onclick handlers
window.toggleTask = async function(id) {
    try {
        await ToggleTaskComplete(id);
        loadTasks();
        loadImportantTasks();
    } catch (error) {
        console.error('Failed to toggle task:', error);
    }
};

window.deleteTask = async function(id) {
    if (!confirm('Delete this task?')) return;
    
    try {
        await DeleteTask(id);
        loadTasks();
        loadImportantTasks();
    } catch (error) {
        console.error('Failed to delete task:', error);
    }
};

// ============================================================================
// FLASH CARD FUNCTIONS
// ============================================================================

function initFlashCards() {
    const card = document.getElementById('flashcard');
    const prevBtn = document.getElementById('prev-card');
    const nextBtn = document.getElementById('next-card');
    const topicSelect = document.getElementById('topic-select');
    const testNotifBtn = document.getElementById('test-notification');
    
    // Flip card on click
    card.addEventListener('click', () => {
        card.classList.toggle('flipped');
    });
    
    // Navigation
    prevBtn.addEventListener('click', () => {
        if (currentCardIndex > 0) {
            currentCardIndex--;
            displayCard();
        }
    });
    
    nextBtn.addEventListener('click', () => {
        if (currentCardIndex < flashCards.length - 1) {
            currentCardIndex++;
            displayCard();
        }
    });
    
    // Topic filter
    topicSelect.addEventListener('change', () => {
        loadFlashCards(topicSelect.value);
    });
    
    // Test notification
    testNotifBtn.addEventListener('click', async () => {
        await TestNotification();
    });
}

async function loadTopics() {
    try {
        const topics = await GetTopics();
        const select = document.getElementById('topic-select');
        
        select.innerHTML = '<option value="">All Topics</option>' +
            (topics || []).map(t => `<option value="${escapeHtml(t)}">${escapeHtml(t)}</option>`).join('');
    } catch (error) {
        console.error('Failed to load topics:', error);
    }
}

async function loadFlashCards(topic) {
    try {
        flashCards = await GetFlashCards(topic) || [];
        currentCardIndex = 0;
        displayCard();
    } catch (error) {
        console.error('Failed to load flash cards:', error);
        flashCards = [];
        displayCard();
    }
}

function displayCard() {
    const card = document.getElementById('flashcard');
    const topicEl = document.getElementById('card-topic');
    const questionEl = document.getElementById('card-question');
    const answerEl = document.getElementById('card-answer');
    const counterEl = document.getElementById('card-counter');
    
    // Reset flip state
    card.classList.remove('flipped');
    
    if (flashCards.length === 0) {
        topicEl.textContent = 'No Cards';
        questionEl.textContent = 'No flash cards available';
        answerEl.textContent = 'Add some cards to get started!';
        counterEl.textContent = '0 / 0';
        return;
    }
    
    const currentCard = flashCards[currentCardIndex];
    topicEl.textContent = currentCard.topic;
    questionEl.textContent = currentCard.question;
    answerEl.textContent = currentCard.answer;
    counterEl.textContent = `${currentCardIndex + 1} / ${flashCards.length}`;
}

// ============================================================================
// FORM HANDLING
// ============================================================================

function initForms() {
    // Add Task Form
    const taskForm = document.getElementById('add-task-form');
    taskForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const title = document.getElementById('task-title').value;
        const description = document.getElementById('task-desc').value;
        const isImportant = document.getElementById('task-important').checked;
        
        try {
            await CreateTask(title, description, isImportant);
            
            // Reset form and close modal
            taskForm.reset();
            document.getElementById('add-task-modal').classList.remove('show');
            
            // Reload tasks
            loadTasks();
        } catch (error) {
            console.error('Failed to create task:', error);
            alert('Failed to create task. Please try again.');
        }
    });
    
    // Add Card Form
    const cardForm = document.getElementById('add-card-form');
    cardForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const topic = document.getElementById('card-topic-input').value;
        const question = document.getElementById('card-question-input').value;
        const answer = document.getElementById('card-answer-input').value;
        
        try {
            await CreateFlashCard(topic, question, answer);
            
            // Reset form
            cardForm.reset();
            
            // Reload flash cards and topics
            loadTopics();
            loadFlashCards('');
            
            alert('Flash card added successfully!');
        } catch (error) {
            console.error('Failed to create flash card:', error);
            alert('Failed to create flash card. Please try again.');
        }
    });
}

// ============================================================================
// UTILITY FUNCTIONS
// ============================================================================

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
