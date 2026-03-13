import create from 'zustand';

export const useAuthStore = create((set, get) => ({
  user: null,
  token: localStorage.getItem('auth_token') || null,
  isAuthenticated: !!localStorage.getItem('auth_token'),

  login: (token, user) => {
    localStorage.setItem('auth_token', token);
    set({ token, user, isAuthenticated: true });
  },

  logout: () => {
    localStorage.removeItem('auth_token');
    set({ user: null, token: null, isAuthenticated: false });
  },

  setUser: (user) => set({ user }),
  
  getToken: () => get().token,
}));

export const useAppStore = create((set, get) => ({
  // UI State
  sidebarOpen: true,
  darkMode: localStorage.getItem('darkMode') === 'true',
  currentDate: new Date(),

  // Data State
  foodLogs: [],
  morningRoutines: [],
  activityTargets: [],
  courses: [],
  jobApplications: [],
  notifications: [],
  dashboardStats: null,
  weeklyStats: null,

  // Loading States
  isLoading: false,
  syncInProgress: false,
  lastSyncTime: null,

  // Actions
  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
  toggleDarkMode: () => {
    const newDarkMode = !get().darkMode;
    localStorage.setItem('darkMode', newDarkMode);
    set({ darkMode: newDarkMode });
  },

  setCurrentDate: (date) => set({ currentDate: date }),
  setIsLoading: (loading) => set({ isLoading: loading }),
  setSyncInProgress: (syncing) => set({ syncInProgress: syncing }),
  setLastSyncTime: () => set({ lastSyncTime: new Date() }),

  // Food Logs
  addFoodLog: (log) => set((state) => ({
    foodLogs: [...state.foodLogs, log],
  })),
  updateFoodLog: (id, data) => set((state) => ({
    foodLogs: state.foodLogs.map((log) => (log.id === id ? { ...log, ...data } : log)),
  })),
  deleteFoodLog: (id) => set((state) => ({
    foodLogs: state.foodLogs.filter((log) => log.id !== id),
  })),
  setFoodLogs: (logs) => set({ foodLogs: logs }),

  // Morning Routines
  addMorningRoutine: (routine) => set((state) => ({
    morningRoutines: [...state.morningRoutines, routine],
  })),
  updateMorningRoutine: (id, data) => set((state) => ({
    morningRoutines: state.morningRoutines.map((r) =>
      r.id === id ? { ...r, ...data } : r
    ),
  })),
  deleteMorningRoutine: (id) => set((state) => ({
    morningRoutines: state.morningRoutines.filter((r) => r.id !== id),
  })),
  setMorningRoutines: (routines) => set({ morningRoutines: routines }),

  // Activity Targets
  addActivityTarget: (target) => set((state) => ({
    activityTargets: [...state.activityTargets, target],
  })),
  updateActivityTarget: (id, data) => set((state) => ({
    activityTargets: state.activityTargets.map((t) =>
      t.id === id ? { ...t, ...data } : t
    ),
  })),
  deleteActivityTarget: (id) => set((state) => ({
    activityTargets: state.activityTargets.filter((t) => t.id !== id),
  })),
  setActivityTargets: (targets) => set({ activityTargets: targets }),

  // Courses
  addCourse: (course) => set((state) => ({
    courses: [...state.courses, course],
  })),
  updateCourse: (id, data) => set((state) => ({
    courses: state.courses.map((c) => (c.id === id ? { ...c, ...data } : c)),
  })),
  deleteCourse: (id) => set((state) => ({
    courses: state.courses.filter((c) => c.id !== id),
  })),
  setCourses: (courses) => set({ courses }),

  // Job Applications
  addJobApplication: (job) => set((state) => ({
    jobApplications: [...state.jobApplications, job],
  })),
  updateJobApplication: (id, data) => set((state) => ({
    jobApplications: state.jobApplications.map((j) =>
      j.id === id ? { ...j, ...data } : j
    ),
  })),
  deleteJobApplication: (id) => set((state) => ({
    jobApplications: state.jobApplications.filter((j) => j.id !== id),
  })),
  setJobApplications: (jobs) => set({ jobApplications: jobs }),

  // Notifications
  addNotification: (notification) => set((state) => ({
    notifications: [notification, ...state.notifications],
  })),
  deleteNotification: (id) => set((state) => ({
    notifications: state.notifications.filter((n) => n.id !== id),
  })),
  setNotifications: (notifications) => set({ notifications }),

  // Analytics
  setDashboardStats: (stats) => set({ dashboardStats: stats }),
  setWeeklyStats: (stats) => set({ weeklyStats: stats }),

  // Clear all
  clearAll: () => set({
    foodLogs: [],
    morningRoutines: [],
    activityTargets: [],
    courses: [],
    jobApplications: [],
    notifications: [],
    dashboardStats: null,
    weeklyStats: null,
  }),
}));

export default useAppStore;
