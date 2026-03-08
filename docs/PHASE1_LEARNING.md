# PHASE 1: PLANNING & ARCHITECTURE - Complete Learning Guide

## 📚 Part A: Core Concepts Explained

### 1. What is Offline-First Architecture?

**Concept:** Your app works **independently without internet**, then automatically syncs when online.

#### Traditional Approach (Cloud-Only):
```
User → Internet? → Yes → Send to Server → Stored
                ↓
               No → Can't do anything ❌
```

#### Offline-First Approach:
```
User Action → Save to Device Storage (Instant) ✅
           ↓
        Is Online? → Yes → Sync to Cloud automatically
           ↓
           No → Works fine anyway! Data queued locally
```

#### Real-World Example:

**Scenario 1: Add Food Log While Offline**
```
User at gym (no WiFi):
- Record: "Ate banana at 3 PM"
- Click Save
- Instantly saved to phone's local storage
- User sees confirmation immediately ✅
- No wait, no error, works perfectly
```

**Scenario 2: Phone Reconnects to Internet**
```
- App detects network connection
- Automatically starts sync process
- Sends food log to cloud server
- Server saves it to main database
- Local sync queue cleared
- User doesn't need to do anything 🚀
```

### Why This Matters:
- ✅ **Faster UX**: Instant feedback, no waiting for server
- ✅ **Reliable**: Works even without internet
- ✅ **Better**: Real-time notifications still work
- ✅ **Scalable**: Less server load (batch syncs)

---

### 2. Data Flow Architecture

```
┌─────────────────────────────────────────────────────┐
│           OFFLINE-FIRST ARCHITECTURE                │
├─────────────────────────────────────────────────────┤
│                                                       │
│  User adds food log while offline:                  │
│                                                       │
│  1. Local Storage (IndexedDB/SQLite)                │
│     ↓                                                │
│     food_logs table gets new entry                  │
│     ↓                                                │
│  2. Sync Queue (pending changes)                    │
│     ↓                                                │
│     sync_queue entry created                        │
│     ↓                                                │
│  3. Sync Manager detects internet                   │
│     ↓                                                │
│  4. Push Phase: Upload to server                    │
│     ↓                                                │
│  5. Cloud Storage (PostgreSQL)                      │
│     ↓                                                │
│     Server's food_logs table updated                │
│     ↓                                                │
│  6. Pull Phase: Download any remote changes         │
│     ↓                                                │
│  7. Merge: Combine local + remote changes           │
│     ↓                                                │
│  8. Clear sync_queue (mark as synced)               │
│     ↓                                                │
│  ✅ Done! Data is everywhere                        │
│                                                       │
└─────────────────────────────────────────────────────┘
```

---

### 3. Database Relationships Explained

#### Three Storage Layers:

#### Layer 1: LOCAL STORAGE (Device/Browser)
**What:** SQLite (mobile) or IndexedDB (web)
**Where:** User's device
**Purpose:** Instant reads/writes, no network calls
**Data:** All feature data (food logs, routines, etc.)

```
Device Storage
├── food_logs (saved immediately)
├── morning_routines (saved immediately)
├── activity_targets (saved immediately)
├── courses (saved immediately)
└── sync_queue (pending changes)
```

#### Layer 2: CLOUD STORAGE (PostgreSQL Server)
**What:** PostgreSQL database
**Where:** Cloud server
**Purpose:** Persistent storage, cross-device sync
**Data:** Only cloud-enabled features + user data

```
Cloud Database
├── users
├── food_logs (synced from local)
├── morning_routines (synced from local)
├── activity_targets (synced from local)
├── courses (synced from local)
├── job_applications (cloud-only)
└── sync_queue (tracks what's pending)
```

#### Layer 3: SYNC STATE (Tracking)
**Purpose:** Know what's been synced
**Key Column:** `synced_at`

