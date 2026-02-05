// Package database handles all database operations for Task Agent.
//
// ============================================================================
// GO LEARNING: DATABASE/SQL PACKAGE
// ============================================================================
//
// Go's database/sql package provides a generic interface around SQL databases.
// Key concepts:
//
// 1. DRIVERS: You need a driver for your specific database (PostgreSQL, MySQL, etc.)
//    We import github.com/lib/pq which registers itself as the "postgres" driver.
//
// 2. CONNECTION POOL: sql.DB is NOT a single connection - it's a connection POOL.
//    It manages multiple connections automatically for concurrent requests.
//
// 3. QUERY METHODS:
//    - db.Query()    - Returns multiple rows (SELECT with many results)
//    - db.QueryRow() - Returns a single row (SELECT with one result)
//    - db.Exec()     - Doesn't return rows (INSERT, UPDATE, DELETE)
//
// 4. PLACEHOLDERS: Use $1, $2, $3 (PostgreSQL) or ?, ?, ? (MySQL) to prevent SQL injection.
//    NEVER concatenate user input into SQL strings!
//
// ============================================================================
package database

import (
	"database/sql" // Go's standard database interface
	"fmt"          // For formatted strings and printing
	"os"           // For environment variables
	"strconv"      // For string to int conversion
	"time"         // For timestamps

	// The underscore (_) import is special - it imports the package ONLY for its
	// side effects (in this case, registering the postgres driver).
	// We don't use any functions from pq directly, but it registers itself
	// with database/sql when imported.
	_ "github.com/lib/pq"
)

// ============================================================================
// CONFIGURATION
// ============================================================================

// Config holds the database connection settings.
// In a real app, these would come from environment variables or a config file.
//
// GO LEARNING: Struct tags (the `json:"..."` part) provide metadata about fields.
// They're used by packages like encoding/json to know how to serialize/deserialize.
type Config struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbName"`
}

// DefaultConfig returns the default database configuration.
//
// GO LEARNING: Functions that return a pointer (*Config) are common for structs.
// This avoids copying the entire struct when returning.
//
// ⚠️ UPDATE THESE VALUES WITH YOUR POSTGRESQL CREDENTIALS!
// Or set environment variables: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME
func DefaultConfig() *Config {
	return &Config{
		Host:     getEnvOrDefault("DB_HOST", "localhost"),
		Port:     getEnvIntOrDefault("DB_PORT", 5433),  // Your PostgreSQL runs on 5433
		User:     getEnvOrDefault("DB_USER", "postgres"),
		Password: getEnvOrDefault("DB_PASSWORD", "postgres"),  // Password set to 'postgres'
		DBName:   getEnvOrDefault("DB_NAME", "taskagent"),
	}
}

// getEnvOrDefault returns the environment variable value or a default.
//
// GO LEARNING: os.Getenv returns empty string if not set (no error).
// This pattern provides fallback values for configuration.
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvIntOrDefault returns the environment variable as int or a default.
func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// ConnectionString builds the PostgreSQL connection string.
//
// GO LEARNING: Methods with pointer receivers (*Config) can access struct fields.
// The format for PostgreSQL connection string is:
// "host=localhost port=5432 user=postgres password=xxx dbname=mydb sslmode=disable"
func (c *Config) ConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.User, c.Password, c.DBName,
	)
}

// ============================================================================
// DATABASE STRUCT
// ============================================================================

// DB wraps the sql.DB connection pool and provides our application's database methods.
//
// GO LEARNING: Embedding vs Wrapping
// - We WRAP sql.DB (store it as a field) rather than EMBED it
// - This gives us control over which methods are exposed
// - It's a form of composition, which Go favors over inheritance
type DB struct {
	conn *sql.DB // The actual connection pool (unexported - lowercase first letter)
}

// ============================================================================
// CONNECTION MANAGEMENT
// ============================================================================

