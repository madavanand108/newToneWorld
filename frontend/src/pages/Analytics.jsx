import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function Analytics() {
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchAnalytics();
  }, []);

  const fetchAnalytics = async () => {
    try {
      setLoading(true);
      const response = await API.getAnalyticsOverview();
      setStats(response.data);
    } catch (error) {
      toast.error('Failed to fetch analytics');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="page">
      <div className="page-header">
        <h1>📈 Analytics</h1>
        <p>View your activity analytics and insights</p>
      </div>

      {loading ? (
        <div className="loader text-center">
          <div className="spinner"></div>
          <p>Loading analytics...</p>
        </div>
      ) : (
        <>
          <div className="grid grid-3">
            <div className="card">
              <div className="card-header">
                <h3>Today</h3>
              </div>
              <div className="card-body">
                {stats?.today ? (
                  <>
                    <p><strong>Calories:</strong> {stats.today.total_calories}</p>
                    <p><strong>Goals:</strong> {stats.today.active_goals} active</p>
                  </>
                ) : (
                  <p>No data</p>
                )}
              </div>
            </div>

            <div className="card">
              <div className="card-header">
                <h3>This Week</h3>
              </div>
              <div className="card-body">
                {stats?.this_week ? (
                  <>
                    <p><strong>Calories:</strong> {stats.this_week.total_calories}</p>
                    <p><strong>Avg/Day:</strong> {stats.this_week.avg_calories_per_day?.toFixed(0)}</p>
                  </>
                ) : (
                  <p>No data</p>
                )}
              </div>
            </div>

            <div className="card">
              <div className="card-header">
                <h3>Last Updated</h3>
              </div>
              <div className="card-body">
                <p>{stats?.last_updated ? new Date(stats.last_updated).toLocaleString() : 'Never'}</p>
              </div>
            </div>
          </div>
        </>
      )}
    </div>
  );
}

export default Analytics;