```
synced_at = NULL      → Not yet synced to cloud
synced_at = timestamp → Already synced, date shown
```

---

### 4. Model Classes Explained

#### User Model
```go
type User struct {
    ID        int       // Unique identifier
    Email     string    // Login username (unique)
    Password  string    // Hashed password (never expose)
    Name      string    // Display name
    LastSyncAt time.Time // When last synced with cloud
}
```

**Why This Structure:**
- Email is unique → prevents duplicate accounts
- Password is hashed → security (plaintext never stored)
- LastSyncAt helps tracking → know when to pull updates

#### MorningRoutine Model
```go
type MorningRoutine struct {
    ID       int       // Which routine entry
    UserID   int       // Whose routine
    Date     time.Time // Which day (YYYY-MM-DD format)
    Tasks    string    // JSON array of tasks
    Notes    string    // Additional notes
    SyncedAt *time.Time // NULL = not synced yet
}
```

**Why JSONB for Tasks:**
Tasks are flexible - different users have different routines:
```json
// User A's morning routine
{
  "tasks": [
    {
      "name": "Meditation",
      "completed": true,
      "duration_minutes": 10
    },
    {
      "name": "Exercise",
      "completed": false,
      "duration_minutes": 30
    }
  ]
}

// User B's morning routine (different!)
{
  "tasks": [
    {
      "name": "Cold shower",
      "completed": true
    },
    {
      "name": "Journal",
      "completed": false
    }
  ]
}
```

#### FoodLog Model
```go
type FoodLog struct {
    ID       int       // Which food log entry
    UserID   int       // Whose food log
    Date     time.Time // When eaten
    Meal     string    // "breakfast", "lunch", "dinner", "snack"
    FoodItem string    // What was eaten
    Calories int       // How many calories
    Protein  float64   // Nutritional info in grams
    Carbs    float64
    Fat      float64
    Notes    string    // Special preparation, allergies, etc.
    SyncedAt *time.Time // Sync tracking
}
```

**Why Separate Nutritional Columns:**
- Fast queries: "Show me foods over 500 calories"
- Analytics: "How much protein did I eat this week?"
- Filtering: "Foods with less than 10g carbs"

#### ActivityTarget Model
```go
type ActivityTarget struct {
    ID        int       // Which goal
    UserID    int       // Whose goal
    Title     string    // "Walk 10,000 steps"
    Goal      int       // 10000
    Current   int       // 7500 (progress)
    Frequency string    // "daily", "weekly", "monthly"
    Status    string    // "active", "completed", "abandoned"
    EndDate   *time.Time // NULL = ongoing
    SyncedAt  *time.Time
}
```

**Why `*time.Time` (pointer)?**
- `*time.Time` can be NULL → goal never ends
- `time.Time` must have a value → always needs date
- Use pointers for optional fields

#### Course Model
```go
type Course struct {
    ID               int       // Which course
    UserID           int       // Whose course
    Title            string    // Course name
    Status           string    // "enrolled", "completed", "dropped"
    Progress         int       // 0-100 percentage
    CompletedLessons int       // 15 learned
    TotalLessons     int       // 40 total
    SyncedAt         *time.Time
}
```

**Progress Calculation:**
```
Progress = (CompletedLessons / TotalLessons) * 100
Example: (15 / 40) * 100 = 37.5% complete
```

#### JobApplication Model (Cloud-Only)
```go
type JobApplication struct {
    ID          int       // Which application
    UserID      int       // Whose application
    CompanyName string    // "Google"
    JobTitle    string    // "Senior Backend Engineer"
    Status      string    // "applied", "rejected", "interview", "offered"
    Notes       string    // Interview feedback, salary offer details
    AppliedAt   time.Time // When you submitted
    SyncedAt    *time.Time
}
```

**Why Cloud-Only:**
- Requires external API integration (Indeed, LinkedIn, etc.)
- Real-time job search needs internet anyway
- User won't need offline access to job data

