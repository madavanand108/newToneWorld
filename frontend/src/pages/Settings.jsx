import React, { useState } from 'react';
import { useAppStore, useAuthStore } from '../store/store';
import toast from 'react-hot-toast';

function Settings() {
  const darkMode = useAppStore((state) => state.darkMode);
  const toggleDarkMode = useAppStore((state) => state.toggleDarkMode);
  const user = useAuthStore((state) => state.user);
  const logout = useAuthStore((state) => state.logout);
  const [preferences, setPreferences] = useState({
    daily_calorie_goal: 2000,
    preferred_unit: 'kg',
    notifications_enabled: true,
  });

  const handleSave = () => {
    toast.success('Settings saved successfully!');
  };

  const handleLogout = () => {
    logout();
    window.location.href = '/login';
  };

  return (
    <div className="page">
      <div className="page-header">
        <h1>⚙️ Settings</h1>
        <p>Manage your account and preferences</p>
      </div>

      <div className="grid grid-2">
        {/* Account Settings */}
        <div className="card">
          <div className="card-header">
            <h3>Account</h3>
          </div>
          <div className="card-body">
            <div className="form-group">
              <label>Email</label>
              <input type="email" value={user?.email} disabled />
            </div>
            <div className="form-group">
              <label>Name</label>
              <input type="text" value={user?.name} disabled />
            </div>
            <button className="btn btn-danger" onClick={handleLogout}>
              Logout
            </button>
          </div>
        </div>

        {/* Preferences */}
        <div className="card">
          <div className="card-header">
            <h3>Preferences</h3>
          </div>
          <div className="card-body">
            <div className="form-group">
              <label>Daily Calorie Goal</label>
              <input
                type="number"
                value={preferences.daily_calorie_goal}
                onChange={(e) =>
                  setPreferences({ ...preferences, daily_calorie_goal: parseInt(e.target.value) })
                }
              />
            </div>
            <div className="form-group">
              <label>Preferred Unit</label>
              <select
                value={preferences.preferred_unit}
                onChange={(e) =>
                  setPreferences({ ...preferences, preferred_unit: e.target.value })
                }
              >
                <option value="kg">Kilograms (kg)</option>
                <option value="lbs">Pounds (lbs)</option>
              </select>
            </div>
            <button className="btn btn-primary" onClick={handleSave}>
              Save Preferences
            </button>
          </div>
        </div>

        {/* Display Settings */}
        <div className="card">
          <div className="card-header">
            <h3>Display</h3>
          </div>
          <div className="card-body">
            <div className="form-group">
              <label className="flex-between">
                <span>Dark Mode</span>
                <button className="btn btn-sm" onClick={toggleDarkMode}>
                  {darkMode ? 'ON' : 'OFF'}
                </button>
              </label>
            </div>
          </div>
        </div>

        {/* Notifications */}
        <div className="card">
          <div className="card-header">
            <h3>Notifications</h3>
          </div>
          <div className="card-body">
            <label className="form-group">
              <input
                type="checkbox"
                checked={preferences.notifications_enabled}
                onChange={(e) =>
                  setPreferences({ ...preferences, notifications_enabled: e.target.checked })
                }
              />
              <span>Enable notifications</span>
            </label>
          </div>
        </div>
      </div>
    </div>
  );
}

export default Settings;
