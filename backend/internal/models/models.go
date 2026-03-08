package models

import (
	"database/sql"
	"time"
)

// ============= USER MODEL =============
// Represents a user account
type User struct {
	ID         int          `gorm:"primaryKey" json:"id"`
	Email      string       `gorm:"uniqueIndex" json:"email"` // Unique identifier
	Password   string       `json:"-"`                        // Hashed password (never expose)
	Name       string       `json:"name"`                     // User's full name
	CreatedAt  time.Time    `json:"created_at"`               // Account creation timestamp
	UpdatedAt  time.Time    `json:"updated_at"`               // Last update timestamp
	LastSyncAt sql.NullTime `json:"last_sync_at"`             // Last sync with cloud
}

// ============= MORNING ROUTINE MODEL =============
// Tracks daily morning routine activities
// Offline: User can add/edit offline, syncs when online
type MorningRoutine struct {
	ID        int          `gorm:"primaryKey" json:"id"`
	UserID    int          `json:"user_id"`                 // Which user owns this
	Date      time.Time    `json:"date"`                    // Which day (YYYY-MM-DD)
	Tasks     string       `gorm:"type:jsonb" json:"tasks"` // JSON: [{"name":"Meditation","completed":true}...]
	Notes     string       `json:"notes"`                   // Additional notes
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	SyncedAt  sql.NullTime `json:"synced_at"` // When synced to cloud (NULL = not synced)
}

// MorningTask represents individual task in routine
type MorningTask struct {
	Name      string `json:"name"`             // e.g., "Meditation", "Exercise"
	Completed bool   `json:"completed"`        // Was it done today?
	Duration  int    `json:"duration_minutes"` // How long (optional)
	StartTime string `json:"start_time"`       // HH:MM format (optional)
}

// ============= FOOD LOG MODEL =============
// Tracks food consumption throughout the day
type FoodLog struct {
	ID        int          `gorm:"primaryKey" json:"id"`
	UserID    int          `json:"user_id"`   // Which user
	Date      time.Time    `json:"date"`      // Which day
	Meal      string       `json:"meal"`      // Type: "breakfast", "lunch", "dinner", "snack"
	FoodItem  string       `json:"food_item"` // What was eaten
	Calories  int          `json:"calories"`  // Estimated calories
	Protein   float64      `json:"protein"`   // In grams
	Carbs     float64      `json:"carbs"`     // In grams
	Fat       float64      `json:"fat"`       // In grams
	Notes     string       `json:"notes"`     // Additional details
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	SyncedAt  sql.NullTime `json:"synced_at"` // When synced to cloud
}

// ============= ACTIVITY TARGET MODEL =============
// Represents daily/weekly goals
type ActivityTarget struct {
	ID        int          `gorm:"primaryKey" json:"id"`
	UserID    int          `json:"user_id"`    // Which user
	Title     string       `json:"title"`      // e.g., "Walk 10000 steps"
	Category  string       `json:"category"`   // "fitness", "health", "learning", "work"
	Goal      int          `json:"goal"`       // Target number
	Current   int          `json:"current"`    // Current progress
	Unit      string       `json:"unit"`       // "steps", "pages", "hours", "entries"
	Frequency string       `json:"frequency"`  // "daily", "weekly", "monthly"
	Status    string       `json:"status"`     // "active", "completed", "abandoned"
	StartDate time.Time    `json:"start_date"` // When target starts
	EndDate   sql.NullTime `json:"end_date"`   // When target ends (NULL = ongoing)
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	SyncedAt  sql.NullTime `json:"synced_at"` // When synced to cloud
}

// ============= COURSE MODEL =============
// Tracks courses user is learning
type Course struct {
	ID               int          `gorm:"primaryKey" json:"id"`
	UserID           int          `json:"user_id"`           // Which user
	Title            string       `json:"title"`             // Course name
	Platform         string       `json:"platform"`          // "Udemy", "Coursera", "YouTube", "Local"
	Category         string       `json:"category"`          // "programming", "design", "business", etc.
	Status           string       `json:"status"`            // "enrolled", "completed", "dropped"
	Progress         int          `json:"progress"`          // Percentage (0-100)
	TotalLessons     int          `json:"total_lessons"`     // Total lessons/sections
	CompletedLessons int          `json:"completed_lessons"` // Lessons completed
	Notes            string       `json:"notes"`             // User notes/summary
	EnrolledAt       time.Time    `json:"enrolled_at"`       // When joined the course
	CompletedAt      sql.NullTime `json:"completed_at"`      // When finished (NULL = not done)
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
	SyncedAt         sql.NullTime `json:"synced_at"` // When synced to cloud
}

// ============= JOB APPLICATION MODEL =============
// Tracks job applications (Online Feature Only)
type JobApplication struct {
	ID          int          `gorm:"primaryKey" json:"id"`
	UserID      int          `json:"user_id"`      // Which user
	CompanyName string       `json:"company_name"` // Company name
	JobTitle    string       `json:"job_title"`    // Position applied for
	JobURL      string       `json:"job_url"`      // Link to the job posting
	Status      string       `json:"status"`       // "applied", "rejected", "interview", "offered"
	Notes       string       `json:"notes"`        // Interview feedback, salary, etc.
	AppliedAt   time.Time    `json:"applied_at"`   // When you applied
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	SyncedAt    sql.NullTime `json:"synced_at"` // When synced to cloud
}

// ============= SYNC QUEUE MODEL =============
// Tracks pending offline changes waiting to sync
type SyncQueue struct {
	ID        int          `gorm:"primaryKey" json:"id"`
	UserID    int          `json:"user_id"`                // Which user
	Table     string       `json:"table"`                  // Which table changed: "food_logs", "morning_routines", etc.
	Action    string       `json:"action"`                 // "create", "update", "delete"
	RecordID  int          `json:"record_id"`              // ID of the changed record
	Data      string       `gorm:"type:jsonb" json:"data"` // The actual data being saved (in JSON)
	CreatedAt time.Time    `json:"created_at"`
	SyncedAt  sql.NullTime `json:"synced_at"` // NULL = pending, has time = already synced
}

// ============= HOW TO USE THESE MODELS =============
/*

Example 1: Creating a Morning Routine
-----------------------------------
routine := &models.MorningRoutine{
    UserID: 1,
    Date: time.Today(),
    Tasks: `[
        {"name": "Meditation", "completed": true, "duration_minutes": 10},
        {"name": "Exercise", "completed": false, "duration_minutes": 30}
    ]`,
    Notes: "Skipped exercise due to headache",
}

Example 2: Creating a Food Log
-----------------------------------
foodLog := &models.FoodLog{
    UserID: 1,
    Date: time.Today(),
    Meal: "breakfast",
    FoodItem: "Eggs and Toast",
    Calories: 350,
    Protein: 18,
    Carbs: 35,
    Fat: 12,
}

Example 3: Creating Activity Target
-----------------------------------
target := &models.ActivityTarget{
    UserID: 1,
    Title: "Walk 10,000 steps daily",
    Category: "fitness",
    Goal: 10000,
    Unit: "steps",
    Frequency: "daily",
    Status: "active",
    StartDate: time.Today(),
}

Example 4: Creating Sync Queue Entry (when offline)
-----------------------------------
syncEntry := &models.SyncQueue{
    UserID: 1,
    Table: "food_logs",
    Action: "create",
    RecordID: 42,
    Data: `{"meal": "breakfast", "calories": 350}`,
}

*/
