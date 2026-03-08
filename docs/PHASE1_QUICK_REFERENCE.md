# 📚 PHASE 1 QUICK REFERENCE GUIDE

A one-page cheat sheet for all Phase 1 concepts.

---

## 🏗️ ARCHITECTURE AT A GLANCE

```
┌─────────────────────────────────────────┐
│     OFFLINE-FIRST ARCHITECTURE          │
├─────────────────────────────────────────┤
│                                          │
│  User Action                            │
│     ↓                                    │
│  Save to Local Storage (INSTANT) ✅     │
│     ├─ food_logs table                  │
│     ├─ morning_routines table           │
│     └─ sync_queue entry (pending)       │
│     ↓                                    │
│  Is Online?                             │
│     ├─ NO → Keep working, sync later    │
│     └─ YES → Start sync process         │
│           ├─ PUSH: Upload changes       │
│           ├─ PULL: Download updates     │
│           ├─ MERGE: Combine (Latest wins)
│           └─ CLEANUP: Mark synced       │
│     ↓                                    │
│  Cloud Storage (PostgreSQL) Updated ✅  │
│                                          │
└─────────────────────────────────────────┘
```

---

## 📊 7 DATA MODELS (Quick View)

```
USER
├─ id, email (unique), password (hashed)
├─ name, created_at, updated_at
└─ last_sync_at (tracks sync)

MORNING_ROUTINE
├─ id, user_id, date
├─ tasks (JSON: flexible), notes
└─ synced_at (NULL = pending)

FOOD_LOG
├─ id, user_id, date
├─ meal, food_item, calories
├─ protein, carbs, fat (separate for queries)
└─ synced_at

ACTIVITY_TARGET
├─ id, user_id, title, category
├─ goal, current (progress), unit
├─ frequency, status
├─ start_date, end_date (NULL = ongoing)
└─ synced_at

COURSE
├─ id, user_id, title, platform
├─ status, progress (percent)
├─ total_lessons, completed_lessons
├─ notes, enrolled_at, completed_at
└─ synced_at

JOB_APPLICATION (Cloud-Only)
├─ id, user_id, company_name, job_title
├─ status, notes, applied_at
└─ synced_at

SYNC_QUEUE (Heart of Offline-First)
├─ id, user_id, table_name
├─ action (create/update/delete), record_id
├─ data (JSON payload)
├─ created_at
└─ synced_at (NULL = pending)
```

---

## 🗄️ DATABASE KEY CONCEPTS

| Concept | What | Why |
|---------|------|-----|
| **PRIMARY KEY** | `id SERIAL` | Unique identifier for each row |
| **FOREIGN KEY** | `user_id REFERENCES users(id)` | Links to parent, ensures integrity |
| **UNIQUE INDEX** | Unique constraint | Prevents duplicates |
| **INDEX** | Speed up searches | Fast lookups (like book index) |
| **JSONB** | JSON data type | Flexible, queryable JSON |
| **NULL** | Empty value | `synced_at = NULL` means pending |
| **CASCADE** | ON DELETE CASCADE | Delete child records automatically |

---

## ⚙️ CONFIGURATION SYSTEM

```go
type Config struct {
    // Database
    DBHost, DBPort, DBUser, DBPassword, DBName, DBSSLMode
    
    // Server
    ServerPort, ServerEnv, CORSOrigin
    
    // JWT
    JWTSecret, JWTExpiry
    
    // Logging & Features
    LogLevel, LogFormat, EnableSync, EnableJobAPI
}

// Load from .env file
cfg, _ := config.LoadConfig()

// Use in code
db := Connect(cfg.GetDSN())  // postgres://user:pass@host:port/db
```

---

## 📁 GO PROJECT STRUCTURE

```
backend/
├── cmd/           # Executables (main functions)
│   └── server/main.go
├── internal/      # Private packages (not importable outside)
│   ├── models/    # Data structures (7 models)
│   ├── handlers/  # API endpoints
│   ├── services/  # Business logic
│   ├── db/        # Database operations
│   └── sync/      # Sync manager
├── pkg/           # Public reusable packages
│   ├── auth/      # JWT tokens
│   └── utils/     # Helpers
├── config/        # Configuration
├── migrations/    # SQL schemas
├── go.mod         # Module definition
└── .env           # Secrets (never commit!)
```

---

## 🔄 SYNC FLOW (4 PHASES)

```
PHASE 1: PUSH (Upload Offline Changes)
  Query: SELECT * FROM sync_queue WHERE synced_at IS NULL
  Send to: POST /api/sync/push
  Body: [{table, action, record_id, data}...]
  
PHASE 2: PULL (Download Remote Changes)
  Request: GET /api/sync/pull?lastSyncTime=...
  Receive: All changes from server
  
PHASE 3: MERGE (Combine Changes)
  For each change:
    - Check if exists locally
    - No? Add it
    - Yes? Compare timestamps (Last-Write-Wins)
    - Update local storage
  
PHASE 4: CLEANUP (Mark as Synced)
  UPDATE sync_queue SET synced_at = NOW()
  WHERE id IN (synced_ids)
```

---

## 🔐 JWT AUTHENTICATION

```
LOGIN: User submits email + password
  ↓
  Server verifies → Creates JWT token
  ↓
  Returns token to client

API REQUESTS: Client sends token in header
  Header: Authorization: Bearer eyJhbGci...
  ↓
  Server verifies signature
  ↓
  If valid: Process request with user_id
  ↓
  If invalid: Return 401 Unauthorized

TOKEN STRUCTURE:
  [Header].[Payload].[Signature]
  
  Header: {alg: "HS256", typ: "JWT"}
  Payload: {user_id: 1, exp: timestamp}
  Signature: HMAC_SHA256(header+payload+secret)
```