#### SyncQueue Model (The Heart!)
```go
type SyncQueue struct {
    ID       int       // Queue entry ID
    UserID   int       // Whose data
    Table    string    // "food_logs", "morning_routines", etc.
    Action   string    // "create", "update", "delete"
    RecordID int       // Which record changed
    Data     string    // The actual JSON data to sync
    CreatedAt time.Time
    SyncedAt  *time.Time // NULL = pending, timestamp = done
}
```

**How Sync Queue Works:**

Step 1: User adds food log offline
```
INSERT INTO food_logs (user_id, meal, calories) 
VALUES (1, 'breakfast', 350);
-- Returns record_id = 42

INSERT INTO sync_queue (user_id, table_name, action, record_id, data) 
VALUES (1, 'food_logs', 'create', 42, '{"meal":"breakfast","calories":350}');
```

Step 2: User goes online
```
SELECT * FROM sync_queue WHERE synced_at IS NULL;
-- Returns pending changes
-- Sends to server
```

Step 3: Server processes
```
Server receives: {action: 'create', table: 'food_logs', data: {...}}
Server creates record in its PostgreSQL
Returns: "Success"
```

Step 4: Mark as synced
```
UPDATE sync_queue 
SET synced_at = NOW() 
WHERE id = [queue_entry_id];
```

---

### 5. Key Database Concepts

#### PRIMARY KEY
```sql
id SERIAL PRIMARY KEY
```
- Unique identifier for each row
- Automatically increments (1, 2, 3, ...)
- Used to find specific records

#### FOREIGN KEY
```sql
user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE
```
- Links to parent table
- Ensures data integrity
- ON DELETE CASCADE: Delete all child records if parent deleted

#### INDEX
```sql
CREATE INDEX idx_food_logs_user_date ON food_logs(user_id, date);
```
- Speeds up searches
- "Find all food logs for user 1 on date 2024-03-08" → instant
- Without index → slow scan of all rows

#### UNIQUE INDEX
```sql
CREATE UNIQUE INDEX idx_morning_routines_user_date ON morning_routines(user_id, date);
```
- Prevents duplicates
- Can't have two morning routine entries for same user on same day

#### JSONB
```sql
tasks JSONB NOT NULL DEFAULT '[]'
```
- Stores JSON objects/arrays in database
- Flexible structure (no schema required)
- Can query inside JSON: `WHERE tasks @> '...'`

---

## 📁 Part B: Project Structure Explained

```
activity-tracker/
│
├── backend/                     # Go REST API
│   │
│   ├── cmd/
│   │   └── server/
│   │       └── main.go         # Entry point (starts server)
│   │
│   ├── internal/               # Private packages (not reusable outside project)
│   │   ├── models/
│   │   │   └── models.go      # Data structures (User, FoodLog, etc.)
│   │   │
│   │   ├── handlers/           # API endpoints (GET /api/food, POST /api/food, etc.)
│   │   │   └── food_handler.go
│   │   │   └── auth_handler.go
│   │   │
│   │   ├── services/           # Business logic (validation, calculations)
│   │   │   └── food_service.go
│   │   │   └── sync_service.go
│   │   │
│   │   ├── db/                 # Database connection & queries
│   │   │   └── connection.go
│   │   │
│   │   └── sync/               # Offline sync logic
│   │       └── sync_manager.go
│   │
│   ├── pkg/                    # Public reusable packages
│   │   ├── auth/              # JWT token generation/verification
│   │   └── utils/             # Helper functions
│   │
│   ├── config/
│   │   └── config.go          # Load environment variables
│   │
│   ├── migrations/
│   │   └── 001_initial_schema.sql  # Database schema
│   │
│   ├── go.mod                  # Dependency list
│   ├── go.sum                  # Dependency versions (locked)
│   ├── .env.example            # Configuration template
│   └── .env                    # Actual configuration (DON'T commit)
│
├── frontend/                    # React Web App
│   ├── src/
│   │   ├── components/        # Reusable UI pieces
│   │   ├── pages/             # Full pages
│   │   ├── services/          # API calls to backend
│   │   ├── db/                # IndexedDB for local storage
│   │   ├── sync/              # Sync manager logic
│   │   └── hooks/             # React custom hooks
│   └── package.json
│
├── docs/                       # Documentation
│   └── PHASE1_LEARNING.md     # This file!
│
└── README.md                   # Project overview
```