// New creates a new database connection and initializes the schema.
//
// GO LEARNING: Error Handling Pattern
// Go functions often return (result, error). You should ALWAYS check the error.
// The pattern is:
//
//	result, err := SomeFunction()
//	if err != nil {
//	    return nil, err  // Or handle the error
//	}
//	// Use result safely here
//
// This explicit error handling makes code more predictable and debuggable.
func New(cfg *Config) (*DB, error) {
	// sql.Open doesn't actually connect to the database!
	// It just validates the arguments and prepares the connection pool.
	// The actual connection happens on the first query.
	conn, err := sql.Open("postgres", cfg.ConnectionString())
	if err != nil {
		// fmt.Errorf creates a new error with a formatted message
		// The %w verb wraps the original error, preserving the error chain
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Ping actually tests the connection to the database.
	// This is where connection errors will surface.
	err = conn.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Connection pool settings (optional but recommended)
	// These help manage resources efficiently
	conn.SetMaxOpenConns(25)                 // Maximum number of open connections
	conn.SetMaxIdleConns(5)                  // Maximum idle connections in the pool
	conn.SetConnMaxLifetime(5 * time.Minute) // Maximum time a connection can be reused

	// Create our DB wrapper
	db := &DB{conn: conn}

	// Initialize database schema (create tables if they don't exist)
	err = db.initSchema()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	fmt.Println("✅ Database connected successfully!")
	return db, nil
}

// Close closes all connections in the pool.
//
// GO LEARNING: Always close resources when done!
// In main(), you'd typically use: defer db.Close()
// The 'defer' keyword ensures Close() runs when the function returns.
func (db *DB) Close() error {
	fmt.Println("📦 Closing database connection...")
	return db.conn.Close()
}

// initSchema creates the database tables if they don't exist.
//
// GO LEARNING: Multi-line Strings
// Backticks (`) create raw string literals that can span multiple lines.
// This is perfect for SQL queries.
func (db *DB) initSchema() error {
	// CREATE TABLE IF NOT EXISTS is idempotent - safe to run multiple times
	// SERIAL is PostgreSQL's auto-incrementing integer type

	tasksTable := `
	CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		title VARCHAR(500) NOT NULL,
		description TEXT DEFAULT '',
		priority VARCHAR(20) DEFAULT 'Medium',
		category VARCHAR(100) DEFAULT 'General',
		due_date VARCHAR(20) DEFAULT '',
		is_completed BOOLEAN DEFAULT FALSE,
		is_important BOOLEAN DEFAULT FALSE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	flashcardsTable := `
	CREATE TABLE IF NOT EXISTS flashcards (
		id SERIAL PRIMARY KEY,
		topic VARCHAR(100) NOT NULL,
		question TEXT NOT NULL,
		answer TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// Execute both CREATE TABLE statements
	// Exec is used for queries that don't return rows
	_, err := db.conn.Exec(tasksTable)
	if err != nil {
		return fmt.Errorf("failed to create tasks table: %w", err)
	}

	_, err = db.conn.Exec(flashcardsTable)
	if err != nil {
		return fmt.Errorf("failed to create flashcards table: %w", err)
	}

	fmt.Println("✅ Database schema initialized!")
	return nil
}

// ============================================================================
// TASK MODEL
// ============================================================================

// Task represents a to-do item.
//
// GO LEARNING: Struct Tags for JSON
// The `json:"fieldName"` tags tell the json package how to serialize/deserialize.
// - `json:"id"` means this field becomes "id" in JSON
// - `json:"isCompleted"` uses camelCase for JavaScript compatibility
type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Category    string `json:"category"`
	DueDate     string `json:"dueDate"`
	IsCompleted bool   `json:"isCompleted"`
	IsImportant bool   `json:"isImportant"`
	CreatedAt   string `json:"createdAt"`
}

// ============================================================================
// TASK CRUD OPERATIONS
// ============================================================================

// CreateTask inserts a new task into the database.
//
// GO LEARNING: Pointer Receiver
// (db *DB) is a "pointer receiver" - it lets us modify the DB struct if needed.
// More importantly, it avoids copying the entire struct for each method call.
//
// GO LEARNING: RETURNING clause
// PostgreSQL's RETURNING id gives us the auto-generated ID without a separate query.
func (db *DB) CreateTask(t *Task) error {
	// $1, $2, $3, etc. are PostgreSQL placeholders
	// They prevent SQL injection by separating query structure from data
	query := `
		INSERT INTO tasks (title, description, priority, category, due_date, is_completed, is_important)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`

	// QueryRow is used because we expect exactly one row back (the RETURNING clause)
	// Scan reads the returned values into our variables
	err := db.conn.QueryRow(
		query,
		t.Title,
		t.Description,
		t.Priority,
		t.Category,
		t.DueDate,
		t.IsCompleted,
		t.IsImportant,
	).Scan(&t.ID, &t.CreatedAt) // & means "address of" - Scan writes to these variables

	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	fmt.Printf("✅ Task created with ID: %d\n", t.ID)
	return nil
}

// GetAllTasks retrieves all tasks from the database.
//
// GO LEARNING: Returning Slices
// []Task is a slice (dynamic array) of Task structs.
// Slices are reference types - they point to an underlying array.
func (db *DB) GetAllTasks() ([]Task, error) {
	query := `
		SELECT id, title, description, priority, category, due_date, is_completed, is_important, created_at
		FROM tasks
		ORDER BY 
			is_completed ASC,
			is_important DESC,
			CASE priority 
				WHEN 'High' THEN 1 
				WHEN 'Medium' THEN 2 
				ELSE 3 
			END,
			created_at DESC`

	// Query returns multiple rows
	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query tasks: %w", err)
	}

	// GO LEARNING: defer
	// defer schedules rows.Close() to run when this function returns.
	// This ensures we ALWAYS close the rows, even if an error occurs.
	// It's like 'finally' in other languages, but cleaner.
	defer rows.Close()

	// Create an empty slice to hold our tasks
	// make() creates a slice with specified length and capacity
	tasks := make([]Task, 0)

	// GO LEARNING: Iterating Rows
	// rows.Next() advances to the next row and returns true if there is one.
	// When there are no more rows, it returns false and the loop ends.
	for rows.Next() {
		var t Task // Declare a Task variable to hold this row's data

		// Scan reads column values into our struct fields
		// The order must match the SELECT column order!
		err := rows.Scan(
			&t.ID,
			&t.Title,
			&t.Description,
			&t.Priority,
			&t.Category,
			&t.DueDate,
			&t.IsCompleted,
			&t.IsImportant,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}

		// append adds the task to our slice
		// It may allocate a new underlying array if needed
		tasks = append(tasks, t)
	}

	// Check for errors that occurred during iteration
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating tasks: %w", err)
	}

	return tasks, nil
}