---

## 📝 COMMON SQL QUERIES

```go
// Get user by email
db.Where("email = ?", "jane@example.com").First(&user)

// Get today's food logs
db.Where("user_id = ? AND date = ?", userID, today).Find(&logs)

// Total calories today
db.Model(&FoodLog{}).Pluck("SUM(calories)", &total)

// Get unsynced changes
db.Where("user_id = ? AND synced_at IS NULL", userID).Find(&pending)

// Get high-protein foods
db.Where("protein > ?", 20).Order("protein DESC").Find(&foods)

// Find with JSON
db.Where("tasks @> ?", `[{"name":"Meditation"}]`).Find(&routines)
```

---

## ✅ SECURITY CHECKLIST

| What | Do ✅ | Don't ❌ |
|------|------|---------|
| **Passwords** | Hash with bcrypt | Store plaintext |
| **.env file** | Use .gitignore | Commit to git |
| **JWT Secret** | 32+ random chars | Hardcode in code |
| **API Tokens** | Store securely | Send in URL |
| **User Claims** | Trust server | Trust client |
| **Passwords API** | Never return | Send in response |

---

## 🎯 CONFLICT RESOLUTION: LAST-WRITE-WINS

```
When same record edited in 2 places:

Timeline:
  2:00 PM (Server):  Apple calories = 100
  2:30 PM (Device):  Apple calories = 98 (offline)
  4:00 PM (Online):  Sync happens

Timestamps:
  Server version: 2:00 PM
  Device version: 2:30 PM
  
Decision: Device is newer (2:30 > 2:00)
Result: Device version WINS! ✅
Final: Apple calories = 98
```

---

## 📋 GORM TAGS QUICK REFERENCE

```go
`gorm:"primaryKey"`       // Primary key
`gorm:"uniqueIndex"`      // Unique constraint
`gorm:"type:jsonb"`       // JSONB column
`gorm:"default:CURRENT_TIMESTAMP"`  // Default value
`json:"-"`                // Don't include in JSON
`json:"field_name"`       // Include with this name
`sql:"not null"`          // Database constraint
```

---

## 🔧 GIT WORKFLOW

```bash
# Setup
git init
git config user.name "Your Name"
git config user.email "email@example.com"

# Commit
git add .
git commit -m "Descriptive message"

# View history
git log --oneline

# Create branch
git checkout -b feature/name

# Merge
git checkout main
git merge feature/name
```

---

## 📈 PROGRESS CALCULATIONS

```go
// Activity Target Progress
progress := (current * 100) / goal
// (7500 * 100) / 10000 = 75%

// Course Progress
progress := (completedLessons * 100) / totalLessons
// (25 * 100) / 40 = 62.5%

// Completion Check
if current >= goal {
    status = "completed"
}
```

---

## 🌐 API ENDPOINTS (PHASE 2)

```
Authentication:
  POST /api/auth/register
  POST /api/auth/login

Food Logs:
  POST /api/food/logs          (create)
  GET  /api/food/logs          (read)
  PUT  /api/food/logs/:id      (update)
  DELETE /api/food/logs/:id    (delete)

Sync:
  POST /api/sync/push          (upload)
  GET  /api/sync/pull          (download)
  GET  /api/sync/status        (sync state)
```

---

## 📚 FILES CREATED IN PHASE 1

```
backend/
├── go.mod                     ← Module definition
├── internal/models/models.go  ← 7 models (400 lines)
├── migrations/001_initial_schema.sql  ← 7 tables (450 lines)
├── config/config.go           ← Config loader (150 lines)
└── .env.example              ← Config template

docs/
├── PHASE1_LEARNING.md         ← Original guide
├── PHASE1_DEEP_DIVE_COMPLETE.md  ← All 9 topics
├── HOW_TO_CONVERT_TO_PDF.md   ← PDF conversion
└── PHASE1_QUICK_REFERENCE.md  ← This file!

root/
├── README.md                  ← Project overview
├── PHASE1_SUMMARY.md          ← Phase recap
└── .gitignore                ← Git ignore rules
```

---

## 🚀 NEXT: PHASE 2 CHECKLIST

When you return in 2 hours:

- [ ] Review this quick reference
- [ ] Understand offline-first concept
- [ ] Know the 7 models by heart
- [ ] Understand sync flow
- [ ] Ready to code!

**Phase 2 will include:**
1. Go dependency installation
2. Database connection setup
3. API handlers implementation
4. JWT authentication
5. Sync manager logic
6. Testing

---

## 🎓 KEY TAKEAWAYS

✅ **Offline-First** = Works locally, syncs when online

✅ **3 Layers** = Local → Sync Queue → Cloud

✅ **7 Models** = User, Routine, Food, Target, Course, Job, SyncQueue

✅ **Sync Queue** = Heart of offline-first (tracks pending changes)

✅ **Last-Write-Wins** = Latest timestamp wins conflicts

✅ **Configuration** = Type-safe env var loading

✅ **Git** = Version control everything

✅ **JWT** = Secure token authentication

---

## 📞 QUICK LINKS

- **Deep Dive:** `docs/PHASE1_DEEP_DIVE_COMPLETE.md`
- **Learning Guide:** `docs/PHASE1_LEARNING.md`
- **PDF Convert Guide:** `docs/HOW_TO_CONVERT_TO_PDF.md`
- **Code:** `backend/internal/models/models.go`
- **Schema:** `backend/migrations/001_initial_schema.sql`

---

**Phase 1: Complete ✅**
**Enjoy your break! See you in 2 hours for Phase 2! 🚀**

