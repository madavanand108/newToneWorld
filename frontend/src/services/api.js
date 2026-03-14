import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

const client = axios.create({
  baseURL: API_BASE_URL,
});

// Add auth token to requests
client.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('auth_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// Handle token expiration
client.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('auth_token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export const API = {
  // Auth
  register: (email, password, name) =>
    client.post('/auth/register', { email, password, name }),
  login: (email, password) =>
    client.post('/auth/login', { email, password }),

  // Food Logs
  createFoodLog: (data) => client.post('/food/logs', data),
  getFoodLogs: (date) => client.get('/food/logs', { params: { date } }),
  updateFoodLog: (id, data) => client.put(`/food/logs/${id}`, data),
  deleteFoodLog: (id) => client.delete(`/food/logs/${id}`),

  // Morning Routines
  createMorningRoutine: (data) => client.post('/morning-routines', data),
  getMorningRoutines: (date) => client.get('/morning-routines', { params: { date } }),
  updateMorningRoutine: (id, data) => client.put(`/morning-routines/${id}`, data),
  deleteMorningRoutine: (id) => client.delete(`/morning-routines/${id}`),

  // Activity Targets
  createActivityTarget: (data) => client.post('/targets', data),
  getActivityTargets: () => client.get('/targets'),
  updateActivityTarget: (id, data) => client.put(`/targets/${id}`, data),
  updateActivityProgress: (id, data) => client.patch(`/targets/${id}/progress`, data),
  deleteActivityTarget: (id) => client.delete(`/targets/${id}`),

  // Courses
  createCourse: (data) => client.post('/courses', data),
  getCourses: () => client.get('/courses'),
  updateCourse: (id, data) => client.put(`/courses/${id}`, data),
  updateCourseProgress: (id, data) => client.patch(`/courses/${id}/progress`, data),
  deleteCourse: (id) => client.delete(`/courses/${id}`),

  // Job Applications
  createJobApplication: (data) => client.post('/jobs', data),
  getJobApplications: () => client.get('/jobs'),
  updateJobApplication: (id, data) => client.put(`/jobs/${id}`, data),
  deleteJobApplication: (id) => client.delete(`/jobs/${id}`),

  // Dashboard
  getDashboard: () => client.get('/dashboard/summary'),

  // Habits
  createHabit: (data) => client.post('/habits', data),
  getHabits: () => client.get('/habits'),
  updateHabit: (id, data) => client.put(`/habits/${id}`, data),
  deleteHabit: (id) => client.delete(`/habits/${id}`),
  logHabit: (id, data) => client.post(`/habits/${id}/log`, data),
  getHabitStreak: (id) => client.get(`/habits/${id}/streak`),

  // Water
  logWater: (data) => client.post('/water/log', data),
  getWaterLogs: (date) => client.get('/water/logs', { params: { date } }),
  updateWaterGoal: (data) => client.put('/water/goal', data),
  getWaterGoal: () => client.get('/water/goal'),

  // Sleep
  logSleep: (data) => client.post('/sleep/log', data),
  getSleepLogs: () => client.get('/sleep/logs'),

  // Analytics
  getDashboardOld: () => client.get('/analytics/dashboard'),
  getDashboardByDate: (date) => client.get(`/analytics/dashboard/${date}`),
  getWeeklyAnalytics: (weekStart) => client.get('/analytics/weekly', { params: { week_start: weekStart } }),
  getMonthlyAnalytics: (year, month) => client.get('/analytics/monthly', { params: { year, month } }),
  getStreaks: () => client.get('/analytics/streaks'),
  getCaloriesTrend: (days) => client.get('/analytics/calories-trend', { params: { days } }),
  getMacroBreakdown: (startDate, endDate) => client.get('/analytics/macros', { params: { start_date: startDate, end_date: endDate } }),
  getGoalsProgress: () => client.get('/analytics/goals-progress'),
  generateReport: (type) => client.post('/analytics/report', {}, { params: { type } }),
  exportAnalytics: (format, period) => client.get('/analytics/export', { params: { format, period } }),
  getAnalyticsOverview: () => client.get('/analytics/overview'),
  downloadPDFReport: () => client.get('/analytics/report/pdf', { responseType: 'blob' }),

  // Notifications
  getNotifications: (limit = 20, offset = 0) => client.get('/notifications', { params: { limit, offset } }),
  getUnreadNotifications: () => client.get('/notifications/unread'),
  markAsRead: (id) => client.put(`/notifications/${id}/read`),
  markAllAsRead: () => client.put('/notifications/read-all'),
  deleteNotification: (id) => client.delete(`/notifications/${id}`),
  sendReminder: (data) => client.post('/notifications/reminder', data),
  sendAlert: (data) => client.post('/notifications/alert', data),
  scheduleDailyReminders: () => client.post('/notifications/schedule-daily'),
  getNotificationStats: () => client.get('/notifications/stats'),
  checkMissingLogs: () => client.post('/notifications/check-missing'),
  getNotificationPreferences: () => client.get('/notifications/preferences'),
  updateNotificationPreferences: (data) => client.put('/notifications/preferences', data),

  // Sync
  pushSync: () => client.post('/sync/push'),
  pullSync: () => client.get('/sync/pull'),
  mergeSync: (data) => client.post('/sync/merge', data),
  syncStatus: () => client.get('/sync/status'),
  fullSync: () => client.post('/sync/full'),
};

export default client;
