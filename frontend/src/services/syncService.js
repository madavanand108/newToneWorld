import { API } from './api';
import LocalDB from './localDB';
import { useAppStore } from '../store/store';

let syncInProgress = false;

export const syncData = async () => {
  if (syncInProgress) return;

  syncInProgress = true;
  useAppStore.setState({ syncInProgress: true });

  try {
    // Get pending sync items from local DB
    const userId = getCurrentUserId();
    const pendingItems = await LocalDB.getPendingSync(userId);

    if (pendingItems.length === 0) {
      // No pending items, just pull latest data
      await pullLatestData();
    } else {
      // Push pending changes first
      await pushPendingChanges(pendingItems);
      // Then pull latest data
      await pullLatestData();
    }

    useAppStore.setState({ lastSyncTime: new Date() });
  } catch (error) {
    console.error('Sync error:', error);
  } finally {
    syncInProgress = false;
    useAppStore.setState({ syncInProgress: false });
  }
};

const pushPendingChanges = async (items) => {
  try {
    await API.pushSync();

    // Mark items as synced
    for (const item of items) {
      await LocalDB.markSynced(item.id);
    }
  } catch (error) {
    console.error('Push sync error:', error);
  }
};

const pullLatestData = async () => {
  try {
    const userId = getCurrentUserId();

    // Pull from server
    const response = await API.pullSync();

    if (response.data) {
      // Update local DB with latest data
      if (response.data.foodLogs) {
        for (const log of response.data.foodLogs) {
          await LocalDB.addFoodLog(log);
        }
        useAppStore.setState({ foodLogs: response.data.foodLogs });
      }

      if (response.data.morningRoutines) {
        for (const routine of response.data.morningRoutines) {
          await LocalDB.addMorningRoutine(routine);
        }
        useAppStore.setState({ morningRoutines: response.data.morningRoutines });
      }

      if (response.data.activityTargets) {
        for (const target of response.data.activityTargets) {
          await LocalDB.addActivityTarget(target);
        }
        useAppStore.setState({ activityTargets: response.data.activityTargets });
      }

      if (response.data.courses) {
        for (const course of response.data.courses) {
          await LocalDB.addCourse(course);
        }
        useAppStore.setState({ courses: response.data.courses });
      }

      if (response.data.jobApplications) {
        for (const job of response.data.jobApplications) {
          await LocalDB.addJobApplication(job);
        }
        useAppStore.setState({ jobApplications: response.data.jobApplications });
      }
    }
  } catch (error) {
    console.error('Pull sync error:', error);
  }
};

export const addToSyncQueue = async (tableName, action, recordId, data) => {
  if (!getCurrentUserId()) return;

  const userId = getCurrentUserId();
  const syncItem = {
    userId,
    table_name: tableName,
    action,
    record_id: recordId,
    data,
    created_at: new Date(),
    synced_at: null,
  };

  await LocalDB.addToSyncQueue(syncItem);
};

export const getCurrentUserId = () => {
  const token = localStorage.getItem('auth_token');
  if (!token) return null;

  try {
    // Decode JWT (simple implementation)
    const payload = JSON.parse(atob(token.split('.')[1]));
    return payload.user_id;
  } catch (error) {
    return null;
  }
};

export const initSync = () => {
  // Auto-sync every 30 seconds
  setInterval(syncData, 30000);

  // Sync on page visibility change
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) {
      syncData();
    }
  });

  // Sync on online event
  window.addEventListener('online', syncData);

  // Initial sync
  syncData();
};

export const manualSync = () => {
  return syncData();
};

export default {
  syncData,
  addToSyncQueue,
  getCurrentUserId,
  initSync,
  manualSync,
};
