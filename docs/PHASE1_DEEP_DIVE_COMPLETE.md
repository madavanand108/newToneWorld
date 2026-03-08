# PHASE 1 DEEP DIVE - Complete Learning Guide
## Activity Tracker - Architecture & Implementation Details

---

## Table of Contents

1. [Option 1: Offline-First Architecture Deep Dive](#option-1-offline-first-architecture-deep-dive)
2. [Option 2: Data Models & Relationships Deep Dive](#option-2-data-models--relationships-deep-dive)
3. [Option 3: Database Design Deep Dive](#option-3-database-design-deep-dive)
4. [Option 4: Configuration Management Deep Dive](#option-4-configuration-management-deep-dive)
5. [Option 5: Go Project Structure Deep Dive](#option-5-go-project-structure-deep-dive)
6. [Option 6: Git & Version Control Deep Dive](#option-6-git--version-control-deep-dive)
7. [Option 7: Sync Flow & Conflict Resolution Deep Dive](#option-7-sync-flow--conflict-resolution-deep-dive)
8. [Option 8: SQL & Query Examples Deep Dive](#option-8-sql--query-examples-deep-dive)
9. [Option 9: JWT Authentication Deep Dive](#option-9-jwt-authentication-deep-dive)
10. [Summary & Next Steps](#summary--next-steps)

---

## OPTION 1: OFFLINE-FIRST ARCHITECTURE DEEP DIVE

### What is Offline-First?

**Traditional Approach (Server-First):**
```
User Action → Check Internet → Send to Server → Wait for Response → Show Result
                    ↓
                   No? → Error ❌
```

**Offline-First Approach:**
```
User Action → Save Locally (INSTANT) ✅ → User sees feedback immediately
                    ↓
              Is Internet available?
                    ↓
         Yes? → Sync to Server in background
         No? → Keep working locally, sync later
```

### Real-World Example: Food Log

**Scenario: User at Gym (No WiFi)**

```
1:00 PM - User adds "Banana" to food log
         - Saved to phone's local storage immediately ✅
         - User sees: "Food logged" ✅
         - App works perfectly, no waiting

3:00 PM - User connects WiFi at home
         - Phone detects internet
         - App automatically uploads the "Banana" entry
         - Server now has the data
         - Everything synced ✅
         - User did nothing, happened in background
```

### Benefits of Offline-First

- ✅ **Faster UX** - No waiting for server response
- ✅ **Reliable** - Works even without internet
- ✅ **Better UX** - Reduced server load (batch syncs)
- ✅ **Works Anywhere** - Subways, planes, tunnels

### Three Storage Layers

#### Layer 1: LOCAL STORAGE (Device)
- **Where:** User's phone/computer
- **What:** SQLite or IndexedDB
- **Speed:** Instant (no network needed)
- **Data:** Everything
  - Morning routines
  - Food logs
  - Activity targets
  - Sync queue

#### Layer 2: SYNC QUEUE (Pending Changes)
- **Purpose:** "What still needs to be sent to server?"
- **Stays:** Until synced_at is filled in
- **Example:**
  ```
  User at 2 PM: Creates food log (offline)
    → sync_queue entry created, synced_at = NULL

  User at 5 PM: Connects to WiFi
    → App sends sync_queue entries to server
    → Server processes them
    → App updates: synced_at = 5:15 PM
  ```

#### Layer 3: CLOUD STORAGE (Server)
- **Where:** PostgreSQL database on internet server
- **What:** Permanent backup
- **Speed:** Slow (requires network)
- **Data:** User's synced data

### Sync Queue Table - The Heart of Offline-First

**How sync_queue Works:**

Step 1: User Offline - Creates Food Log
```
User clicks "Save Food Log"
  ↓
INSERT INTO food_logs VALUES (...);
  ↓
Returns record_id = 42
  ↓
INSERT INTO sync_queue 
  VALUES (user_id=1, table='food_logs', action='create', 
          record_id=42, data='{"meal":"breakfast"...}');
  ↓
synced_at = NULL (not synced yet)
```

Step 2: User Online - Sync Starts
```
SELECT * FROM sync_queue 
WHERE synced_at IS NULL;
  ↓
Gets all pending changes
  ↓
Sends to server via API
```

Step 3: Server Processes
```
Server receives: 
{
  "action": "create",
  "table": "food_logs",
  "data": {...}
}
  ↓
Server creates record in its PostgreSQL
  ↓
Returns "Success"
```

Step 4: Mark as Synced
```
UPDATE sync_queue 
SET synced_at = NOW() 
WHERE id = 1;
  ↓
Next time, this won't be sent again
```

### Conflict Resolution: Last-Write-Wins

**Scenario:** Same food log edited in two places

```
Timeline:
2 PM (Offline):  Edit "Apple" → Calories: 95 ← Local version
                 synced_at = NULL

3 PM (Server):   Someone edits "Apple" → Calories: 100 ← Server version
                 synced_at = 3:00 PM

5 PM (Online):   Phone syncs...
                 Conflict! Which is correct?
                 
Resolution:
Server says: "My version edited at 3:00 PM"
Phone says: "My version edited at 2:00 PM"
Decision:  Phone version is OLDER (2 PM < 3 PM)
Result:    Server version WINS ✅
Final:     Calories = 100 (server won because it was edited more recently)
```

**Why Last-Write-Wins?**
- ✅ Simple to implement
- ✅ Fast decision (just compare timestamps)
- ✅ User-friendly (most recent edit wins)
- ⚠️ Might lose data if simultaneous edits

---

## OPTION 2: DATA MODELS & RELATIONSHIPS DEEP DIVE

### Model 1: USER

**Purpose:** Account management and authentication

```go
type User struct {
    ID        int       `gorm:"primaryKey"`    // Unique identifier (1, 2, 3...)
    Email     string    `gorm:"uniqueIndex"`   // Login username (jane@example.com)
    Password  string    `json:"-"`             // Never send this to frontend!
    Name      string                           // Display name (Jane Smith)
    CreatedAt time.Time                        // When account created
    UpdatedAt time.Time                        // Last modified time
    LastSyncAt sql.NullTime                    // NULL = never synced
}
```

**Why Each Field:**
- `ID`: Database needs unique identifier
- `Email`: Unique login (can't have two accounts with same email)
- `Password`: Hashed with bcrypt (never plaintext!)
- `Name`: Display in app
- `CreatedAt/UpdatedAt`: GORM auto-fills these
- `LastSyncAt`: Know when user last synced with cloud

### Model 2: MORNING ROUTINE

**Purpose:** Track daily morning tasks

```go
type MorningRoutine struct {
    ID        int          `gorm:"primaryKey"`
    UserID    int          // Which user (foreign key to User)
    Date      time.Time    // Which day (YYYY-MM-DD)
    Tasks     string       `gorm:"type:jsonb"`  // JSON array of tasks
    Notes     string       // Additional notes
    CreatedAt time.Time
    UpdatedAt time.Time
    SyncedAt  sql.NullTime // NULL = not synced to cloud
}

// Helper struct for individual tasks
type MorningTask struct {
    Name       string // "Meditation", "Exercise"
    Completed  bool   // Done or not?
    Duration   int    // Minutes
    StartTime  string // "06:30"
}
```

**Why JSON for Tasks:**
- Different users have different routines
- User A: Meditation + Exercise + Shower
- User B: Yoga + Cold shower + Journal
- JSON allows flexible schema

### Model 3: FOOD LOG

**Purpose:** Track food consumption

```go
type FoodLog struct {
    ID        int          `gorm:"primaryKey"`
    UserID    int          // Which user
    Date      time.Time    // When eaten
    Meal      string       // "breakfast", "lunch", "dinner", "snack"
    FoodItem  string       // "Eggs and toast", "Salad"
    Calories  int          // 350
    Protein   float64      // 18.5 grams
    Carbs     float64      // 35.2 grams
    Fat       float64      // 12.1 grams
    Notes     string       // "Made with olive oil"
    CreatedAt time.Time
    UpdatedAt time.Time
    SyncedAt  sql.NullTime
}
```

**Why Separate Columns for Nutrition:**
- Fast queries: "Show me all foods with >500 calories"
- Easy analytics: "How much protein did I eat this week?"
- Database indexing: Can index Protein column for speed

### Model 4: ACTIVITY TARGET

**Purpose:** Track goals (daily/weekly)

```go
type ActivityTarget struct {
    ID        int          `gorm:"primaryKey"`
    UserID    int          // Which user
    Title     string       // "Walk 10,000 steps"
    Category  string       // "fitness", "health", "learning"
    Goal      int          // Target: 10000
    Current   int          // Progress: 7500
    Unit      string       // "steps", "pages", "hours"
    Frequency string       // "daily", "weekly", "monthly"
    Status    string       // "active", "completed", "abandoned"
    StartDate time.Time    // When goal started
    EndDate   *time.Time   // When goal ends (NULL = ongoing)
    CreatedAt time.Time
    UpdatedAt time.Time
    SyncedAt  sql.NullTime
}
```

**Calculation Example:**
```go
// Progress percentage
progress := (target.Current * 100) / target.Goal
// Example: (7500 * 100) / 10000 = 75%

// Check if completed
if target.Current >= target.Goal {
    target.Status = "completed"
}
```

### Model 5: COURSE

**Purpose:** Track learning progress

```go
type Course struct {
    ID               int          `gorm:"primaryKey"`
    UserID           int
    Title            string       // "Go for Beginners"
    Platform         string       // "Udemy", "Coursera"
    Category         string       // "programming", "design"
    Status           string       // "enrolled", "completed", "dropped"
    Progress         int          // 0-100 percentage
    TotalLessons     int          // 40 lessons total
    CompletedLessons int          // 15 lessons done
    Notes            string       // Summary/review
    EnrolledAt       time.Time
    CompletedAt      *time.Time   // NULL = not finished
    CreatedAt        time.Time
    UpdatedAt        time.Time
    SyncedAt         sql.NullTime
}
```

**Progress Calculation:**
```go
// On each lesson completion
course.CompletedLessons++
course.Progress = (course.CompletedLessons * 100) / course.TotalLessons

// Example: (25 / 40) * 100 = 62.5%

if course.CompletedLessons >= course.TotalLessons {
    course.Status = "completed"
    course.CompletedAt = time.Now()
}
```

### Model 6: JOB APPLICATION (Cloud-Only)

**Purpose:** Track job search

```go
type JobApplication struct {
    ID          int          `gorm:"primaryKey"`
    UserID      int
    CompanyName string       // "Google"
    JobTitle    string       // "Backend Engineer"
    JobURL      string       // https://...
    Status      string       // "applied", "rejected", "interview", "offered"
    Notes       string       // "Phone interview scheduled for 3/15"
    AppliedAt   time.Time    // When you submitted
    CreatedAt   time.Time
    UpdatedAt   time.Time
    SyncedAt    sql.NullTime
}
```

**Why Cloud-Only:**
- Requires external API (Indeed, LinkedIn)
- Often needs real-time data
- Not critical for offline first

### Model 7: SYNC QUEUE (The Heart!)

**Purpose:** Track what needs syncing

```go
type SyncQueue struct {
    ID        int          `gorm:"primaryKey"`
    UserID    int          // Which user's data
    Table     string       // "food_logs", "morning_routines"
    Action    string       // "create", "update", "delete"
    RecordID  int          // ID of the changed record
    Data      string       `gorm:"type:jsonb"` // The actual data
    CreatedAt time.Time
    SyncedAt  *time.Time   // NULL = pending, date = synced
}
```

### GORM Tags Explained

```go
`gorm:"primaryKey"`   // This field is the unique identifier
`gorm:"uniqueIndex"`  // Can't have two users with same email
`gorm:"type:jsonb"`   // Store as JSON in PostgreSQL
`json:"-"`            // Don't include in JSON responses (security!)
`json:"field_name"`   // Include this in API responses
```

### Relationships Between Models

```
User (1) ──has many──> MorningRoutine
   |
   ├──has many──> FoodLog
   |
   ├──has many──> ActivityTarget
   |
   ├──has many──> Course
   |
   ├──has many──> JobApplication
   |
   └──has many──> SyncQueue
```

---

## OPTION 3: DATABASE DESIGN DEEP DIVE

### Key SQL Concepts

#### PRIMARY KEY
```sql
id SERIAL PRIMARY KEY
```
- Unique identifier for each row
- Auto-increments (1, 2, 3...)
- Used to find specific records
- Every table has one

#### FOREIGN KEY
```sql
user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE
```

**What it does:**
- Links to parent table (users)
- Ensures data integrity
- Can't have food_log for non-existent user
- ON DELETE CASCADE: If user deleted, delete all their food_logs

#### UNIQUE INDEX
```sql
CREATE UNIQUE INDEX idx_morning_routines_user_date 
    ON morning_routines(user_id, date);
```

**What it does:**
- Prevents duplicate entries
- Can't have two morning routines for same user on same day
- Fast lookups

#### INDEX (Regular)
```sql
CREATE INDEX idx_food_logs_user_date ON food_logs(user_id, date);
```

**What it does:**
- Speeds up searches
- Without index: scans all rows (slow)
- With index: lookup table (fast)

**Analogy:**
```
Book without index: Find page about "databases"
→ Read every page (slow)

Book with index: "Databases: page 47"
→ Go directly to page 47 (fast)
```

#### JSONB Column
```sql
tasks JSONB NOT NULL DEFAULT '[]'
```

**What it is:**
- Binary JSON storage (fast)
- Can store objects and arrays
- Can query inside it

**Example:**
```sql
-- Insert JSON array
INSERT INTO morning_routines (user_id, date, tasks)
VALUES (1, '2024-03-08', 
  '[
    {"name":"Meditation","completed":true},
    {"name":"Exercise","completed":false}
  ]'
);

-- Query JSON content
SELECT * FROM morning_routines
WHERE tasks @> '[{"name":"Meditation"}]';
-- Finds routines with Meditation task
```

### NULL vs NOT NULL
```sql
synced_at TIMESTAMP NULL        -- Can be empty
calories INTEGER NOT NULL       -- Must have value
payload TEXT NULL               -- Can be empty
```

**Usage:**
```
-- Pending changes (not synced)
synced_at = NULL

-- Already synced
synced_at = 2024-03-08 14:30:00
```

### users Table

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_sync_at TIMESTAMP NULL
);
```

### food_logs Table

```sql
CREATE TABLE food_logs (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date DATE NOT NULL,
    meal VARCHAR(50) NOT NULL,
    food_item VARCHAR(255) NOT NULL,
    calories INTEGER NOT NULL,
    protein DECIMAL(5,2) DEFAULT 0,
    carbs DECIMAL(5,2) DEFAULT 0,
    fat DECIMAL(5,2) DEFAULT 0,
    notes TEXT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    synced_at TIMESTAMP NULL
);

CREATE INDEX idx_food_logs_user_date ON food_logs(user_id, date);
CREATE INDEX idx_food_logs_meal ON food_logs(user_id, meal, date);
CREATE INDEX idx_food_logs_synced ON food_logs(synced_at);
```

### morning_routines Table

```sql
CREATE TABLE morning_routines (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    date DATE NOT NULL,
    tasks JSONB NOT NULL DEFAULT '[]',
    notes TEXT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    synced_at TIMESTAMP NULL
);

CREATE UNIQUE INDEX idx_morning_routines_user_date 
    ON morning_routines(user_id, date);
CREATE INDEX idx_morning_routines_synced ON morning_routines(synced_at);
```

---

## OPTION 4: CONFIGURATION MANAGEMENT DEEP DIVE

### The Problem Without Configuration

```go
// ❌ BAD - Hardcoded secrets!
const DBPassword = "super_secret_123"
const DBHost = "localhost"

func main() {
    db := Connect(DBPassword, DBHost)
}
// Problem: Anyone can see the password in code!
```

### The Solution With Config

```go
// ✅ GOOD - From environment
func main() {
    cfg, _ := config.LoadConfig()
    // cfg.DBPassword = "super_secret_123" (from .env file)
    // cfg.DBHost = "192.168.1.1" (from .env file)
    db := Connect(cfg.DBPassword, cfg.DBHost)
}
```

### Config Struct

```go
type Config struct {
    // Database settings
    DBHost     string        // localhost or db.example.com
    DBPort     string        // 5432 (default PostgreSQL)
    DBUser     string        // postgres
    DBPassword string        // your_password_here
    DBName     string        // activity_tracker_db
    DBSSLMode  string        // "disable" for dev, "require" for prod

    // Server settings
    ServerPort string        // 8080 (where API listens)
    ServerEnv  string        // "development" or "production"
    CORSOrigin string        // http://localhost:3000 (frontend URL)

    // JWT authentication
    JWTSecret  string        // Random key for signing tokens
    JWTExpiry  time.Duration // How long tokens last (e.g., 24 hours)

    // Logging
    LogLevel   string        // "debug", "info", "warn", "error"
    LogFormat  string        // "json" or "text"

    // Feature flags
    EnableSync    bool       // true/false for offline sync
    EnableJobAPI  bool       // true/false for job search API
    JobAPIKey     string     // API key for job service
}
```

### Helper Functions

```go
func getEnv(key, defaultVal string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultVal
}

func getEnvBool(key string, defaultVal bool) bool {
    val := os.Getenv(key)
    if val == "" {
        return defaultVal
    }
    return val == "true" || val == "1" || val == "yes"
}
```

### GetDSN() - Database Connection

```go
func (c *Config) GetDSN() string {
    dsn := fmt.Sprintf(
        "postgres://%s:%s@%s:%s/%s?sslmode=%s",
        c.DBUser,
        c.DBPassword,
        c.DBHost,
        c.DBPort,
        c.DBName,
        c.DBSSLMode,
    )
    return dsn
}

// Output: "postgres://postgres:secret123@localhost:5432/activity_tracker_db?sslmode=disable"
```

### Development vs Production Config

**Development (.env)**
```env
SERVER_ENV=development
DB_HOST=localhost
DB_SSL_MODE=disable
CORS_ORIGIN=http://localhost:3000
LOG_LEVEL=debug
ENABLE_SYNC=true
```

**Production (.env.prod)**
```env
SERVER_ENV=production
DB_HOST=db.example.com
DB_SSL_MODE=require
CORS_ORIGIN=https://example.com
LOG_LEVEL=info
ENABLE_SYNC=true
JWT_SECRET=super-secret-key-at-least-32-chars
```

---

## OPTION 5: GO PROJECT STRUCTURE DEEP DIVE

### Project Layout

```
activity-tracker/
├── backend/
│   ├── cmd/                    # Executable entry points
│   │   └── server/
│   │       └── main.go         # Starts server
│   │
│   ├── internal/               # Private packages (not imported outside)
│   │   ├── models/
│   │   │   └── models.go
│   │   ├── handlers/
│   │   ├── services/
│   │   ├── db/
│   │   └── sync/
│   │
│   ├── pkg/                    # Public reusable packages
│   │   ├── auth/
│   │   └── utils/
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── migrations/
│   │   └── 001_initial_schema.sql
│   │
│   ├── go.mod
│   ├── go.sum
│   ├── .env.example
│   └── .env
│
├── frontend/
├── docs/
└── .gitignore
```

### Go Package Organization

#### `cmd/` Package (Entry Points)

**Purpose:** Executable programs
**Rule:** Should have a `main()` function
**Import:** Not imported by other packages

```go
// cmd/server/main.go
package main

func main() {
    // Start the server
    // Load config
    // Connect to database
    // Start listening for requests
}
```

#### `internal/` Package (Private)

**Purpose:** Private packages only used by this project
**Rule:** Cannot be imported by outside packages
**Import:** Only by files in this project

```go
// internal/models/models.go
package models

type User struct { ... }
```

**Benefit:** Other developers can't accidentally use your internal code

#### `pkg/` Package (Public)

**Purpose:** Reusable packages that could be imported elsewhere
**Rule:** Stable, well-documented public API
**Import:** Can be imported by anyone

```go
// pkg/auth/auth.go
package auth

func GenerateToken(userID int) (string, error) {
    // JWT token generation logic
}
```

### Go Module System

**File:** `backend/go.mod`

```
module activity-tracker

go 1.20
```

**What it means:**
- Project name is `activity-tracker`
- Uses Go version 1.20 or newer
- Dependencies will be added here

---

## OPTION 6: GIT & VERSION CONTROL DEEP DIVE

### `.gitignore` Explained

```gitignore
# Never commit these:
.env
.env.local
.env.*.local

# Go build artifacts
*.out
*.exe
*.dll

# Dependencies
vendor/
node_modules/

# IDE
.vscode/
.idea/

# OS
.DS_Store
Thumbs.db

# Temp files
tmp/
temp/
```

### Git Workflow

```bash
git init                                    # Create .git folder
git config user.name "madavanand108"       # Set user name
git config user.email "madavanand..."      # Set email
git add .                                  # Stage all files
git commit -m "Message"                    # Create snapshot
git log --oneline                          # View history
```

### Commit Message Best Practices

```
✅ GOOD:
- "Phase 1: Architecture & Planning - Project setup complete"
- "Add user authentication with JWT"
- "Fix food log calculation bug"

❌ BAD:
- "Update"
- "Changes"
- "Fix"
```

---

## OPTION 7: SYNC FLOW & CONFLICT RESOLUTION DEEP DIVE

### Complete Sync Flow Diagram

```
1. USER OFFLINE (No Internet)
   ├─ Does: Creates/edits food log
   ├─ Saved to: Local storage (SQLite)
   ├─ Sync queue: Entry created (synced_at = NULL)
   └─ Result: Instant feedback ✅

2. USER GOES ONLINE
   └─ App opens SyncManager

3. PHASE 1: PUSH (Upload offline changes)
   ├─ Query: SELECT * FROM sync_queue WHERE synced_at IS NULL
   ├─ Gets: All pending changes
   ├─ Creates: API request with pending data
   └─ Sends: To server endpoint /api/sync/push

4. SERVER PROCESSES PUSH
   ├─ Receives: {action: 'create', table: 'food_logs', data: {...}}
   ├─ Validates: Data looks correct
   ├─ Inserts: Into PostgreSQL
   └─ Returns: Success response

5. PHASE 2: PULL (Download remote changes)
   ├─ App requests: /api/sync/pull?lastSyncTime=...
   ├─ Server finds: All changes since last sync
   └─ App receives: Updated data

6. PHASE 3: MERGE (Combine local + remote)
   ├─ For each change:
   │  ├─ Check: Is it in local storage?
   │  ├─ No? → Add it (new data from server)
   │  ├─ Yes? → Compare timestamps (Last-Write-Wins)
   │  └─ Update: Local storage with merged version
   └─ Result: Single source of truth

7. PHASE 4: CLEANUP
   ├─ Update: sync_queue entries with synced_at = NOW()
   └─ Result: No pending changes

8. DONE! ✅
```

### Conflict Resolution Example

```
Initial state (server has):
Apple: 95 calories, updated_at: 2:00 PM

Timeline:

2:00 PM (Server):
  Edits Apple → 100 calories
  
2:30 PM (Device - Offline):
  Edits Apple → 98 calories
  
4:00 PM (Device goes online):
  Push: Sends 98 calories
  Server has conflict:
    Server version: 100, 2:00 PM
    Device version: 98, 2:30 PM
    
  Decision: Device is newer (2:30 PM > 2:00 PM)
  Result: Device version WINS! ✅
  Final: Apple = 98 calories
```

### Conflict Resolution Strategies

| Strategy | How | Pros | Cons |
|----------|-----|------|------|
| **Last-Write-Wins** | Newer timestamp wins | Simple, fast | May lose data |
| Server-Wins | Server always | Consistent | Frustrating |
| Client-Wins | Device always | User-friendly | Server corrupted |
| Manual Merge | Ask user | User control | Too many prompts |
| Operational Transform | Record operations | Intelligent | Very complex |

**We chose Last-Write-Wins** because it's simple and works for most data.

---

## OPTION 8: SQL & QUERY EXAMPLES DEEP DIVE

### Query 1: Get User by Email (Login)

```go
var user models.User
db.Where("email = ?", "jane@example.com").First(&user)

// SQL Generated:
// SELECT * FROM users WHERE email = 'jane@example.com' LIMIT 1;
```

### Query 2: Get Today's Food Logs

```go
var foodLogs []models.FoodLog
today := time.Now().Format("2006-01-02")

db.Where("user_id = ? AND date = ?", userID, today).
   Order("created_at DESC").
   Find(&foodLogs)

// SQL Generated:
// SELECT * FROM food_logs 
// WHERE user_id = 1 AND date = '2024-03-08'
// ORDER BY created_at DESC;
```

### Query 3: Calculate Total Calories Today

```go
var totalCalories int
today := time.Now().Format("2006-01-02")

db.Where("user_id = ? AND date = ?", userID, today).
   Model(&models.FoodLog{}).
   Pluck("SUM(calories)", &totalCalories)

// SQL Generated:
// SELECT SUM(calories) FROM food_logs 
// WHERE user_id = 1 AND date = '2024-03-08';

fmt.Printf("Total calories today: %d\n", totalCalories)
```

### Query 4: Get All Breakfast Items

```go
var breakfasts []models.FoodLog
today := time.Now().Format("2006-01-02")

db.Where("user_id = ? AND date = ? AND meal = ?", 
    userID, today, "breakfast").
   Find(&breakfasts)

// SQL Generated:
// SELECT * FROM food_logs 
// WHERE user_id = 1 AND date = '2024-03-08' AND meal = 'breakfast';
```

### Query 5: Get High-Protein Foods

```go
var highProtein []models.FoodLog

db.Where("user_id = ? AND protein > ?", userID, 20).
   Order("protein DESC").
   Find(&highProtein)

// SQL Generated:
// SELECT * FROM food_logs 
// WHERE user_id = 1 AND protein > 20
// ORDER BY protein DESC;
```

### Query 6: Get Active Goals

```go
var activeGoals []models.ActivityTarget

db.Where("user_id = ? AND status = ?", userID, "active").
   Order("start_date DESC").
   Find(&activeGoals)

// SQL Generated:
// SELECT * FROM activity_targets 
// WHERE user_id = 1 AND status = 'active'
// ORDER BY start_date DESC;
```

### Query 7: Get Unsynced Changes

```go
var unsynced []models.SyncQueue

db.Where("user_id = ? AND synced_at IS NULL", userID).
   Order("created_at ASC").
   Find(&unsynced)

// SQL Generated:
// SELECT * FROM sync_queue 
// WHERE user_id = 1 AND synced_at IS NULL
// ORDER BY created_at ASC;

// This is what gets sent to server!
for _, change := range unsynced {
    fmt.Printf("Action: %s, Table: %s\n",
        change.Action, change.Table)
}
```

### Query 8: Find Routines with Specific Task

```go
var routines []models.MorningRoutine

// JSONB query
db.Where("user_id = ? AND date = ? AND tasks @> ?",
    userID, 
    "2024-03-08",
    `[{"name":"Meditation"}]`).
   Find(&routines)

// SQL Generated:
// SELECT * FROM morning_routines 
// WHERE user_id = 1 
// AND date = '2024-03-08'
// AND tasks @> '[{"name":"Meditation"}]';
```

### Query 9: Create with AUTO_INCREMENT

```go
foodLog := models.FoodLog{
    UserID:   1,
    Date:     time.Now(),
    Meal:     "breakfast",
    FoodItem: "Eggs",
    Calories: 150,
}

result := db.Create(&foodLog)
// foodLog.ID is now 101 (auto-assigned)
// foodLog.CreatedAt is now set

// Also add to sync queue
syncEntry := models.SyncQueue{
    UserID:   1,
    Table:    "food_logs",
    Action:   "create",
    RecordID: foodLog.ID,
}
db.Create(&syncEntry)
```

### Query 10: Update

```go
// Update calories
db.Model(&models.FoodLog{}).
   Where("id = ?", 101).
   Update("calories", 160)

// SQL Generated:
// UPDATE food_logs SET calories = 160, updated_at = NOW()
// WHERE id = 101;

// Create sync queue entry for sync
db.Create(&models.SyncQueue{
    UserID:   1,
    Table:    "food_logs",
    Action:   "update",
    RecordID: 101,
})
```

### Query 11: Transaction (All or Nothing)

```go
tx := db.BeginTx(context.Background(), nil)

// Create food log
foodLog := &models.FoodLog{...}
if err := tx.Create(foodLog).Error; err != nil {
    tx.Rollback()  // Undo everything
    return err
}

// Create sync entry
syncEntry := &models.SyncQueue{
    RecordID: foodLog.ID,
}
if err := tx.Create(syncEntry).Error; err != nil {
    tx.Rollback()  // Undo everything
    return err
}

// All succeeded
tx.Commit()  // Save both changes
```

---

## OPTION 9: JWT AUTHENTICATION DEEP DIVE

### What is JWT?

**JWT = JSON Web Token**

A token is a secure string that proves who you are.

```
Example JWT:
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.
eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkphbmUiLCJpYXQiOjE1MTYyMzkwMjJ9.
SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c

Structure:
[Header].[Payload].[Signature]
```

### How JWT Authentication Works

**Step 1: User Logs In**

```go
func Login(c *gin.Context) {
    var loginReq struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    
    c.BindJSON(&loginReq)
    
    // Find user
    var user models.User
    db.Where("email = ?", loginReq.Email).First(&user)
    
    // Check password
    if !bcrypt.CompareHashAndPassword(
        []byte(user.Password), 
        []byte(loginReq.Password)) {
        c.JSON(401, gin.H{"error": "Invalid password"})
        return
    }
    
    // Create JWT token
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "user_id": user.ID,
        "exp":     time.Now().Add(24 * time.Hour).Unix(),
    })
    
    tokenString, _ := token.SignedString([]byte(cfg.JWTSecret))
    
    // Send to client
    c.JSON(200, gin.H{
        "token": tokenString,
        "user_id": user.ID,
    })
}
```

**Step 2: Client Sends Token with Requests**

```
GET /api/food/logs
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

**Step 3: Server Verifies Token**

```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get token from header
        authHeader := c.GetHeader("Authorization")
        tokenString := authHeader[7:]  // Remove "Bearer "
        
        // Verify token signature
        token, err := jwt.ParseWithClaims(tokenString, &jwt.MapClaims{},
            func(token *jwt.Token) (interface{}, error) {
                return []byte(cfg.JWTSecret), nil
            })
        
        if err != nil || !token.Valid {
            c.JSON(401, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        // Extract user ID
        claims := token.Claims.(*jwt.MapClaims)
        userID := int((*claims)["user_id"].(float64))
        
        // Store in context
        c.Set("user_id", userID)
        c.Next()
    }
}

// In handler
func GetFoodLogs(c *gin.Context) {
    userID := c.GetInt("user_id")
    
    var foods []models.FoodLog
    db.Where("user_id = ?", userID).Find(&foods)
    
    c.JSON(200, foods)
}
```

### JWT Token Structure

#### Part 1: Header
```json
{
  "alg": "HS256",
  "typ": "JWT"
}

Base64: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9
```

#### Part 2: Payload (Claims)
```json
{
  "user_id": 1,
  "email": "jane@example.com",
  "exp": 1678282800,
  "iat": 1678196400
}

Base64: eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkphbmUi...
```

#### Part 3: Signature
```
HMAC-SHA256(Header + Payload + Secret)
= SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c
```

### Token Lifecycle

```
1. LOGIN (Generate)
   User submits credentials
   → Server creates token
   → Token expires in 24 hours
   → Client stores token

2. API REQUESTS (Use)
   Client sends: Authorization: Bearer TOKEN
   → Server verifies signature
   → Server checks expiry
   → If valid, process request
   → If invalid, return 401

3. TOKEN EXPIRY (Refresh)
   After 24 hours:
   → Token expired
   → Server rejects
   → Client must login again
```

### Security Best Practices

**✅ DO**
- Use strong secret (32+ characters)
- Hash passwords before storing
- Store token securely (httpOnly cookies)
- Set short expiry (24 hours)
- Always verify signature

**❌ DON'T**
- Hardcode secret in code
- Store plaintext passwords
- Send token in URL
- Trust client-provided user ID or is_admin
- Send password in response

---

## SUMMARY & NEXT STEPS

### What You've Learned

1. **Offline-First Architecture** - Works locally, syncs when online
2. **Data Models** - 7 structures for all features
3. **Database Design** - SQL schema with relationships
4. **Configuration** - Type-safe config loading
5. **Go Structure** - Project organization
6. **Git Workflow** - Version control & commits
7. **Sync Flow** - Push → Pull → Merge → Cleanup
8. **SQL Queries** - Common patterns and examples
9. **JWT Auth** - Token generation & verification

### Key Files Created

| File | Purpose |
|------|---------|
| `backend/go.mod` | Go module definition |
| `backend/internal/models/models.go` | 7 data structures |
| `backend/migrations/001_initial_schema.sql` | Database schema |
| `backend/config/config.go` | Configuration loader |
| `backend/.env.example` | Config template |
| `docs/PHASE1_LEARNING.md` | Original learning guide |
| `README.md` | Project overview |
| `PHASE1_SUMMARY.md` | Phase recap |
| `.gitignore` | Git ignore rules |

### Phase 2: Backend Implementation (Coming Up!)

When you're ready to continue after your break, Phase 2 will include:

1. Install Go dependencies
2. Setup database connection
3. Create API handlers
4. Implement authentication
5. Build sync manager
6. Write tests

---

**Status: Phase 1 Complete ✅**
**Next: Phase 2 Backend Implementation 🚀**

