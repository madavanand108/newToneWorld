# Activity Tracker - Frontend

A modern, offline-first React application for tracking daily activities, food intake, learning progress, and more.

## Features

### Core Features
- ✅ **User Authentication** - Secure login and registration with JWT
- ✅ **Dashboard** - Real-time overview of daily stats and progress
- ✅ **Food Logging** - Track meals with nutritional information
- ✅ **Morning Routines** - Daily checklist tracker
- ✅ **Activity Targets** - Set and monitor goals
- ✅ **Course Tracking** - Monitor learning progress
- ✅ **Job Applications** - Track job search activities
- ✅ **Analytics** - View detailed analytics and trends
- ✅ **Notifications** - Receive alerts and reminders
- ✅ **Offline Support** - Full functionality when offline

### Technology Stack

| Technology | Purpose |
|-----------|---------|
| **React 18** | UI Framework |
| **React Router** | Client-side routing |
| **Zustand** | State management |
| **Axios** | HTTP client |
| **Dexie** | Local database (IndexedDB) |
| **Chart.js** | Data visualization |
| **date-fns** | Date utilities |
| **react-hot-toast** | Notifications |

## Installation

### Prerequisites
- Node.js 16+ 
- npm or yarn
- Running Activity Tracker backend (http://localhost:8080)

### Setup

1. **Navigate to frontend directory**
```bash
cd frontend
```

2. **Install dependencies**
```bash
npm install
```

3. **Create environment file**
```bash
cp .env.example .env
```

4. **Edit .env with your settings**
```
REACT_APP_API_URL=http://localhost:8080/api
REACT_APP_SYNC_INTERVAL=30000
REACT_APP_MAX_LOCAL_CACHE_DAYS=30
```

5. **Start development server**
```bash
npm start
```

The app will open at `http://localhost:3000`

## Project Structure

```
frontend/
├── public/
│   └── index.html
├── src/
│   ├── components/
│   │   ├── Layout.jsx
│   │   ├── ProtectedRoute.jsx
│   │   └── *.css
│   ├── pages/
│   │   ├── Login.jsx
│   │   ├── Register.jsx
│   │   ├── Dashboard.jsx
│   │   ├── FoodLogs.jsx
│   │   ├── MorningRoutines.jsx
│   │   ├── ActivityTargets.jsx
│   │   ├── Courses.jsx
│   │   ├── JobApplications.jsx
│   │   ├── Analytics.jsx
│   │   ├── Notifications.jsx
│   │   ├── Calendar.jsx
│   │   ├── Reports.jsx
│   │   └── Settings.jsx
│   ├── services/
│   │   ├── api.js          # API client
│   │   ├── localDB.js      # Dexie database
│   │   └── syncService.js  # Offline sync logic
│   ├── store/
│   │   └── store.js        # Zustand store
│   ├── App.jsx
│   ├── App.css
│   ├── index.jsx
│   └── index.css
├── package.json
└── .env.example
```

## Key Features Explained

### Offline-First Architecture

The app works completely offline and syncs when online:

```
User Action → Local DB (Instant) → Sync Queue → Server
```

### Local Storage

All data is stored locally using Dexie (IndexedDB):
- Food logs
- Morning routines
- Activity targets
- Courses
- Job applications
- Notifications

### Automatic Sync

Data syncs automatically every 30 seconds when online via the sync service:
- Push pending changes to server
- Pull latest data from server
- Handle merge conflicts

### State Management

Zustand provides simple, reactive state management:
- Authentication state
- UI state (sidebar, dark mode)
- Data state (food logs, courses, etc.)
- Loading & sync states

## API Integration

### Authentication

```javascript
// Login
const response = await API.login(email, password);
const { token, user } = response.data;

// Register
const response = await API.register(email, password, name);
```

### Food Logs

```javascript
// Create
await API.createFoodLog({
  date: new Date(),
  meal: 'lunch',
  food_item: 'Chicken & Rice',
  calories: 500,
  protein: 40,
  carbs: 60,
  fat: 10
});

// Get
const logs = await API.getFoodLogs(date);
```

### Analytics

```javascript
// Dashboard
const stats = await API.getDashboard();

// Weekly
const weeklyStats = await API.getWeeklyAnalytics(weekStart);

// Monthly
const monthlyStats = await API.getMonthlyAnalytics(year, month);
```

### Notifications

```javascript
// Send reminder
await API.sendReminder(title, message, scheduledTime);

// Get unread
const unread = await API.getUnreadNotifications();

// Mark as read
await API.markAsRead(notificationId);
```

## Development

### Running Tests

```bash
npm test
```

### Building for Production

```bash
npm run build
```

This creates an optimized production build in the `build` folder.

### Available Scripts

- `npm start` - Start development server
- `npm run build` - Create production build
- `npm test` - Run tests
- `npm run eject` - Eject from Create React App (not recommended)

## Customization

### Changing Colors

Edit CSS variables in `App.css`:

```css
:root {
  --primary: #3b82f6;
  --secondary: #8b5cf6;
  --success: #10b981;
  --danger: #ef4444;
}
```

### Dark Mode

The app supports dark mode. Toggle in Settings or use:

```javascript
useAppStore((state) => state.toggleDarkMode());
```

### Adding New Pages

1. Create page component in `src/pages/`
2. Add route in `App.jsx`
3. Add menu item in `Layout.jsx`

Example:

```jsx
// src/pages/CustomPage.jsx
function CustomPage() {
  return (
    <div className="page">
      <div className="page-header">
        <h1>Custom Page</h1>
      </div>
    </div>
  );
}

export default CustomPage;
```

## Troubleshooting

### API Connection Issues

Check that backend is running:
```bash
curl http://localhost:8080/api/auth/login
```

If connection fails, update `.env`:
```
REACT_APP_API_URL=http://your-backend-url/api
```

### Offline Mode Not Working

Check browser localStorage and IndexedDB:

```javascript
// In browser console
// Check localStorage
console.log(localStorage.getItem('auth_token'));

// Open DevTools → Application → IndexedDB → ActivityTrackerDB
```

### Build Issues

Clear dependencies and reinstall:

```bash
rm -rf node_modules package-lock.json
npm install
```

## Performance Tips

1. **Lazy Loading**
   - Routes are lazy-loaded automatically by React Router

2. **Code Splitting**
   - Build process automatically splits code

3. **Data Caching**
   - API responses cached locally via IndexedDB

4. **Efficient Sync**
   - Only syncs pending changes
   - Auto-cleans old data

## Security

- JWT tokens stored in localStorage
- HTTPS recommended for production
- API requests include auth headers automatically
- CORS handled by backend

## Browser Support

- Chrome 90+
- Firefox 88+
- Safari 14+
- Edge 90+

## License

MIT License - See LICENSE file for details

## Support

For issues and questions, visit the project repository.
