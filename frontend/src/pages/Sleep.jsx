import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function Sleep() {
    const [logs, setLogs] = useState([]);
    const [loading, setLoading] = useState(true);
    const [showLogForm, setShowLogForm] = useState(false);
    const [newLog, setNewLog] = useState({
        date: new Date().toISOString().split('T')[0],
        sleep_time: '',
        wake_time: '',
        quality: 3,
        notes: ''
    });

    useEffect(() => {
        fetchSleepLogs();
    }, []);

    const fetchSleepLogs = async () => {
        try {
            setLoading(true);
            const response = await API.getSleepLogs();
            setLogs(response.data || []);
        } catch (error) {
            toast.error('Failed to fetch sleep logs');
        } finally {
            setLoading(false);
        }
    };

    const handleLogSleep = async (e) => {
        e.preventDefault();
        try {
            // Basic validation and RFC3339 conversion
            const sTime = new Date(`${newLog.date}T${newLog.sleep_time}:00Z`).toISOString();
            const wDate = new Date(newLog.date);
            if (newLog.wake_time < newLog.sleep_time) {
                wDate.setDate(wDate.getDate() + 1);
            }
            const wTime = new Date(`${wDate.toISOString().split('T')[0]}T${newLog.wake_time}:00Z`).toISOString();

            await API.logSleep({
                ...newLog,
                sleep_time: sTime,
                wake_time: wTime
            });
            toast.success('Sleep logged!');
            setShowLogForm(false);
            fetchSleepLogs();
        } catch (error) {
            toast.error('Failed to log sleep');
        }
    };

    if (loading) return <div className="p-4 text-center">Loading sleep logs...</div>;

    return (
        <div className="page">
            <div className="page-header flex justify-between items-center">
                <div>
                    <h1>💤 Sleep Tracker</h1>
                    <p className="text-muted">Monitor your rest quality</p>
                </div>
                <button
                    className="btn btn-primary"
                    onClick={() => setShowLogForm(!showLogForm)}
                >
                    {showLogForm ? 'Cancel' : 'Log Last Night'}
                </button>
            </div>

            {showLogForm && (
                <div className="card mb-3">
                    <div className="card-header"><h3 className="card-title">Log Sleep</h3></div>
                    <div className="card-body">
                        <form onSubmit={handleLogSleep}>
                            <div className="grid grid-2 gap-2 mb-2">
                                <div className="form-group">
                                    <label>Date</label>
                                    <input type="date" className="form-control" value={newLog.date} onChange={e => setNewLog({ ...newLog, date: e.target.value })} required />
                                </div>
                                <div className="form-group">
                                    <label>Quality (1-5)</label>
                                    <select className="form-control" value={newLog.quality} onChange={e => setNewLog({ ...newLog, quality: parseInt(e.target.value) })}>
                                        <option value="1">1 - Very Poor</option>
                                        <option value="2">2 - Poor</option>
                                        <option value="3">3 - Average</option>
                                        <option value="4">4 - Good</option>
                                        <option value="5">5 - Excellent</option>
                                    </select>
                                </div>
                            </div>
                            <div className="grid grid-2 gap-2 mb-2">
                                <div className="form-group">
                                    <label>Sleep Time</label>
                                    <input type="time" className="form-control" value={newLog.sleep_time} onChange={e => setNewLog({ ...newLog, sleep_time: e.target.value })} required />
                                </div>
                                <div className="form-group">
                                    <label>Wake Time</label>
                                    <input type="time" className="form-control" value={newLog.wake_time} onChange={e => setNewLog({ ...newLog, wake_time: e.target.value })} required />
                                </div>
                            </div>
                            <div className="form-group mb-2">
                                <label>Notes</label>
                                <textarea className="form-control" value={newLog.notes} onChange={e => setNewLog({ ...newLog, notes: e.target.value })}></textarea>
                            </div>
                            <button type="submit" className="btn btn-primary">Save Log</button>
                        </form>
                    </div>
                </div>
            )}

            <div className="card">
                <div className="card-header"><h3 className="card-title">Sleep History</h3></div>
                <div className="card-body">
                    <table className="table w-full">
                        <thead>
                            <tr>
                                <th>Date</th>
                                <th>Duration</th>
                                <th>Quality</th>
                                <th>Range</th>
                            </tr>
                        </thead>
                        <tbody>
                            {logs.map((log) => (
                                <tr key={log.id}>
                                    <td>{new Date(log.date).toLocaleDateString()}</td>
                                    <td>{Math.floor(log.duration_minutes / 60)}h {log.duration_minutes % 60}m</td>
                                    <td>{'⭐'.repeat(log.quality)}</td>
                                    <td className="text-sm">
                                        {new Date(log.sleep_time).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })} -
                                        {new Date(log.wake_time).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                                    </td>
                                </tr>
                            ))}
                            {logs.length === 0 && <tr><td colSpan="4" className="text-center">No logs found.</td></tr>}
                        </tbody>
                    </table>
                </div>
            </div>
        </div>
    );
}

export default Sleep;
