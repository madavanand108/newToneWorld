import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';
import './Dashboard.css';

function Dashboard() {
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchDashboard();
  }, []);

  const fetchDashboard = async () => {
    try {
      setLoading(true);
      const response = await API.getDashboard();
      setStats(response.data);
    } catch (error) {
      toast.error('Failed to fetch dashboard data');
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="dashboard">
        <div className="loader text-center">
          <div className="spinner"></div>
          <p>Loading dashboard...</p>
        </div>
      </div>
    );
  }

  const stats_data = stats || {};

  return (
    <div className="dashboard">
      <div className="page-header">
        <h1>Dashboard</h1>
        <p className="text-muted">Welcome back! Here's your activity overview.</p>
      </div>

      {/* Top Stats */}
      <div className="grid grid-4">
        <div className="stat-card">
          <div className="stat-value">{stats_data.today_calories || 0}</div>
          <div className="stat-label">Calories Today</div>
          <div className="stat-subtext">{Math.max(0, (stats_data.calorie_goal || 2500) - (stats_data.today_calories || 0))} remaining</div>
        </div>

        <div className="stat-card">
          <div className="stat-value">{stats_data.water_intake || 0} ml</div>
          <div className="stat-label">Water Intake</div>
          <div className="stat-subtext">Goal: {stats_data.water_goal || 2500} ml</div>
        </div>

        <div className="stat-card">
          <div className="stat-value">{stats_data.sleep_hours || 0} hrs</div>
          <div className="stat-label">Sleep (Last Night)</div>
          <div className="stat-subtext">Quality: Good</div>
        </div>

        <div className="stat-card">
          <div className="stat-value">{stats_data.habit_summary?.filter(h => h.completed).length || 0}/{stats_data.habit_summary?.length || 0}</div>
          <div className="stat-label">Habits Today</div>
          <div className="stat-subtext">Keep up the streaks!</div>
        </div>
      </div>

      {/* Active Targets & Courses */}
      <div className="grid grid-2 mt-3">
        <div className="card">
          <div className="card-header">
            <h3 className="card-title">🎯 Active Targets</h3>
          </div>
          <div className="card-body">
            <div className="targets-list">
              {stats_data.active_targets?.length > 0 ? (
                stats_data.active_targets.map((target) => (
                  <div key={target.id} className="target-item mb-2">
                    <div className="flex justify-between">
                      <span>{target.title}</span>
                      <span>{target.current} / {target.goal} {target.unit}</span>
                    </div>
                    <div className="progress-bar-bg mt-1">
                      <div
                        className="progress-bar-fill"
                        style={{ width: `${Math.min(100, (target.current / target.goal) * 100)}%` }}
                      ></div>
                    </div>
                  </div>
                ))
              ) : (
                <p className="text-muted">No active targets. Start one today!</p>
              )}
            </div>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <h3 className="card-title">📚 Overview</h3>
          </div>
          <div className="card-body">
            <div className="grid grid-2 gap-2">
              <div className="mini-stat">
                <div className="mini-stat-label">Courses</div>
                <div className="mini-stat-value">{stats_data.active_courses || 0}</div>
              </div>
              <div className="mini-stat">
                <div className="mini-stat-label">Job Apps</div>
                <div className="mini-stat-value">{stats_data.jobs_pending || 0}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Habit Streaks */}
      <div className="card mt-3">
        <div className="card-header">
          <h3 className="card-title">🔥 Habit Streaks</h3>
        </div>
        <div className="card-body">
          {stats_data.habit_summary?.length > 0 ? (
            <div className="streaks-list">
              {stats_data.habit_summary.map((habit) => (
                <div key={habit.id} className="streak-item">
                  <div className="streak-name">
                    {habit.completed ? '✅' : '⭕'} {habit.title}
                  </div>
                  <div className="streak-info">
                    <span className="streak-current">{habit.streak} day streak</span>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <p className="text-muted">No habits defined yet.</p>
          )}
        </div>
      </div>

      {/* Quick Actions */}
      <div className="card mt-3">
        <div className="card-header">
          <h3 className="card-title">Quick Actions</h3>
        </div>
        <div className="card-body">
          <div className="grid grid-3">
            <a href="/food-logs" className="action-btn">
              🍽️ <span>Log Food</span>
            </a>
            <a href="/habits" className="action-btn">
              🎯 <span>Log Habits</span>
            </a>
            <a href="/water" className="action-btn">
              💧 <span>Log Water</span>
            </a>
          </div>
          <div className="grid grid-3 mt-2">
            <a href="/sleep" className="action-btn">
              💤 <span>Log Sleep</span>
            </a>
            <a href="/activity-targets" className="action-btn">
              🎯 <span>Targets</span>
            </a>
            <a href="/courses" className="action-btn">
              🎓 <span>Courses</span>
            </a>
          </div>
        </div>
      </div>
    </div>
  );
}

export default Dashboard;
