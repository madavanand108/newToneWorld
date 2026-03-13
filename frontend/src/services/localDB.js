import Dexie from 'dexie';

export const db = new Dexie('ActivityTrackerDB');

db.version(1).stores({
  foodLogs: '++id, userId, date',
  morningRoutines: '++id, userId, date',
  activityTargets: '++id, userId, status',
  courses: '++id, userId, status',
  jobApplications: '++id, userId, status',
  syncQueue: '++id, userId, syncedAt',
  notifications: '++id, userId, isRead',
  habitStreaks: '++id, userId',
  weeklyReports: '++id, userId, weekStart',
  analyticsCache: '++id, userId',
});

export const LocalDB = {
  // Food Logs
  addFoodLog: (foodLog) => db.foodLogs.add(foodLog),
  getFoodLogs: (userId, date) =>
    db.foodLogs
      .where('userId')
      .equals(userId)
      .and((log) => log.date === date)
      .toArray(),
  getAllFoodLogs: (userId) =>
    db.foodLogs.where('userId').equals(userId).toArray(),
  updateFoodLog: (id, data) => db.foodLogs.update(id, data),
  deleteFoodLog: (id) => db.foodLogs.delete(id),

  // Morning Routines
  addMorningRoutine: (routine) => db.morningRoutines.add(routine),
  getMorningRoutines: (userId, date) =>
    db.morningRoutines
      .where('userId')
      .equals(userId)
      .and((r) => r.date === date)
      .toArray(),
  updateMorningRoutine: (id, data) => db.morningRoutines.update(id, data),
  deleteMorningRoutine: (id) => db.morningRoutines.delete(id),

  // Activity Targets
  addActivityTarget: (target) => db.activityTargets.add(target),
  getActivityTargets: (userId) =>
    db.activityTargets.where('userId').equals(userId).toArray(),
  updateActivityTarget: (id, data) => db.activityTargets.update(id, data),
  deleteActivityTarget: (id) => db.activityTargets.delete(id),

  // Courses
  addCourse: (course) => db.courses.add(course),
  getCourses: (userId) => db.courses.where('userId').equals(userId).toArray(),
  updateCourse: (id, data) => db.courses.update(id, data),
  deleteCourse: (id) => db.courses.delete(id),

  // Job Applications
  addJobApplication: (job) => db.jobApplications.add(job),
  getJobApplications: (userId) =>
    db.jobApplications.where('userId').equals(userId).toArray(),
  updateJobApplication: (id, data) => db.jobApplications.update(id, data),
  deleteJobApplication: (id) => db.jobApplications.delete(id),

  // Sync Queue
  addToSyncQueue: (item) => db.syncQueue.add(item),
  getPendingSync: (userId) =>
    db.syncQueue
      .where('userId')
      .equals(userId)
      .and((item) => item.syncedAt === null)
      .toArray(),
  markSynced: (id) => db.syncQueue.update(id, { syncedAt: new Date() }),
  clearSyncQueue: (userId) =>
    db.syncQueue
      .where('userId')
      .equals(userId)
      .and((item) => item.syncedAt !== null)
      .delete(),

  // Notifications
  addNotification: (notification) => db.notifications.add(notification),
  getNotifications: (userId, limit = 50) =>
    db.notifications
      .where('userId')
      .equals(userId)
      .reverse()
      .limit(limit)
      .toArray(),
  getUnreadNotifications: (userId) =>
    db.notifications
      .where('userId')
      .equals(userId)
      .and((n) => n.isRead === false)
      .toArray(),
  markNotificationRead: (id) => db.notifications.update(id, { isRead: true }),
  deleteNotification: (id) => db.notifications.delete(id),

  // Clear all data
  clearAllData: () => db.delete(),
};

export default LocalDB;
