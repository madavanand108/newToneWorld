import React from 'react';
import { Outlet, Link, useLocation } from 'react-router-dom';
import { useAuthStore, useAppStore } from '../store/store';
import './Layout.css';

function Layout() {
  const user = useAuthStore((state) => state.user);
  const logout = useAuthStore((state) => state.logout);
  const sidebarOpen = useAppStore((state) => state.sidebarOpen);
  const toggleSidebar = useAppStore((state) => state.toggleSidebar);
  const darkMode = useAppStore((state) => state.darkMode);
  const toggleDarkMode = useAppStore((state) => state.toggleDarkMode);
  const location = useLocation();

  const menuItems = [
    { path: '/dashboard', label: 'Dashboard', icon: '📊' },
    { path: '/food-logs', label: 'Food Logs', icon: '🍽️' },
    { path: '/habits', label: 'Habits', icon: '🎯' },
    { path: '/water', label: 'Water', icon: '💧' },
    { path: '/sleep', label: 'Sleep', icon: '💤' },
    { path: '/morning-routines', label: 'Morning Routines', icon: '🌅' },
    { path: '/activity-targets', label: 'Goals', icon: '🎯' },
    { path: '/courses', label: 'Courses', icon: '📚' },
    { path: '/job-applications', label: 'Job Search', icon: '💼' },
    { path: '/analytics', label: 'Analytics', icon: '📈' },
    { path: '/calendar', label: 'Calendar', icon: '📅' },
    { path: '/reports', label: 'Reports', icon: '📋' },
    { path: '/notifications', label: 'Notifications', icon: '🔔' },
    { path: '/settings', label: 'Settings', icon: '⚙️' },
  ];

  return (
    <div className="layout">
      {/* Sidebar */}
      <aside className={`sidebar ${sidebarOpen ? 'open' : 'closed'}`}>
        <div className="sidebar-header">
          <h1>Activity Tracker</h1>
          <button className="sidebar-toggle" onClick={toggleSidebar}>
            {sidebarOpen ? '←' : '→'}
          </button>
        </div>

        <nav className="sidebar-nav">
          {menuItems.map((item) => (
            <Link
              key={item.path}
              to={item.path}
              className={`nav-item ${location.pathname === item.path ? 'active' : ''}`}
              title={item.label}
            >
              <span className="nav-icon">{item.icon}</span>
              {sidebarOpen && <span className="nav-label">{item.label}</span>}
            </Link>
          ))}
        </nav>

        <div className="sidebar-footer">
          <button onClick={toggleDarkMode} className="theme-toggle" title="Toggle dark mode">
            {darkMode ? '☀️' : '🌙'}
          </button>
          <div className="user-menu">
            {sidebarOpen && <span className="user-name">{user?.email}</span>}
            <button
              onClick={() => {
                logout();
                window.location.href = '/login';
              }}
              className="btn-logout"
              title="Logout"
            >
              🚪
            </button>
          </div>
        </div>
      </aside>

      {/* Main Content */}
      <main className="main-content">
        <header className="top-bar">
          <button className="menu-toggle" onClick={toggleSidebar}>
            ☰
          </button>
          <div className="top-bar-right">
            <span className="sync-status">
              {/* Sync indicator - update based on syncInProgress */}
              ✓ Synced
            </span>
          </div>
        </header>

        <div className="content-wrapper">
          <Outlet />
        </div>
      </main>
    </div>
  );
}

export default Layout;
