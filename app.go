// ============================================================================
// APP.GO - WAILS APPLICATION BACKEND
// ============================================================================
//
// GO LEARNING: Wails Architecture
// Wails bridges Go and JavaScript. Functions on the App struct with
// UPPERCASE first letters become callable from the frontend JavaScript.
// This is Go's way of making things "public" - called "exporting".
//
// Example:
//   Go:  func (a *App) GetTasks() []Task  → Exported (JavaScript can call it)
//   Go:  func (a *App) helper() string    → Not exported (private)
//
// ============================================================================
package main

import (
	"context"
	"fmt"
	"os/exec"
	"task-agent-desktop/database"
	"time"
)

// ============================================================================
// APP STRUCT
// ============================================================================

// App is the main application struct.
// In Wails, this struct's exported methods become available to JavaScript.
type App struct {
	ctx context.Context   // Wails context for runtime calls
	db  *database.DB      // Database connection
}

// NewApp creates a new App instance.
// Called once when the application starts.
func NewApp() *App {
	return &App{}
}

// ============================================================================
// LIFECYCLE METHODS
// ============================================================================

// startup is called when the Wails app starts.
//
// GO LEARNING: Context
// context.Context is used to pass request-scoped values, cancellation signals,
// and deadlines across API boundaries and goroutines.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Connect to database
	config := database.DefaultConfig()
	db, err := database.New(config)
	if err != nil {
		fmt.Println("❌ Database connection failed:", err)
		return
	}
	a.db = db
	fmt.Println("✅ Database connected!")

	// Seed flash cards
	if err := a.db.SeedFlashCards(); err != nil {
		fmt.Println("⚠️ Could not seed flash cards:", err)
	}

	// Start reminder checker in background
	go a.startReminderChecker()
}

// shutdown is called when the app is closing.
func (a *App) shutdown(ctx context.Context) {
	if a.db != nil {
		a.db.Close()
		fmt.Println("✅ Database connection closed")
	}
}

// ============================================================================
// TASK METHODS - Callable from JavaScript
// ============================================================================

// GetTasks returns all tasks from the database.
// In JavaScript: await GetTasks()
func (a *App) GetTasks() ([]database.Task, error) {
	if a.db == nil {
		return nil, fmt.Errorf("database not connected")
	}
	return a.db.GetAllTasks()
}

// CreateTask creates a new task and returns it.
// In JavaScript: await CreateTask(title, description, isImportant)
func (a *App) CreateTask(title, description string, isImportant bool) (*database.Task, error) {
	if a.db == nil {
		return nil, fmt.Errorf("database not connected")
	}

	task := &database.Task{
		Title:       title,
		Description: description,
		IsImportant: isImportant,
	}

	if err := a.db.CreateTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

// UpdateTask updates an existing task.
// In JavaScript: await UpdateTask(id, title, description, isCompleted, isImportant)
func (a *App) UpdateTask(id int, title, description string, isCompleted, isImportant bool) error {
	if a.db == nil {
		return fmt.Errorf("database not connected")
	}

	task := &database.Task{
		ID:          id,
		Title:       title,
		Description: description,
		IsCompleted: isCompleted,
		IsImportant: isImportant,
	}

	return a.db.UpdateTask(task)
}

// ToggleTaskComplete toggles the completion status of a task.
func (a *App) ToggleTaskComplete(id int) error {
	if a.db == nil {
		return fmt.Errorf("database not connected")
	}

	task, err := a.db.GetTaskByID(id)
	if err != nil {
		return err
	}

	task.IsCompleted = !task.IsCompleted
	return a.db.UpdateTask(task)
}

// DeleteTask removes a task by ID.
// In JavaScript: await DeleteTask(id)
func (a *App) DeleteTask(id int) error {
	if a.db == nil {
		return fmt.Errorf("database not connected")
	}
	return a.db.DeleteTask(id)
}

// GetImportantTasks returns only important incomplete tasks.
func (a *App) GetImportantTasks() ([]database.Task, error) {
	if a.db == nil {
		return nil, fmt.Errorf("database not connected")
	}
	return a.db.GetImportantTasks()
}

// ============================================================================
// FLASHCARD METHODS - Callable from JavaScript
// ============================================================================

// GetFlashCards returns all flash cards, optionally filtered by topic.
// In JavaScript: await GetFlashCards() or await GetFlashCards("Docker")
func (a *App) GetFlashCards(topic string) ([]database.FlashCard, error) {
	if a.db == nil {
		return nil, fmt.Errorf("database not connected")
	}

	if topic == "" || topic == "All Topics" {
		return a.db.GetAllFlashCards()
	}
	return a.db.GetFlashCardsByTopic(topic)
}

// CreateFlashCard creates a new flash card.
// In JavaScript: await CreateFlashCard(topic, question, answer)
func (a *App) CreateFlashCard(topic, question, answer string) (*database.FlashCard, error) {
	if a.db == nil {
		return nil, fmt.Errorf("database not connected")
	}

	card := &database.FlashCard{
		Topic:    topic,
		Question: question,
		Answer:   answer,
	}

	if err := a.db.CreateFlashCard(card); err != nil {
		return nil, err
	}
	return card, nil
}

// DeleteFlashCard removes a flash card by ID.
// In JavaScript: await DeleteFlashCard(id)
func (a *App) DeleteFlashCard(id int) error {
	if a.db == nil {
		return fmt.Errorf("database not connected")
	}
	return a.db.DeleteFlashCard(id)
}

// GetTopics returns list of unique topics.
func (a *App) GetTopics() ([]string, error) {
	if a.db == nil {
		return nil, fmt.Errorf("database not connected")
	}
	return a.db.GetTopics()
}

// ============================================================================
// REMINDER SYSTEM
// ============================================================================

// startReminderChecker runs in background and checks for 4 PM IST reminders.
func (a *App) startReminderChecker() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		ist, err := time.LoadLocation("Asia/Kolkata")
		if err != nil {
			continue
		}

		now := time.Now().In(ist)
		if now.Hour() == 16 && now.Minute() == 0 {
			tasks, err := a.db.GetImportantTasks()
			if err != nil {
				continue
			}

			if len(tasks) > 0 {
				a.showWindowsNotification(len(tasks))
			}
		}
	}
}

// showWindowsNotification displays a Windows toast notification.
func (a *App) showWindowsNotification(taskCount int) {
	message := fmt.Sprintf("You have %d important task(s) to complete today!", taskCount)

	psScript := fmt.Sprintf(`
		Add-Type -AssemblyName System.Windows.Forms
		$notification = New-Object System.Windows.Forms.NotifyIcon
		$notification.Icon = [System.Drawing.SystemIcons]::Information
		$notification.BalloonTipIcon = 'Info'
		$notification.BalloonTipTitle = '⚡ Task Agent Reminder'
		$notification.BalloonTipText = '%s'
		$notification.Visible = $true
		$notification.ShowBalloonTip(10000)
		[System.Media.SystemSounds]::Exclamation.Play()
		Start-Sleep -Seconds 10
		$notification.Dispose()
	`, message)

	exec.Command("powershell", "-Command", psScript).Start()
}

// TestNotification allows testing the notification from the UI.
func (a *App) TestNotification() {
	a.showWindowsNotification(3)
}
