# 📖 Activity Tracker - Complete Setup Guide

**Last Updated:** March 13, 2026  
**Project Status:** ✅ FULLY OPERATIONAL

---

## 🎯 Quick Links

| Item | Link |
|------|------|
| **Frontend** | http://localhost:3000 |
| **Backend API** | http://localhost:8080 |
| **API Docs** | Included in code |
| **Database** | PostgreSQL (localhost:5432) |

---

## 📋 Prerequisites Check

Before you start, make sure you have:

### Software Required
```bash
# Check Node.js (v14+)
node --version
npm --version

# Check Go (v1.16+)
go version

# Check PostgreSQL (v12+)
psql --version
```

**If missing any, install from:**
- Node.js: https://nodejs.org/
- Go: https://golang.org/doc/install
- PostgreSQL: https://www.postgresql.org/download/

---

## 🗄️ Part 1: Database Setup

### Step 1: Create Database

```bash
# Open PostgreSQL
psql -U postgres

# Or if you have a password:
psql -U postgres -W

# In psql terminal, create database:
CREATE DATABASE activity_tracker;
\q
```

### Step 2: Install TimescaleDB Extension

**Windows:**
```bash
# Download from: https://github.com/timescale/timescaledb/releases
# Or use chocolatey:
choco install timescaledb
```

**macOS:**
```bash
brew install timescaledb
```

**Linux (Ubuntu/Debian):**
```bash
sudo apt-get install postgresql-[version]-timescaledb
```

### Step 3: Create Extension & Run Schema

```bash
# Connect to your database
psql -U postgres -d activity_tracker

# Create TimescaleDB extension
CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE;

# Exit psql
\q

# Run the migration file to create all tables
psql -U postgres -d activity_tracker < backend/migrations/001_initial_schema.sql
```

### Step 4: Verify Database Setup

```bash
psql -U postgres -d activity_tracker

# List all tables
\dt

# Exit
\q
```

**You should see these tables:**
- users
- sessions
- food_logs (hypertable)
- morning_routines (hypertable)
- activity_targets
- courses
- job_applications
- notifications
- habit_streaks
- weekly_reports
- analytics_cache

---

## 🔧 Part 2: Backend Setup

### Step 1: Navigate to Backend

```bash
cd activity-tracker/backend
```

### Step 2: Create Environment File

Create a file named `.env` in the `activity-tracker/backend/` directory:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=activity_tracker

# Server Configuration
SERVER_PORT=8080

# JWT Configuration
JWT_SECRET=your_very_secret_key_change_this_in_production
JWT_EXPIRY=3600

# CORS Configuration
CORS_ORIGIN=http://localhost:3000
```

**Important:** Change `JWT_SECRET` to a strong random string!

### Step 3: Download Go Dependencies

```bash
go mod download
go mod tidy
```

### Step 4: Run Backend Server

```bash
go run cmd/server/main.go
```

**Expected Output:**
```
[GIN-debug] Loaded HTML Templates (0 files)
[GIN-debug] GET    /api/health
[GIN-debug] POST   /api/auth/register
[GIN-debug] POST   /api/auth/login
...
[GIN-debug] Server running on :8080
```

✅ **Backend is now running on http://localhost:8080**

---

## 💻 Part 3: Frontend Setup

### Step 1: Navigate to Frontend (New Terminal)

```bash
cd activity-tracker/frontend
```

### Step 2: Create Environment File

Create a file named `.env` in the `activity-tracker/frontend/` directory:

```env
REACT_APP_API_URL=http://localhost:8080/api
REACT_APP_SYNC_INTERVAL=30000
REACT_APP_MAX_LOCAL_CACHE_DAYS=30
```

### Step 3: Install Dependencies

```bash
npm install
```

**This will install:**
- React 18.2
- React Router 6.8
- Zustand (state management)
- Axios (HTTP client)
- Dexie (IndexedDB)
- react-hot-toast (notifications)
- Chart.js (analytics)
- And more...

### Step 4: Start React Development Server

```bash
npm start
```

**Expected Output:**
```
Compiled successfully!