---

## 🏗️ Part C: Technology Stack Decisions

### Backend: Go (Golang)

**Why Go?**
```
Advantage 1: FAST
- Compiles to single binary (no runtime dependency)
- Fast execution (C-level performance)
- Great for APIs handling thousands of requests

Advantage 2: SIMPLE
- Small, clean syntax
- Less boilerplate than Java
- Easier to read and maintain

Advantage 3: BUILT-IN CONCURRENCY
- Goroutines for parallel operations
- Channels for communication between parallel tasks
- Perfect for sync operations (push + pull simultaneously)

Advantage 4: GREAT FOR APIs
- Gin framework: Lightweight web framework
- GORM: ORM for database queries
- Easy JWT implementation
```

**Example Go API:**
```go
// A simple API endpoint in Go
func CreateFoodLog(c *gin.Context) {
    // Get user ID from JWT token
    userID := c.GetInt("user_id")
    
    // Parse request JSON
    var foodLog models.FoodLog
    c.BindJSON(&foodLog)
    
    // Validate data
    if foodLog.Calories < 0 {
        c.JSON(400, gin.H{"error": "Calories must be positive"})
        return
    }
    
    // Save to database
    if err := db.Create(&foodLog).Error; err != nil {
        c.JSON(500, gin.H{"error": "Failed to save"})
        return
    }
    
    // Return success
    c.JSON(201, foodLog)
}

// That's it! One function handles POST /api/food
```

### Database: PostgreSQL

**Why PostgreSQL?**
```
Advantage 1: Reliable
- ACID compliance (data never corrupts)
- Transactions (multiple operations all-or-nothing)
- Crash recovery

Advantage 2: Great for Offline-First
- JSONB support (perfect for sync data)
- Advanced indexing (queries stay fast even with 1M rows)
- Native UUID support

Advantage 3: Scalable
- Handles terabytes of data
- Connection pooling for high traffic
- Replication for backup

Advantage 4: SQL Standard
- Same SQL knowledge works everywhere
- Lots of tools and libraries
```

### Frontend: React + IndexedDB

**Why React?**
```
- Popular (lot of learning resources)
- Component-based (organize code logically)
- Good offline support libraries available
- Works on web, mobile (React Native)
```

**Why IndexedDB (for browser)?**
```
- Built into every modern browser
- No setup required
- Can store huge amounts of data
- Supports complex queries on JSON
- Perfect for offline storage
```

**Why SQLite (for mobile)?**
```
- Same SQL knowledge
- Lightweight (< 5MB)
- Industry standard mobile database
- Perfect for offline storage on phones
```

---

## 🔄 Part D: Offline Sync Strategy

### Conflict Resolution Strategy: Last-Write-Wins

**Problem:** What if user edits record offline, and server has newer version?

**Solution:** Last edit timestamp wins

```
Scenario:
- Cloud has: version 2 (edited at 2:00 PM)
- Local has: version 3 (edited at 3:00 PM while offline)

Conflict:
- Local change time: 3:00 PM
- Cloud change time: 2:00 PM
- Result: Local wins (3:00 PM > 2:00 PM) ✅
- Final version: Local data merged to cloud
```

### Sync Flow Diagram

