## Activity Tracker - Quick Start Guide

### ⚡ 5-Minute Setup

#### Prerequisites
- PostgreSQL running
- Go 1.20+
- Node.js 16+

#### 1. Backend Setup (2 minutes)

```bash
cd backend

# Setup environment
cp .env.example .env

# Install deps and run
go mod tidy
go run cmd/server/main.go
```

✅ Backend ready at: `http://localhost:8080`

#### 2. Frontend Setup (3 minutes)

```bash
cd frontend

# Setup and start
cp .env.example .env
npm install
npm start
```

✅ Frontend ready at: `http://localhost:3000`

---

### 🔑 Quick Reference

#### Register & Login
1. Go to http://localhost:3000
2. Click "Create one" on login page
3. Fill in name, email, password
4. You're logged in!

#### Key API Endpoints

**Food Logging**
```bash
curl -X POST http://localhost:8080/api/food/logs \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "date": "2026-03-13",
    "meal": "lunch",
    "food_item": "Chicken & Rice",
    "calories": 500
  }'
```

**Dashboard Stats**
```bash
curl http://localhost:8080/api/analytics/dashboard \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Notifications**
```bash
curl http://localhost:8080/api/notifications \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

### 📊 Important Features

| Feature | Where | How |
|---------|-------|-----|
| Add Food Log | Food Logs page | Click "Add New Log" |
| View Analytics | Analytics page | See dashboard |
| Manage Goals | Activity Targets | Create new goal |
| Track Streaks | Dashboard | View streak data |
| Get Alerts | Notifications | Check unread |
| Dark Mode | Settings | Toggle theme |
| Export Data | Reports | Download CSV |

---

### 🐛 Troubleshooting

**Backend won't start?**
```bash
# Check PostgreSQL
psql -U postgres -c "SELECT 1"

# Check migrations
psql -U postgres -d activity_tracker_db -c "\dt"
```

**Frontend can't connect?**
```bash
# Test backend
curl http://localhost:8080/ping

# Check .env
cat frontend/.env
```

**Sync not working?**
```javascript
// In browser console
localStorage.getItem('auth_token')
// Should show a token
```

---

### 📁 Key Files

**Backend**
- `backend/cmd/server/main.go` - Entry point
- `backend/internal/handlers/` - All API endpoints
- `backend/internal/services/` - Business logic
- `backend/migrations/` - Database schema

**Frontend**
- `frontend/src/App.jsx` - Main app
- `frontend/src/pages/` - All pages
- `frontend/src/services/api.js` - API client
- `frontend/src/store/store.js` - State management

---

### 🚀 Top Features to Try

1. **Dashboard** - Real-time stats
   - Calories, goals, streaks
   - Macro breakdown

2. **Analytics** - Detailed reports
   - Daily, weekly, monthly
   - Trends and insights

3. **Notifications** - Smart alerts
   - Reminders
   - Achievement notifications

4. **Offline** - Full offline support
   - Works without internet
   - Auto-syncs when online

---

### 📎 Useful Commands

```bash
# Kill ports if stuck
# macOS
lsof -ti:8080 | xargs kill -9  # Backend
lsof -ti:3000 | xargs kill -9  # Frontend

# Windows
netstat -ano | findstr :8080
taskkill /PID <PID> /F

# View logs
tail -f backend/logs.txt
tail -f frontend/npm-debug.log
```

---

### 💡 Pro Tips

1. **Keep DevTools open** - Check network tab for API calls
2. **Check LocalStorage** - See auth token in browser storage
3. **Use Postman** - Test APIs directly
4. **Dark Mode** - Try Settings → Toggle Theme
5. **Offline Mode** - DevTools → Network → Offline

---

### 🎯 Next Goals

- [ ] Add 5 food logs
- [ ] Create 3 goals
- [ ] Check analytics dashboard
- [ ] Enable notifications
- [ ] Try offline mode
- [ ] Export data
- [ ] Invite a friend
- [ ] Complete habit streak

---

### 📚 Documentation

- **Frontend README** - `frontend/README.md`
- **Main README** - `README.md`
- **Implementation Details** - `IMPLEMENTATION_COMPLETE.md`
- **API Docs** - See README.md API section

---

### 🎉 You're Ready!

Your Activity Tracker is now running with:
- ✅ Full offline support
- ✅ Real-time analytics
- ✅ Smart notifications
- ✅ Beautiful UI
- ✅ Fast performance

**Happy tracking! 🎯**

---

**Need help?** Check the docs folder or see README.md for detailed guides.