You can now view activity-tracker-frontend in the browser.

  Local:            http://localhost:3000
  On Your Network:  http://192.168.x.x:3000
```

✅ **Frontend is now running on http://localhost:3000**

---

## 🎮 Part 4: First Use

### 1. Open Application

Visit: **http://localhost:3000**

### 2. Create User Account

1. Click "Create Account" on the login page
2. Fill in:
   - **Email:** test@example.com
   - **Password:** Test123!
   - **Name:** Test User
3. Click "Register"
4. You'll be redirected to login

### 3. Login

1. Enter your email: test@example.com
2. Enter your password: Test123!
3. Click "Login"
4. You'll be taken to the Dashboard

### 4. Explore Dashboard

You should see:
- Calorie tracker
- Water intake
- Sleep hours
- Habit completion stats
- Active targets
- Quick action buttons

---

## 🧪 Testing the Application

### Test Each Feature

#### Food Logging
```
Path: /food-logs
1. Click "Add Food Log"
2. Select meal type (breakfast, lunch, etc)
3. Enter food item
4. Enter calories
5. Click "Save"
```

#### Water Tracking
```
Path: /water
1. Click "Log Water"
2. Select amount (or enter custom)
3. Click "Save"
4. See progress toward goal
```

#### Sleep Logging
```
Path: /sleep
1. Click "Log Sleep"
2. Enter sleep time
3. Enter wake time
4. Rate quality (1-5)
5. Click "Save"
```

#### Habits
```
Path: /habits
1. Click "Create Habit"
2. Enter habit name (e.g., "Morning Exercise")
3. Select category
4. Click "Save"
5. Log completion daily
6. Streak will increment
```

#### Analytics
```
Path: /analytics
1. View today's stats
2. Check weekly comparison
3. View monthly trends
4. Export data if needed
```

#### Dark Mode
```
1. Click 🌙 in sidebar
2. UI should switch to dark theme
3. Preference saved after page refresh
```

### Test Offline (Optional)

1. Open DevTools (F12)
2. Go to Network tab
3. Set throttling to "Offline"
4. Try creating an entry
5. Entry saved locally
6. Go back online
7. Entry should sync automatically

---

## 📊 Project Structure

```
activity-tracker/
│
├── backend/                          # Go backend
│   ├── cmd/server/main.go           # Server entry point
│   ├── config/config.go             # Configuration
│   ├── internal/
│   │   ├── db/                      # Database connection
│   │   ├── handlers/                # API endpoints
│   │   ├── models/                  # Data structures
│   │   ├── services/                # Business logic
│   │   └── sync/                    # Sync manager
│   ├── migrations/                  # SQL schemas
│   ├── pkg/                         # Utilities
│   ├── go.mod                       # Go dependencies
│   └── .env                         # Configuration
│
├── frontend/                         # React frontend
│   ├── public/
│   │   └── index.html               # HTML entry point
│   ├── src/
│   │   ├── pages/                   # Page components (11 pages)
│   │   ├── components/              # Shared components
│   │   ├── services/
│   │   │   ├── api.js              # API client
│   │   │   ├── localDB.js          # IndexedDB
│   │   │   └── syncService.js      # Sync logic
│   │   ├── store/
│   │   │   └── store.js            # Zustand state
│   │   ├── App.jsx                 # Router setup
│   │   ├── App.css                 # Global styles
│   │   └── index.jsx               # React entry
│   ├── package.json                # NPM dependencies
│   ├── .env                        # Configuration
│   └── .gitignore                  # Git config
│
├── docs/                            # Documentation
├── migrations/                      # Database migrations
├── SETUP_GUIDE.md                  # This file
├── README.md                        # Project overview
├── PROJECT_COMPLETE.md             # Feature documentation
└── QUICK_START.md                  # Quick reference
```

---

## 🔌 API Endpoints Summary

### Authentication (5 endpoints)
```
POST   /api/auth/register
POST   /api/auth/login
GET    /api/auth/verify
POST   /api/auth/refresh
```

### Activities (40+ endpoints)
```
Food Logs, Water, Sleep, Habits, Routines, Targets, Courses, Jobs
```

### Analytics (11 endpoints)
```
GET    /api/analytics/dashboard
GET    /api/analytics/weekly
GET    /api/analytics/monthly
POST   /api/analytics/report
And more...
```

### Notifications (12 endpoints)
```
GET    /api/notifications
POST   /api/notifications/reminder
And more...
```

---

## ⚙️ Configuration Guide

### Backend Configuration (.env)

| Variable | Purpose | Example |
|----------|---------|---------|
| DB_HOST | Database hostname | localhost |
| DB_PORT | PostgreSQL port | 5432 |
| DB_USER | Database user | postgres |
| DB_PASSWORD | Database password | postgres |
| DB_NAME | Database name | activity_tracker |
| SERVER_PORT | Backend port | 8080 |
| JWT_SECRET | Token encryption key | super-secret-key |
| JWT_EXPIRY | Token expiry (seconds) | 3600 |

### Frontend Configuration (.env)

| Variable | Purpose | Example |
|----------|---------|---------|
| REACT_APP_API_URL | Backend API URL | http://localhost:8080/api |
| REACT_APP_SYNC_INTERVAL | Auto-sync interval (ms) | 30000 |
| REACT_APP_MAX_LOCAL_CACHE_DAYS | Local cache retention | 30 |

---

## 🐛 Common Issues & Solutions

### Issue 1: "Port 3000 already in use"

**Solution:**
```bash
# Kill process on port 3000
# Windows:
netstat -ano | findstr :3000
taskkill /PID <PID> /F