// GetTaskByID retrieves a single task by its ID.
//
// GO LEARNING: sql.ErrNoRows
// When QueryRow finds no matching row, Scan returns sql.ErrNoRows.
// You can check for this specific error to handle "not found" cases.
func (db *DB) GetTaskByID(id int) (*Task, error) {
	query := `
		SELECT id, title, description, priority, category, due_date, is_completed, is_important, created_at
		FROM tasks
		WHERE id = $1`

	var t Task
	err := db.conn.QueryRow(query, id).Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.Priority,
		&t.Category,
		&t.DueDate,
		&t.IsCompleted,
		&t.IsImportant,
		&t.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task with ID %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return &t, nil
}

// UpdateTask updates an existing task in the database.
//
// GO LEARNING: Exec vs Query
// Use Exec() for INSERT, UPDATE, DELETE - queries that don't return rows.
// Use Query()/QueryRow() for SELECT - queries that return data.
func (db *DB) UpdateTask(t *Task) error {
	query := `
		UPDATE tasks
		SET title = $1, description = $2, priority = $3, category = $4, 
			due_date = $5, is_completed = $6, is_important = $7
		WHERE id = $8`

	// Exec returns a Result, which tells us how many rows were affected
	result, err := db.conn.Exec(
		query,
		t.Title,
		t.Description,
		t.Priority,
		t.Category,
		t.DueDate,
		t.IsCompleted,
		t.IsImportant,
		t.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	// RowsAffected tells us how many rows were updated
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("task with ID %d not found", t.ID)
	}

	fmt.Printf("✅ Task %d updated\n", t.ID)
	return nil
}

