# 📱 ProgressPulse - Complete Daily Activity Management App

**Status:** ✅ Production Ready  
**Last Updated:** March 14, 2026  
**Version:** 1.0.0

---

## 🎯 Quick Links

### 📚 Documentation
**All documentation is in the [`DOCUMENTATION/`](DOCUMENTATION/) folder**

| Document | Purpose |
|----------|---------|
| [INDEX.md](DOCUMENTATION/INDEX.md) | 📖 Documentation overview & navigation |
| [QUICK_START.md](DOCUMENTATION/QUICK_START.md) | ⚡ 5-minute setup for new users |
| [SETUP_AND_INSTALLATION.md](DOCUMENTATION/SETUP_AND_INSTALLATION.md) | 📥 Complete installation guide |
| [API_REFERENCE.md](DOCUMENTATION/API_REFERENCE.md) | 🔌 API endpoints documentation |
| [ARCHITECTURE.md](DOCUMENTATION/ARCHITECTURE.md) | 🏗️ System architecture & design |
| [DATABASE_SETUP.md](DOCUMENTATION/DATABASE_SETUP.md) | 💾 Database configuration guide |
| [TROUBLESHOOTING.md](DOCUMENTATION/TROUBLESHOOTING.md) | 🐛 Common issues & solutions |
| [FEATURES.md](DOCUMENTATION/FEATURES.md) | ✨ Complete feature list |

---

## 🚀 Getting Started (60 seconds)

### Prerequisites
- Go 1.20+
- Node.js 16+
- PostgreSQL 12+

### Start Here
```bash
# Backend
cd backend
go run cmd/server/main.go

# Frontend (new terminal)
cd frontend
npm install && npm start
```

Then visit: **http://localhost:3000**

**Need help?** → See [QUICK_START.md](DOCUMENTATION/QUICK_START.md)

---

## 🎨 What You Can Track

✅ **Food Logs** - Calories, macros, meals  
✅ **Morning Routines** - Daily checklists  
✅ **Activity Goals** - Track progress  
✅ **Courses** - Learning progress  
✅ **Job Applications** - Interview pipeline  
✅ **Habits** - Streaks & consistency  
✅ **Water & Sleep** - Health metrics  
✅ **Analytics** - Insights & reports  

---

## 🏗️ Technology Stack

| Layer | Technology |
|-------|-----------|
| **Frontend** | React 18 + Zustand |
| **Backend** | Go (Gin framework) |
| **Database** | PostgreSQL + TimescaleDB |
| **Auth** | JWT (JSON Web Tokens) |
| **State** | Zustand (lightweight) |
| **Charts** | Chart.js + React ChartJS2 |

---

## 🌍 Features

### Core Features
- ✅ Multi-category activity tracking
- ✅ Offline-first architecture
- ✅ Real-time sync
- ✅ JWT authentication
- ✅ Responsive design (mobile-friendly)
- ✅ Dark mode support

### Advanced Features  
- ✅ Weekly/monthly analytics
- ✅ Custom goal setting
- ✅ Smart notifications
- ✅ Data export (CSV)
- ✅ Streak tracking
- ✅ Historical trends

---

## 📂 Project Structure

```
activity-tracker/
├── backend/                 # Go API server
│   ├── cmd/server/         # Entrypoint
│   ├── internal/           # Business logic
│   └── migrations/         # Database schemas
├── frontend/               # React web app
│   └── src/               # React components & pages
├── DOCUMENTATION/          # Complete documentation
│   ├── INDEX.md           # Start here for docs
│   ├── QUICK_START.md
│   ├── API_REFERENCE.md
│   └── ... more docs
└── migrations/            # SQL migration files
```

---

## 🚀 Deployment

### Docker Deployment
```bash
docker compose up -d
```

See [DOCUMENTATION/SETUP_AND_INSTALLATION.md](DOCUMENTATION/SETUP_AND_INSTALLATION.md) for detailed setup.

### Production Checklist
- [ ] Update JWT_SECRET in .env
- [ ] Set DB_SSLMODE=require
- [ ] Configure production database
- [ ] Enable HTTPS
- [ ] Set up backups
- [ ] Configure logging
- [ ] Deploy with Docker/Kubernetes

---

## 📊 API Overview

### Base URL
```
http://localhost:8080/api
```

### Authentication
```bash
POST /auth/register    # Create account
POST /auth/login       # Get JWT token
```

### Available Endpoints
- `POST /food/logs` - Create food log
- `GET /food/logs` - List food logs
- `POST /targets` - Create activity goal
- `GET /analytics/dashboard` - Get dashboard stats
- ... and many more

**Full API documentation** → See [DOCUMENTATION/API_REFERENCE.md](DOCUMENTATION/API_REFERENCE.md)

---

## 🐛 Troubleshooting

### Common Issues

**❌ "Cannot connect to database"**
- Make sure PostgreSQL is running
- Check credentials in `.env`
- See [DOCUMENTATION/TROUBLESHOOTING.md](DOCUMENTATION/TROUBLESHOOTING.md)

