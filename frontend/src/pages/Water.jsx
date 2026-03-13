import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function Water() {
    const [logs, setLogs] = useState([]);
    const [goal, setGoal] = useState(2500);
    const [loading, setLoading] = useState(true);
    const [todayIntake, setTodayIntake] = useState(0);

    useEffect(() => {
        fetchData();
    }, []);

    const fetchData = async () => {
        try {
            setLoading(true);
            const today = new Date().toISOString().split('T')[0];
            const [logsRes, goalRes] = await Promise.all([
                API.getWaterLogs(today),
                API.getWaterGoal()
            ]);
            setLogs(logsRes.data || []);
            setGoal(goalRes.data?.daily_goal_ml || 2500);

            const total = logsRes.data?.reduce((sum, log) => sum + log.amount_ml, 0) || 0;
            setTodayIntake(total);
        } catch (error) {
            toast.error('Failed to fetch water data');
        } finally {
            setLoading(false);
        }
    };

    const handleLogWater = async (amount) => {
        try {
            const today = new Date().toISOString().split('T')[0];
            await API.logWater({ amount_ml: amount, date: today });
            toast.success(`Logged ${amount}ml`);
            fetchData();
        } catch (error) {
            toast.error('Failed to log water');
        }
    };

    const updateGoal = async (newGoal) => {
        try {
            await API.updateWaterGoal({ daily_goal_ml: parseInt(newGoal) });
            toast.success('Goal updated');
            setGoal(newGoal);
        } catch (error) {
            toast.error('Failed to update goal');
        }
    };

    if (loading) return <div className="p-4 text-center">Loading water data...</div>;

    const progress = Math.min(100, (todayIntake / goal) * 100);

    return (
        <div className="page">
            <div className="page-header">
                <h1>💧 Water Intake</h1>
                <p className="text-muted">Stay hydrated throughout the day</p>
            </div>

            <div className="grid grid-2">
                <div className="card">
                    <div className="card-header"><h3 className="card-title">Today's Progress</h3></div>
                    <div className="card-body text-center">
                        <div className="water-progress-circle mb-3">
                            <span className="text-2xl font-bold">{todayIntake}</span>
                            <span className="text-muted"> / {goal} ml</span>
                        </div>
                        <div className="progress-bar-bg">
                            <div className="progress-bar-fill" style={{ width: `${progress}%`, backgroundColor: '#3b82f6' }}></div>
                        </div>
                        <p className="mt-2">{Math.floor(progress)}% of daily goal</p>
                    </div>
                </div>

                <div className="card">
                    <div className="card-header"><h3 className="card-title">Quick Add</h3></div>
                    <div className="card-body">
                        <div className="grid grid-2 gap-2">
                            <button className="btn btn-outline" onClick={() => handleLogWater(250)}>+ 250ml</button>
                            <button className="btn btn-outline" onClick={() => handleLogWater(500)}>+ 500ml</button>
                            <button className="btn btn-outline" onClick={() => handleLogWater(750)}>+ 750ml</button>
                            <button className="btn btn-primary" onClick={() => {
                                const custom = prompt('Enter custom amount (ml):');
                                if (custom) handleLogWater(parseInt(custom));
                            }}>Custom</button>
                        </div>
                        <div className="mt-4">
                            <label className="text-sm text-muted">Set Daily Goal (ml)</label>
                            <div className="flex gap-2">
                                <input
                                    type="number"
                                    className="form-control"
                                    value={goal}
                                    onChange={(e) => setGoal(e.target.value)}
                                />
                                <button className="btn btn-secondary" onClick={() => updateGoal(goal)}>Update</button>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            <div className="card mt-4">
                <div className="card-header"><h3 className="card-title">Recent Logs</h3></div>
                <div className="card-body">
                    <table className="table w-full">
                        <thead>
                            <tr>
                                <th>Time</th>
                                <th>Amount</th>
                            </tr>
                        </thead>
                        <tbody>
                            {logs.map((log) => (
                                <tr key={log.id}>
                                    <td>{new Date(log.logged_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</td>
                                    <td>{log.amount_ml} ml</td>
                                </tr>
                            ))}
                            {logs.length === 0 && <tr><td colSpan="2" className="text-center">No logs for today yet.</td></tr>}
                        </tbody>
                    </table>
                </div>
            </div>
        </div>
    );
}

export default Water;
