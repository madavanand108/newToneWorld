import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  ArcElement,
  Title,
  Tooltip,
  Legend,
} from 'chart.js';
import { Line, Pie } from 'react-chartjs-2';

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  ArcElement,
  Title,
  Tooltip,
  Legend
);

function Analytics() {
  const [overview, setOverview] = useState(null);
  const [trends, setTrends] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchData();
  }, []);

  const fetchData = async () => {
    try {
      setLoading(true);
      const [overviewRes, trendsRes] = await Promise.all([
        API.getAnalyticsOverview(),
        API.getCaloriesTrend(7)
      ]);
      setOverview(overviewRes.data);
      setTrends(trendsRes.data.trends || []);
    } catch (error) {
      toast.error('Failed to fetch analytics data');
    } finally {
      setLoading(false);
    }
  };

  const handlePDFDownload = async () => {
    try {
      toast.loading('Generating PDF...', { id: 'pdf-gen' });
      const response = await API.downloadPDFReport();
      
      const url = window.URL.createObjectURL(new Blob([response.data]));
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', `Vitality_Pulse_Report_${new Date().toISOString().split('T')[0]}.pdf`);
      document.body.appendChild(link);
      link.click();
      link.remove();
      toast.success('PDF downloaded successfully', { id: 'pdf-gen' });
    } catch (error) {
      toast.error('Failed to generate PDF', { id: 'pdf-gen' });
    }
  };

  if (loading) return (
    <div className="loader">
      <div className="spinner"></div>
      <p className="mt-2">Loading analytics...</p>
    </div>
  );

  const lineData = {
    labels: trends.map(t => new Date(t.date).toLocaleDateString()),
    datasets: [
      {
        label: 'Calories',
        data: trends.map(t => t.calories),
        borderColor: '#3b82f6',
        backgroundColor: 'rgba(59, 130, 246, 0.5)',
        tension: 0.3,
        fill: true,
      },
    ],
  };

  const pieData = {
    labels: ['Protein', 'Carbs', 'Fat'],
    datasets: [
      {
        data: [
          overview?.today?.macro_breakdown?.protein || 0,
          overview?.today?.macro_breakdown?.carbs || 0,
          overview?.today?.macro_breakdown?.fat || 0,
        ],
        backgroundColor: ['#ef4444', '#f59e0b', '#10b981'],
        borderWidth: 0,
      },
    ],
  };

  return (
    <div className="page anim-fade-in">
      <div className="page-header flex-between">
        <div>
            <h1>📈 Analytics</h1>
            <p className="text-muted">Monitor your progress and health trends</p>
        </div>
        <button className="btn btn-primary btn-sm flex items-center gap-2" onClick={handlePDFDownload}>
            <span>📥</span> Download PDF Report
        </button>
      </div>

      <div className="grid grid-3 mb-3">
        <div className="stat-card">
          <div className="stat-value">{overview?.today?.total_calories || 0}</div>
          <div className="stat-label">Today's Calories</div>
        </div>
        <div className="stat-card" style={{ background: 'linear-gradient(135deg, #10b981, #3b82f6)' }}>
          <div className="stat-value">{overview?.today?.active_goals || 0}</div>
          <div className="stat-label">Active Goals</div>
        </div>
        <div className="stat-card" style={{ background: 'linear-gradient(135deg, #8b5cf6, #ec4899)' }}>
          <div className="stat-value">{overview?.this_week?.food_logs_count || 0}</div>
          <div className="stat-label">Logs This Week</div>
        </div>
      </div>

      <div className="grid grid-2">
        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Calorie Trend (Last 7 Days)</h3>
          </div>
          <div className="card-body">
            {trends.length > 0 ? (
              <div style={{ height: '300px' }}>
                <Line 
                    data={lineData} 
                    options={{ 
                        responsive: true, 
                        maintainAspectRatio: false,
                        plugins: {
                            legend: { display: false }
                        },
                        scales: {
                            y: { beginAtZero: true }
                        }
                    }} 
                />
              </div>
            ) : (
              <div className="text-center p-5 text-muted">No trend data available yet.</div>
            )}
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Today's Macros</h3>
          </div>
          <div className="card-body" style={{ height: '300px', display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
            {overview?.today?.total_calories > 0 ? (
              <>
                <div style={{ height: '220px', width: '100%' }}>
                  <Pie 
                    data={pieData} 
                    options={{ 
                        responsive: true, 
                        maintainAspectRatio: false,
                        plugins: {
                            legend: { position: 'bottom' }
                        }
                    }} 
                  />
                </div>
                <div className="flex gap-3 mt-3 text-sm">
                    <span className="flex items-center gap-1"><span style={{width: 10, height: 10, bgcolor: '#ef4444', borderRadius: '50%'}}></span> P: {overview?.today?.macro_breakdown?.protein.toFixed(1)}g</span>
                    <span className="flex items-center gap-1"><span style={{width: 10, height: 10, bgcolor: '#f59e0b', borderRadius: '50%'}}></span> C: {overview?.today?.macro_breakdown?.carbs.toFixed(1)}g</span>
                    <span className="flex items-center gap-1"><span style={{width: 10, height: 10, bgcolor: '#10b981', borderRadius: '50%'}}></span> F: {overview?.today?.macro_breakdown?.fat.toFixed(1)}g</span>
                </div>
              </>
            ) : (
              <div className="text-center p-5 text-muted">Log food to see breakdown.</div>
            )}
          </div>
        </div>
      </div>

      <div className="card mt-3">
        <div className="card-header">
            <h3 className="card-title">Weekly Summary</h3>
        </div>
        <div className="card-body">
            <p className="text-lg">{overview?.this_week?.summary || 'No summary available for this week.'}</p>
            <div className="grid grid-4 mt-3">
                <div className="p-3 bg-light rounded text-center">
                    <div className="text-muted text-smSmall">Completion Rate</div>
                    <div className="text-xl font-bold">{overview?.this_week?.morning_routine_completion_rate.toFixed(1)}%</div>
                </div>
                <div className="p-3 bg-light rounded text-center">
                    <div className="text-muted text-smSmall">Avg Calories</div>
                    <div className="text-xl font-bold">{overview?.this_week?.avg_calories_per_day.toFixed(0)}</div>
                </div>
                <div className="p-3 bg-light rounded text-center">
                    <div className="text-muted text-smSmall">Goals Met</div>
                    <div className="text-xl font-bold">{overview?.this_week?.completed_goals}</div>
                </div>
                <div className="p-3 bg-light rounded text-center">
                    <div className="text-muted text-smSmall">Total Logs</div>
                    <div className="text-xl font-bold">{overview?.this_week?.food_logs_count}</div>
                </div>
            </div>
        </div>
      </div>
    </div>
  );
}

export default Analytics;
