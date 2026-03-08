# Activity Tracker - Offline-First App

A comprehensive **daily activity tracking application** with offline-first architecture. Track your morning routines, food consumption, activity targets, skill courses, and job applications - works seamlessly offline and syncs automatically when online.

## 🎯 Features

### Core Features (Offline-First)
- ✅ **Morning Routine Tracker** - Daily checklist with time tracking
- ✅ **Food Consumption Log** - Track meals, calories, and nutrients
- ✅ **Activity Targets** - Set and monitor daily/weekly goals
- ✅ **Skill Courses** - Track enrollment and progress
- ✅ **Offline Support** - Works completely offline with local storage

### Advanced Features (Online)
- 🌍 **Cloud Sync** - Automatic sync when internet returns
- 💼 **Job Search** - Track job applications and application status
- 📊 **Analytics** - Weekly/monthly reports and insights
- 🔄 **Cross-Device Sync** - Access data across devices

## 🏗️ Architecture

```
Offline-First Architecture:
User Action → Local Storage (Instant) → Sync Queue → Cloud (when online)
```

### Technology Stack

| Component | Technology |
|-----------|------------|
| **Backend API** | Go (Gin) |
| **Local Storage** | SQLite (Mobile) / IndexedDB (Web) |
| **Cloud Database** | PostgreSQL |
| **Frontend** | React.js |
| **Authentication** | JWT |
| **Sync Strategy** | Custom sync manager with conflict resolution |

## 📂 Project Structure

```
activity-tracker/
├── backend/              # Go REST API
│   ├── cmd/
│   │   └── server/
│   │       └── main.go   # Entry point
│   ├── internal/         # Core logic
│   │   ├── models/       # Data structures
│   │   ├── handlers/     # API endpoints
│   │   ├── services/     # Business logic
│   │   ├── db/          # Database layer
│   │   └── sync/        # Sync manager
│   ├── config/
│   │   └── config.go
│   └── migrations/       # Database schemas
│
├── frontend/             # React web app
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── services/
│   │   ├── db/          # Local IndexedDB
│   │   └── sync/        # Sync logic
│   └── package.json
│
└── docs/                 # Documentation
    └── PHASE1_LEARNING.md # Complete learning guide
```

## 🚀 Quick Start

### Prerequisites
- Go 1.20+
- Node.js 16+
- PostgreSQL 12+

### Backend Setup

```bash
# Navigate to backend
cd backend

# Copy environment template
cp .env.example .env

# Edit .env with your database credentials
nano .env

# Install dependencies
go mod tidy

# Run migrations
psql -U postgres -d activity_tracker_db -f migrations/001_initial_schema.sql

# Start server
go run cmd/server/main.go
```

Server runs on: `http://localhost:8080`

### Frontend Setup

```bash
# Navigate to frontend
cd frontend

# Install dependencies
npm install

# Start development server
npm start
```

App runs on: `http://localhost:3000`

## 📚 Learning Resources

### For Complete Architecture Understanding
- Read: [PHASE1_LEARNING.md](docs/PHASE1_LEARNING.md)
  - Core concepts explained
  - Data models with examples
  - Database design rationale
  - Offline-first strategy

### For Specific Topics
- **Models**: See [models.go](backend/internal/models/models.go)
- **Database Schema**: See [001_initial_schema.sql](backend/migrations/001_initial_schema.sql)
- **Configuration**: See [config.go](backend/config/config.go)

## 🔄 Offline Sync Strategy

### How It Works

1. **Offline Usage**
   - User adds food log → Saved immediately to device storage
   - No internet needed → App works perfectly

2. **Going Online**
   - App detects network connection
   - Starts sync process automatically

3. **Sync Process**
   - **Phase 1 (Push)**: Upload offline changes to cloud
   - **Phase 2 (Pull)**: Download cloud updates
   - **Phase 3 (Merge)**: Combine local + remote changes (Last-Write-Wins)
   - **Phase 4 (Cleanup)**: Clear sync queue, mark as synced

4. **Conflict Resolution**
   - If same record edited locally and on cloud
   - Latest timestamp wins (Last-Write-Wins)
   - User can configure strategy

## 🗄️ Database Models

| Model | Purpose | Storage |
|-------|---------|---------|
| User | Account management | Cloud |
| MorningRoutine | Daily routine tracking | Local + Cloud |
| FoodLog | Food consumption tracking | Local + Cloud |
| ActivityTarget | Daily/weekly goals | Local + Cloud |
| Course | Course enrollment & progress | Local + Cloud |
| JobApplication | Job search tracking | Cloud Only |
| SyncQueue | Pending offline changes | Local |

## 📋 Data Models Overview

### User
```go
type User struct {
    ID        int
    Email     string    // Unique login
    Password  string    // Hashed
    Name      string
    LastSyncAt time.Time
}
```

### FoodLog
```go
type FoodLog struct {
    ID       int
    UserID   int
    Date     time.Time
    Meal     string    // "breakfast", "lunch", etc.
    FoodItem string
    Calories int
    Protein  float64
    Carbs    float64
    Fat      float64
}
```

### And 5 more models...
See [models.go](backend/internal/models/models.go) for complete definitions.

## 🔐 Authentication

- JWT-based authentication
- Tokens generated on login
- Tokens stored locally (web) or securely (mobile)
- Refresh token mechanism for extended sessions

## 🌍 API Endpoints (Planned)

### Authentication
```
POST /api/auth/register
POST /api/auth/login
POST /api/auth/refresh-token
```

### Offline-First Features
```
POST /api/activities/morning-routine
GET  /api/activities/morning-routine

POST /api/food/logs
GET  /api/food/logs

POST /api/targets
GET  /api/targets

POST /api/courses
GET  /api/courses
```

### Sync Endpoints
```
POST /api/sync/push      # Upload offline changes
GET  /api/sync/pull      # Download updates
GET  /api/sync/status    # Last sync time
```

### Job Features (Cloud Only)
```
GET  /api/jobs/search
POST /api/jobs/applications
GET  /api/jobs/applications
```

### Analytics
```
GET /api/analytics/summary
GET /api/analytics/weekly-report
```

## 💾 Environment Variables

Create `.env` file with:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=activity_tracker_db
DB_SSL_MODE=disable

# Server
SERVER_PORT=8080
SERVER_ENV=development
CORS_ORIGIN=http://localhost:3000

# JWT
JWT_SECRET=your_secret_key_here
JWT_EXPIRY=24h

# Features
ENABLE_SYNC=true
ENABLE_JOB_API=false
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestFunctionName ./...
```

## 📱 Future Enhancements

- [ ] Mobile app (React Native)
- [ ] Push notifications
- [ ] Social features (share achievements)
- [ ] AI-powered insights
- [ ] Integration with fitness trackers
- [ ] Real-time collaboration

## 🤝 Contributing

1. Create feature branch: `git checkout -b feature/your-feature`
2. Commit changes: `git commit -am 'Add your feature'`
3. Push to branch: `git push origin feature/your-feature`
4. Submit Pull Request

## 📄 License

MIT License - see LICENSE file for details

## 👨‍💻 Authors

- **Your Name** - Initial setup and architecture

## 📞 Support

For issues, questions, or suggestions:
- Create an issue on GitHub
- Email: your-email@example.com

---

**Status:** Phase 1 Complete ✅
- [x] Architecture designed
- [x] Data models defined
- [x] Database schema created
- [x] Configuration system setup
- [ ] Phase 2: Backend implementation (In Progress)