# macOS/Linux:
lsof -i :3000
kill -9 <PID>
```

Then try `npm start` again.

### Issue 2: "Port 8080 already in use"

**Solution:**
```bash
# Kill process on port 8080
# Windows:
netstat -ano | findstr :8080
taskkill /PID <PID> /F

# macOS/Linux:
lsof -i :8080
kill -9 <PID>
```

Then try `go run cmd/server/main.go` again.

### Issue 3: "Cannot connect to database"

**Solution:**
1. Verify PostgreSQL is running:
   ```bash
   # macOS:
   brew services list
   
   # Windows: Check Services.msc
   
   # Linux:
   systemctl status postgresql
   ```

2. Verify credentials in `.env`

3. Test connection:
   ```bash
   psql -U postgres -d activity_tracker
   ```

### Issue 4: "Module not found" errors in frontend

**Solution:**
```bash
cd frontend
npm install
rm -rf node_modules
npm install
npm start
```

### Issue 5: Blank white screen on frontend

**Solution:**
1. Check browser console (F12)
2. Look for red error messages
3. Check that backend is running
4. Clear browser cache and reload
5. Try incognito window

### Issue 6: API calls failing (CORS error)

**Solution:**
1. Verify backend is running on port 8080
2. Check `.env` file has correct API URL
3. Restart both frontend and backend

### Issue 7: "jwt-decode" module not found

**Solution:**
```bash
cd frontend
npm install jwt-decode
npm start
```

---

## 📱 Pages Available

Once logged in, you have access to:

1. **Dashboard** (`/`) - Overview stats
2. **Food Logs** (`/food-logs`) - Meal tracking
3. **Water** (`/water`) - Water intake
4. **Sleep** (`/sleep`) - Sleep logging
5. **Habits** (`/habits`) - Habit tracking
6. **Morning Routines** (`/morning-routines`) - Daily routine
7. **Activity Targets** (`/activity-targets`) - Goals
8. **Courses** (`/courses`) - Learning courses
9. **Job Applications** (`/job-applications`) - Job search
10. **Analytics** (`/analytics`) - Insights
11. **Notifications** (`/notifications`) - Alerts
12. **Settings** (`/settings`) - Preferences

---

## 🔐 Security Notes

1. **Change JWT_SECRET** - Generate a strong random string for production
2. **Use HTTPS** - In production, always use HTTPS
3. **Secure Database** - Don't use default passwords
4. **Environment Variables** - Never commit `.env` files
5. **Password Hashing** - Passwords are hashed with bcrypt
6. **Token Expiry** - Sessions expire after 1 hour by default

---

## 📈 Performance Tips

### Backend
- Indexes are already created on key columns
- TimescaleDB compresses old data automatically
- Connection pooling is enabled by default

### Frontend
- Uses IndexedDB for local caching
- Automatic sync every 30 seconds
- CSS variables for fast theme switching
- Lazy loading of pages

### Database
- Hypertables for time-series data (food_logs, routines)
- Materialized views for analytics
- Compression policies (7-day)

---

## 🚀 Deployment (Production)

### Backend
```bash
# Build
go build -o activity-tracker cmd/server/main.go