**❌ "Cannot reach backend"**
- Backend should run on port 8080
- Check CORS_ORIGIN in .env
- See [DOCUMENTATION/TROUBLESHOOTING.md](DOCUMENTATION/TROUBLESHOOTING.md)

**❌ Other issues?**
- Check [DOCUMENTATION/TROUBLESHOOTING.md](DOCUMENTATION/TROUBLESHOOTING.md)
- Review [DOCUMENTATION/DATABASE_SETUP.md](DOCUMENTATION/DATABASE_SETUP.md)

---

## 🔐 Security

- ✅ Password hashing (bcrypt)
- ✅ JWT authentication
- ✅ CORS protection
- ✅ SQL injection prevention (ORM)
- ✅ HTTPS ready
- ✅ Environment variable management

---

## 📈 Performance

- ✅ Optimized database queries
- ✅ Strategic indexing
- ✅ Lazy loading on frontend
- ✅ Gzip compression
- ✅ Caching strategies
- ✅ Horizontal scaling ready

---

## 📝 Environment Setup

Create `.env` files in `backend/` and `frontend/`:

**backend/.env**
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=activity_tracker_db
SERVER_PORT=8080
CORS_ORIGIN=http://localhost:3000
JWT_SECRET=your-secret-key-change-this
```

**frontend/.env**
```
REACT_APP_API_URL=http://localhost:8080/api
```

---

## 📚 Documentation

### For Users
- [QUICK_START.md](DOCUMENTATION/QUICK_START.md) - Get running in 5 minutes
- [FEATURES.md](DOCUMENTATION/FEATURES.md) - See all capabilities

### For Developers
- [SETUP_AND_INSTALLATION.md](DOCUMENTATION/SETUP_AND_INSTALLATION.md) - Complete setup
- [ARCHITECTURE.md](DOCUMENTATION/ARCHITECTURE.md) - System design
- [API_REFERENCE.md](DOCUMENTATION/API_REFERENCE.md) - API endpoints
- [DATABASE_SETUP.md](DOCUMENTATION/DATABASE_SETUP.md) - Database guide

### Troubleshooting
- [TROUBLESHOOTING.md](DOCUMENTATION/TROUBLESHOOTING.md) - Common issues & fixes

---

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

---

## 📄 License

This project is open source. See LICENSE file for details.

---

## 📞 Support

- 📖 Read the [documentation](DOCUMENTATION/)
- 🐛 Check [TROUBLESHOOTING.md](DOCUMENTATION/TROUBLESHOOTING.md)
- 💬 Review [API_REFERENCE.md](DOCUMENTATION/API_REFERENCE.md)

---

## 🎉 Ready to Start?

### New User?
→ Start with [DOCUMENTATION/QUICK_START.md](DOCUMENTATION/QUICK_START.md)

### Developer?
→ Start with [DOCUMENTATION/SETUP_AND_INSTALLATION.md](DOCUMENTATION/SETUP_AND_INSTALLATION.md)

### Need Technical Details?
→ Read [DOCUMENTATION/ARCHITECTURE.md](DOCUMENTATION/ARCHITECTURE.md)

---

**Made with ❤️ - Activity Tracker v1.0.0**


```
GET /api/analytics/dashboard              # Today's stats
GET /api/analytics/dashboard/:date        # Specific date
GET /api/analytics/weekly                 # Weekly report
GET /api/analytics/monthly                # Monthly report
GET /api/analytics/streaks                # Habit streaks
GET /api/analytics/calories-trend         # Calorie trends
GET /api/analytics/macros                 # Macro breakdown
GET /api/analytics/goals-progress         # Goal progress
POST /api/analytics/report                # Generate report
GET /api/analytics/export                 # Export data
GET /api/analytics/overview               # Full overview
```

### Notifications (NEW!)

```
GET    /api/notifications                 # All notifications
GET    /api/notifications/unread          # Unread only
PUT    /api/notifications/:id/read        # Mark as read
PUT    /api/notifications/read-all        # Mark all as read
DELETE /api/notifications/:id             # Delete
POST   /api/notifications/reminder        # Send reminder
POST   /api/notifications/alert           # Send alert
POST   /api/notifications/schedule-daily  # Schedule daily
GET    /api/notifications/stats           # Stats
POST   /api/notifications/check-missing   # Check missing logs
GET    /api/notifications/preferences     # Get preferences
PUT    /api/notifications/preferences     # Update preferences
```

## 🔑 Key Features

### 1. **TimescaleDB Integration**
- Optimized for time-series data (food logs, routines)
- Automatic data compression
- Hypertables for better performance
- Continuous aggregates for fast queries

### 2. **Analytics Dashboard**
- Daily calorie tracking
- Macro breakdown (protein, carbs, fat)
- Goal progress monitoring
- Habit streak tracking
- Weekly/monthly reports
- Trend analysis

### 3. **Notifications System**
- Smart reminders for meals
- Goal completion alerts
- Achievement notifications
- Morning routine reminders
- Customizable preferences
- In-app and email notifications (email TBD)

### 4. **Offline-First Sync**
- Local IndexedDB for web, SQLite for mobile
- Automatic sync every 30 seconds (configurable)
- Conflict resolution
- Pending change tracking
- Bandwidth optimization

### 5. **Habit Streaks**
- Track consecutive completion days
- Personal best tracking
- Streak notifications
- Streak recovery mode

## 🎨 Frontend Features

### Dashboard
- Today's stats at a glance
- Calorie progress
- Goal tracking
- Streak display
- Quick action buttons

### Pages
- 🍽️ Food Logs - Track meals and nutrition
- 🌅 Morning Routines - Daily checklist
- 🎯 Activity Targets - Goal management
- 📚 Courses - Learning progress
- 💼 Job Search - Application tracking
- 📈 Analytics - Detailed reports
- 🔔 Notifications - Alert management
- 📅 Calendar - Activity calendar view
- 📋 Reports - Export and analysis
- ⚙️ Settings - Preferences and profile

### Dark Mode
- Toggle in Settings
- Persistent preference
- Beautiful dark theme

### Responsive Design
- Mobile-friendly layout
- Tablet optimized
- Desktop experience
- Collapsible sidebar

## 🔐 Security Features

- **JWT Authentication** - Secure token-based auth
- **Password Hashing** - bcrypt for password security
- **HTTPS Ready** - Configure for production
- **CORS Protection** - Configured for frontend URL
- **Protected Routes** - Authentication required
- **Token Expiration** - Automatic logout

## 📈 Database Schema

### New Tables (With TimescaleDB)

1. **notifications** - User notifications and alerts
2. **habit_streaks** - Streak tracking for habits
3. **weekly_reports** - Pre-calculated summaries
4. **analytics_cache** - Cached metrics for performance

### Existing Tables (Converted to Hypertables)

1. **food_logs** - Time-series data optimized
2. **morning_routines** - Compressed for old data

## 🔄 Sync Strategy

1. **On Change** - Item added to sync queue locally
2. **Every 30s** - Sync service checks for pending items
3. **On Online** - Sync resumes after network returns
4. **Conflict Resolution** - Last-write-wins strategy
5. **Data Cleanup** - Old synced items cleaned up

## 💾 Local Storage Structure

```javascript
// IndexedDB Database
ActivityTrackerDB {
  foodLogs: {},
  morningRoutines: {},
  activityTargets: {},
  courses: {},
  jobApplications: {},
  notifications: {},
  habitStreaks: {},
  weeklyReports: {},
  analyticsCache: {},
  syncQueue: {}
}
```

## 📱 Mobile Support

While this is a web app, it works great on mobile:

1. **Responsive Design** - Optimized for all screen sizes
2. **Touch Optimized** - Large buttons and touch targets
3. **PWA Ready** - Can be offline with cache strategy
4. **Home Screen** - Add to home screen capability
5. **Native Feel**- Smooth animations and transitions

## 🚀 Deployment

### Backend (Docker Example)

```dockerfile
FROM golang:1.20
WORKDIR /app
COPY . .
RUN go build -o app cmd/server/main.go
EXPOSE 8080
CMD ["./app"]
```

### Frontend (Vercel/Netlify Example)

```bash
npm run build
# Deploy the 'build' folder
```

## 📚 Learning Resources

See `/docs` folder for:
- PHASE1_LEARNING.md - Complete architecture guide
- PHASE1_QUICK_REFERENCE.md - Quick API reference
- PHASE1_DEEP_DIVE_COMPLETE.md - Detailed explanations

## 🛠️ Future Enhancements

- [ ] Mobile app (React Native)
- [ ] Social features (friend challenges)
- [ ] AI recommendations
- [ ] Voice logging
- [ ] Integration with fitness trackers
- [ ] Export to PDF/Excel
- [ ] Batch operations
- [ ] Advanced filtering
- [ ] Multi-language support
- [ ] Data backup/restore

## 🐛 Troubleshooting

### Backend won't start
```bash
# Check PostgreSQL is running
psql -U postgres -c "SELECT version();"

# Check migrations ran
psql -U postgres -d activity_tracker_db -c "\dt"
```

### Frontend can't connect to backend
```bash
# Test backend connectivity
curl http://localhost:8080/api/auth/login

# Check .env file
cat frontend/.env | grep REACT_APP_API_URL
```

### Sync not working
```javascript
// Check in browser console
localStorage.getItem('auth_token')
// Should contain a valid JWT
```

## 📄 License

MIT License - See LICENSE file

## 👨‍💻 Author

Activity Tracker Development

## 🤝 Contributing

Contributions welcome! Please follow the existing code style and create PRs for major changes.

## 📞 Support

For issues and questions, check:
1. Docs folder for detailed guides
2. GitHub issues
3. Backend logs: `tail -f backend/logs.txt`
4. Browser console for frontend errors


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