// DeleteTask removes a task from the database.
func (db *DB) DeleteTask(id int) error {
	query := `DELETE FROM tasks WHERE id = $1`

	result, err := db.conn.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("task with ID %d not found", id)
	}

	fmt.Printf("🗑️ Task %d deleted\n", id)
	return nil
}

// GetImportantTasks retrieves all incomplete important tasks.
func (db *DB) GetImportantTasks() ([]Task, error) {
	query := `
		SELECT id, title, description, priority, category, due_date, is_completed, is_important, created_at
		FROM tasks
		WHERE is_important = TRUE AND is_completed = FALSE
		ORDER BY priority DESC, created_at DESC`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query important tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]Task, 0)

	for rows.Next() {
		var t Task
		err := rows.Scan(
			&t.ID, &t.Title, &t.Description, &t.Priority, &t.Category,
			&t.DueDate, &t.IsCompleted, &t.IsImportant, &t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

// ============================================================================
// FLASHCARD MODEL
// ============================================================================

// FlashCard represents a learning flash card.
type FlashCard struct {
	ID        int    `json:"id"`
	Topic     string `json:"topic"`
	Question  string `json:"question"`
	Answer    string `json:"answer"`
	CreatedAt string `json:"createdAt"`
}

// ============================================================================
// FLASHCARD CRUD OPERATIONS
// ============================================================================

// CreateFlashCard inserts a new flash card into the database.
func (db *DB) CreateFlashCard(f *FlashCard) error {
	query := `
		INSERT INTO flashcards (topic, question, answer)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	err := db.conn.QueryRow(query, f.Topic, f.Question, f.Answer).
		Scan(&f.ID, &f.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create flashcard: %w", err)
	}

	fmt.Printf("✅ Flashcard created with ID: %d\n", f.ID)
	return nil
}

// GetAllFlashCards retrieves all flash cards.
func (db *DB) GetAllFlashCards() ([]FlashCard, error) {
	query := `
		SELECT id, topic, question, answer, created_at
		FROM flashcards
		ORDER BY topic, created_at DESC`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query flashcards: %w", err)
	}
	defer rows.Close()

	cards := make([]FlashCard, 0)

	for rows.Next() {
		var f FlashCard
		err := rows.Scan(&f.ID, &f.Topic, &f.Question, &f.Answer, &f.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan flashcard: %w", err)
		}
		cards = append(cards, f)
	}

	return cards, nil
}

// GetFlashCardsByTopic retrieves flash cards for a specific topic.
func (db *DB) GetFlashCardsByTopic(topic string) ([]FlashCard, error) {
	query := `
		SELECT id, topic, question, answer, created_at
		FROM flashcards
		WHERE topic = $1
		ORDER BY created_at DESC`

	rows, err := db.conn.Query(query, topic)
	if err != nil {
		return nil, fmt.Errorf("failed to query flashcards: %w", err)
	}
	defer rows.Close()

	cards := make([]FlashCard, 0)

	for rows.Next() {
		var f FlashCard
		err := rows.Scan(&f.ID, &f.Topic, &f.Question, &f.Answer, &f.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan flashcard: %w", err)
		}
		cards = append(cards, f)
	}

	return cards, nil
}

// DeleteFlashCard removes a flash card from the database.
func (db *DB) DeleteFlashCard(id int) error {
	query := `DELETE FROM flashcards WHERE id = $1`

	result, err := db.conn.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete flashcard: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("flashcard with ID %d not found", id)
	}

	fmt.Printf("🗑️ Flashcard %d deleted\n", id)
	return nil
}

// CountFlashCards returns the total number of flash cards in the database.
func (db *DB) CountFlashCards() (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM flashcards").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count flashcards: %w", err)
	}
	return count, nil
}

// GetTopics returns all unique topics from flash cards.
//
// GO LEARNING: DISTINCT Query
// The DISTINCT keyword removes duplicate values from results.
func (db *DB) GetTopics() ([]string, error) {
	query := `SELECT DISTINCT topic FROM flashcards ORDER BY topic`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query topics: %w", err)
	}
	defer rows.Close()

	topics := make([]string, 0)
	for rows.Next() {
		var topic string
		if err := rows.Scan(&topic); err != nil {
			return nil, fmt.Errorf("failed to scan topic: %w", err)
		}
		topics = append(topics, topic)
	}

	return topics, nil
}

// ============================================================================
// SEED DATA
// ============================================================================

// SeedFlashCards populates the database with default flash cards if empty.
//
// GO LEARNING: Data Seeding
// This is a common pattern - check if data exists, and if not, insert defaults.
// It makes the application ready to use immediately after first run.
func (db *DB) SeedFlashCards() error {
	// Check if we already have cards
	count, err := db.CountFlashCards()
	if err != nil {
		return err
	}

	if count > 0 {
		fmt.Printf("📚 Found %d existing flash cards\n", count)
		return nil // Already seeded
	}

	fmt.Println("🌱 Seeding default flash cards...")

	// Default flash cards for each topic
	defaultCards := []FlashCard{
		// Docker (8 cards)
		{Topic: "Docker", Question: "What is a Docker container?", Answer: "A lightweight, standalone, executable package that includes everything needed to run software: code, runtime, system tools, libraries, and settings."},
		{Topic: "Docker", Question: "What is the difference between an image and a container?", Answer: "An image is a read-only template. A container is a runnable instance of an image."},
		{Topic: "Docker", Question: "What does 'docker build -t myapp .' do?", Answer: "Builds a Docker image from the Dockerfile in the current directory and tags it as 'myapp'."},
		{Topic: "Docker", Question: "What is a Dockerfile?", Answer: "A text file with instructions to build a Docker image, defining base image, dependencies, and commands."},
		{Topic: "Docker", Question: "What is Docker Compose?", Answer: "A tool for defining and running multi-container Docker applications using a YAML file."},
		{Topic: "Docker", Question: "What is a Docker volume?", Answer: "A persistent storage mechanism that allows data to survive beyond the container lifecycle."},
		{Topic: "Docker", Question: "What's the difference between CMD and ENTRYPOINT?", Answer: "CMD sets default commands that can be overridden. ENTRYPOINT configures the container as an executable."},
		{Topic: "Docker", Question: "What is Docker Hub?", Answer: "A cloud-based registry for storing and sharing Docker images, like GitHub for containers."},

		// Kubernetes (8 cards)
		{Topic: "Kubernetes", Question: "What is Kubernetes?", Answer: "An open-source container orchestration platform for automating deployment, scaling, and management of containerized applications."},
		{Topic: "Kubernetes", Question: "What is a Pod?", Answer: "The smallest deployable unit in Kubernetes, containing one or more containers that share storage and network."},
		{Topic: "Kubernetes", Question: "What is a Deployment?", Answer: "A Kubernetes resource that manages replica Pods, enabling rolling updates and rollbacks."},
		{Topic: "Kubernetes", Question: "What is a Service in Kubernetes?", Answer: "An abstraction that defines a logical set of Pods and a policy to access them via a stable IP address."},
		{Topic: "Kubernetes", Question: "What is kubectl?", Answer: "The command-line tool for interacting with Kubernetes clusters."},
		{Topic: "Kubernetes", Question: "What is a Namespace?", Answer: "A way to divide cluster resources between users/teams, providing scope for names."},
		{Topic: "Kubernetes", Question: "What is a ConfigMap?", Answer: "Stores non-confidential configuration data in key-value pairs for Pods."},
		{Topic: "Kubernetes", Question: "What is an Ingress?", Answer: "Manages external HTTP/HTTPS access to services, providing load balancing and SSL termination."},

		// Terraform (7 cards)
		{Topic: "Terraform", Question: "What is Terraform?", Answer: "An Infrastructure as Code (IaC) tool by HashiCorp for defining and provisioning infrastructure using declarative configuration."},
		{Topic: "Terraform", Question: "What does 'terraform init' do?", Answer: "Initializes a Terraform working directory by downloading providers and modules."},
		{Topic: "Terraform", Question: "What does 'terraform plan' do?", Answer: "Creates an execution plan showing what changes Terraform will make without actually applying them."},
		{Topic: "Terraform", Question: "What does 'terraform apply' do?", Answer: "Executes the planned changes to create, update, or delete infrastructure resources."},
		{Topic: "Terraform", Question: "What is Terraform state?", Answer: "A file (terraform.tfstate) that maps real-world resources to your configuration."},
		{Topic: "Terraform", Question: "What is a Terraform provider?", Answer: "A plugin that allows Terraform to interact with cloud platforms or services."},
		{Topic: "Terraform", Question: "What is a Terraform module?", Answer: "A container for multiple resources used together, enabling reusable infrastructure components."},

		// AWS (8 cards)
		{Topic: "AWS", Question: "What is AWS EC2?", Answer: "Elastic Compute Cloud - provides scalable virtual servers (instances) in the cloud."},
		{Topic: "AWS", Question: "What is AWS S3?", Answer: "Simple Storage Service - object storage with high availability and durability."},
		{Topic: "AWS", Question: "What is AWS Lambda?", Answer: "A serverless compute service that runs code in response to events without managing servers."},
		{Topic: "AWS", Question: "What is AWS IAM?", Answer: "Identity and Access Management - manages access through users, groups, roles, and policies."},
		{Topic: "AWS", Question: "What is a VPC?", Answer: "Virtual Private Cloud - a logically isolated network where you can launch AWS resources."},
		{Topic: "AWS", Question: "What is AWS RDS?", Answer: "Relational Database Service - managed database supporting MySQL, PostgreSQL, Oracle, etc."},
		{Topic: "AWS", Question: "What is a Security Group?", Answer: "A virtual firewall controlling inbound and outbound traffic for EC2 instances."},
		{Topic: "AWS", Question: "What is AWS EKS?", Answer: "Elastic Kubernetes Service - managed Kubernetes on AWS."},

		// Monitoring (7 cards)
		{Topic: "Monitoring", Question: "What is Prometheus?", Answer: "An open-source monitoring toolkit using a pull-based model to collect time-series metrics."},
		{Topic: "Monitoring", Question: "What is Grafana?", Answer: "An open-source visualization platform for creating dashboards from various data sources."},
		{Topic: "Monitoring", Question: "What are the Four Golden Signals?", Answer: "Latency, Traffic, Errors, and Saturation - key metrics for distributed systems."},
		{Topic: "Monitoring", Question: "What is the ELK Stack?", Answer: "Elasticsearch, Logstash, and Kibana for log management and analysis."},
		{Topic: "Monitoring", Question: "What is an SLO?", Answer: "Service Level Objective - a target value for a service level indicator."},
		{Topic: "Monitoring", Question: "What is Alertmanager?", Answer: "Handles alerts from Prometheus, managing deduplication, grouping, and notifications."},
		{Topic: "Monitoring", Question: "What is Jaeger?", Answer: "An open-source distributed tracing system for microservices."},
	}

	// Insert all cards
	for _, card := range defaultCards {
		err := db.CreateFlashCard(&card)
		if err != nil {
			return fmt.Errorf("failed to seed card: %w", err)
		}
	}

	fmt.Printf("✅ Seeded %d flash cards!\n", len(defaultCards))
	return nil
}