# Run
./activity-tracker
```

### Frontend
```bash
# Build
npm run build

# Serve from build/ folder using:
# - Nginx
# - Apache
# - Any static server
```

---

## 📞 Getting Help

### Common Resources

1. **Check GitHub issues** - Common problems and solutions
2. **Review logs** - Backend logs in terminal, frontend in DevTools
3. **Check database** - Verify tables exist: `psql -d activity_tracker`
4. **Read code comments** - Helpful hints in source files

### Debug Mode

View backend logs:
```bash
# Already shown in terminal where server runs
```

View frontend logs:
```bash
# Open DevTools: F12
# Switch to Console tab
# Look for messages
```

---

## ✅ Verification Checklist

Once everything is running:

- [ ] Backend running on http://localhost:8080
- [ ] Frontend running on http://localhost:3000
- [ ] Can see login page
- [ ] Can register new account
- [ ] Can login
- [ ] Can see dashboard
- [ ] Can navigate to all pages
- [ ] Dark mode works
- [ ] Can log activities
- [ ] Sidebar collapse works
- [ ] Responsive on mobile (F12 → toggle device)

---

## 📝 Next Steps

1. Create test account
2. Explore all pages
3. Log some activities
4. Check analytics dashboard
5. Review offline functionality
6. Test dark mode
7. Try creating reports

---

## 💡 Tips & Tricks

### Keyboard Shortcuts
- `F12` - Open DevTools
- `Ctrl+Shift+Delete` - Clear browser cache
- `Ctrl+R` - Hard refresh

### Browser DevTools
- **Console** - See errors and logs
- **Network** - Check API calls
- **Application** - View IndexedDB/localStorage
- **Performance** - Measure speed

### Useful Commands

```bash
# Restart backend
# Just stop (Ctrl+C) and run again:
go run cmd/server/main.go

# Restart frontend
# Just stop (Ctrl+C) and run again:
npm start

# Reset database (careful!)
dropdb activity_tracker
createdb activity_tracker
psql -d activity_tracker < backend/migrations/001_initial_schema.sql
```

---

## 📚 Learn More

- [Go Documentation](https://golang.org/doc/)
- [React Documentation](https://react.dev/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [TimescaleDB Documentation](https://docs.timescale.com/)
- [Zustand Documentation](https://github.com/pmndrs/zustand)

---

## 🎊 You're All Set!

Your Activity Tracker is now ready to use!

**Quick Start Recap:**
1. ✅ Database created and schema loaded
2. ✅ Backend running on :8080
3. ✅ Frontend running on :3000
4. ✅ Create account and login
5. ✅ Start tracking activities!

**Enjoy tracking! 📊**
