import React, { useEffect } from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { Toaster } from 'react-hot-toast';
import { useAuthStore, useAppStore } from './store/store';
import ProtectedRoute from './components/ProtectedRoute';
import Login from './pages/Login';
import Register from './pages/Register';
import Layout from './components/Layout';
import Dashboard from './pages/Dashboard';
import FoodLogs from './pages/FoodLogs';
import MorningRoutines from './pages/MorningRoutines';
import ActivityTargets from './pages/ActivityTargets';
import Courses from './pages/Courses';
import JobApplications from './pages/JobApplications';
import Analytics from './pages/Analytics';
import Notifications from './pages/Notifications';
import Calendar from './pages/Calendar';
import Reports from './pages/Reports';
import Settings from './pages/Settings';
import Habits from './pages/Habits';
import Water from './pages/Water';
import Sleep from './pages/Sleep';
import { syncData } from './services/syncService';
import useWebSocket from './hooks/useWebSocket';
import './App.css';

function App() {
  const darkMode = useAppStore((state) => state.darkMode);
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated);

  // Initialize Real-time Notifications
  useWebSocket(isAuthenticated);

  useEffect(() => {
    // Set dark mode class
    if (darkMode) {
      document.documentElement.classList.add('dark');
    } else {
      document.documentElement.classList.remove('dark');
    }
  }, [darkMode]);

  useEffect(() => {
    // Auto-sync every 30 seconds when authenticated
    if (isAuthenticated) {
      const syncInterval = setInterval(() => {
        syncData();
      }, 30000);

      return () => clearInterval(syncInterval);
    }
  }, [isAuthenticated]);

  return (
    <BrowserRouter>
      <Toaster position="top-right" />
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />

        <Route
          path="/"
          element={
            <ProtectedRoute>
              <Layout />
            </ProtectedRoute>
          }
        >
          <Route index element={<Dashboard />} />
          <Route path="dashboard" element={<Dashboard />} />
          <Route path="food-logs" element={<FoodLogs />} />
          <Route path="morning-routines" element={<MorningRoutines />} />
          <Route path="activity-targets" element={<ActivityTargets />} />
          <Route path="courses" element={<Courses />} />
          <Route path="job-applications" element={<JobApplications />} />
          <Route path="habits" element={<Habits />} />
          <Route path="water" element={<Water />} />
          <Route path="sleep" element={<Sleep />} />
          <Route path="analytics" element={<Analytics />} />
          <Route path="notifications" element={<Notifications />} />
          <Route path="calendar" element={<Calendar />} />
          <Route path="reports" element={<Reports />} />
          <Route path="settings" element={<Settings />} />
        </Route>

        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;