```
┌─────────────────────────────────────────┐
│   USER GOES ONLINE (Network detected)   │
└──────────────────┬──────────────────────┘
                   │
                   ▼
        ┌──────────────────┐
        │ SYNC MANAGER     │
        │ Starts process   │
        └────────┬─────────┘
                 │
        ┌────────▼─────────┐
        │  PHASE 1: PUSH   │
        │ Upload offline   │
        │ changes to cloud │
        └────────┬─────────┘
                 │
        ┌────────▼──────────┐
        │ Read sync_queue   │
        │ (pending changes) │
        │ Send to server    │
        └────────┬──────────┘
                 │
        ┌────────▼─────────┐
        │ PHASE 2: PULL    │
        │ Download remote  │
        │ updates          │
        └────────┬─────────┘
                 │
        ┌────────▼──────────┐
        │ PHASE 3: MERGE    │
        │ Resolve conflicts │
        │ Update local DB   │
        └────────┬──────────┘
                 │
        ┌────────▼──────────┐
        │ PHASE 4: CLEANUP  │
        │ Clear sync_queue  │
        │ Mark as synced    │
        └────────┬──────────┘
                 │
              ✅ COMPLETE
```

---

## 📋 Part E: Feature Priority Breakdown

### TIER 1: Core Offline Features (Must Have)
```
✅ Morning Routine Tracker
   - Add daily tasks (Meditation, Exercise, etc.)
   - Mark as completed
   - Works 100% offline
   - Syncs when online

✅ Food Log
   - Record meals and calories
   - Track nutritional info
   - Works offline instantly
   - Syncs when online

✅ Activity Targets
   - Set daily/weekly goals
   - Track progress
   - Visual indication (X/100)
   - Works offline

✅ Course Tracking
   - Track course enrollment
   - Monitor progress
   - Offline course content
   - Syncs progress online
```

### TIER 2: Online-Enhanced Features
```
✅ Cloud Sync
   - Automatic sync when online
   - Conflict resolution
   - Cross-device sync

✅ Job Application Tracker (Cloud-Only)
   - Search jobs (needs internet)
   - Track applications
   - Follow-up reminders
   - Notes on interviews/offers

✅ Analytics
   - Weekly reports
   - Progress charts
   - Insights
```

---

## 🎯 Part F: Development Checklist for Today

**Phase 1 Objectives (Already Done!):**
- [x] Project structure created
- [x] Go module initialized
- [x] Data models defined (7 models)
- [x] Database schema designed (7 tables)
- [x] Configuration system setup
- [x] Documentation written

**Next Steps (Phase 2 onward):**
- [ ] Install Go dependencies
- [ ] Create main.go entry point
- [ ] Setup database connection (GORM)
- [ ] Implement database migration
- [ ] Create API handlers for food logs
- [ ] Implement JWT authentication
- [ ] Setup sync manager

---

## 📚 Further Learning Resources

### Go Language
- Go Tour: https://go.dev/tour/welcome/1
- Go by Example: https://gobyexample.com/

### PostgreSQL
- PostgreSQL Tutorial: https://www.postgresql.org/docs/current/tutorial.html
- JSONB Guide: https://www.postgresql.org/docs/current/datatype-json.html

### REST APIs
- REST API Best Practices: https://restfulapi.net/
- HTTP Methods: GET, POST, PUT, DELETE

### Offline-First Architecture
- https://www.inkandswitch.com/local-first-software/
- Conflict Resolution strategies

---

## ✅ Summary

**What You Now Understand:**
1. Offline-first architecture (data works locally, syncs online)
2. Three-layer storage (Local → Sync Queue → Cloud)
3. 7 data models and why each field exists
4. PostgreSQL schema with proper relationships
5. Why this tech stack was chosen
6. How sync conflicts are resolved
7. Feature prioritization (core vs. enhanced)

**Project Status:**
- ✅ Phase 1 Complete
- 📂 Directory structure created
- 📄 All models defined
- 🗄️ Database schema designed
- ⚙️ Configuration system ready

**Next Phase:** Backend implementation (Go API endpoints)

