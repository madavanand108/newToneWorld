import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function Habits() {
    const [habits, setHabits] = useState([]);
    const [loading, setLoading] = useState(true);
    const [showAddForm, setShowAddForm] = useState(false);
    const [newHabit, setNewHabit] = useState({ title: '', category: 'health', icon: '🎯' });

    useEffect(() => {
        fetchHabits();
    }, []);

    const fetchHabits = async () => {
        try {
            setLoading(true);
            const response = await API.getHabits();
            setHabits(response.data || []);
        } catch (error) {
            toast.error('Failed to fetch habits');
        } finally {
            setLoading(false);
        }
    };

    const handleAddHabit = async (e) => {
        e.preventDefault();
        try {
            await API.createHabit(newHabit);
            toast.success('Habit created!');
            setNewHabit({ title: '', category: 'health', icon: '🎯' });
            setShowAddForm(false);
            fetchHabits();
        } catch (error) {
            toast.error('Failed to create habit');
        }
    };

    const handleLogHabit = async (id) => {
        try {
            const today = new Date().toISOString().split('T')[0];
            await API.logHabit(id, { date: today, completed: true });
            toast.success('Habit logged!');
            fetchHabits();
        } catch (error) {
            toast.error('Failed to log habit');
        }
    };

    if (loading) return <div className="p-4 text-center">Loading habits...</div>;

    return (
        <div className="page">
            <div className="page-header flex justify-between items-center">
                <div>
                    <h1>🎯 Habits</h1>
                    <p className="text-muted">Build consistent routines</p>
                </div>
                <button
                    className="btn btn-primary"
                    onClick={() => setShowAddForm(!showAddForm)}
                >
                    {showAddForm ? 'Cancel' : '+ New Habit'}
                </button>
            </div>

            {showAddForm && (
                <div className="card mb-3">
                    <div className="card-header"><h3 className="card-title">Add New Habit</h3></div>
                    <div className="card-body">
                        <form onSubmit={handleAddHabit}>
                            <div className="form-group mb-2">
                                <label>Habit Name</label>
                                <input
                                    type="text"
                                    className="form-control"
                                    value={newHabit.title}
                                    onChange={(e) => setNewHabit({ ...newHabit, title: e.target.value })}
                                    required
                                />
                            </div>
                            <div className="form-group mb-2">
                                <label>Category</label>
                                <select
                                    className="form-control"
                                    value={newHabit.category}
                                    onChange={(e) => setNewHabit({ ...newHabit, category: e.target.value })}
                                >
                                    <option value="health">Health</option>
                                    <option value="fitness">Fitness</option>
                                    <option value="learning">Learning</option>
                                    <option value="productivity">Productivity</option>
                                </select>
                            </div>
                            <button type="submit" className="btn btn-primary">Create Habit</button>
                        </form>
                    </div>
                </div>
            )}

            <div className="grid grid-3">
                {habits.map((habit) => (
                    <div key={habit.id} className="card habit-card">
                        <div className="card-body">
                            <div className="flex justify-between items-start">
                                <div>
                                    <h3 className="mb-0">{habit.icon} {habit.title}</h3>
                                    <p className="text-muted text-sm">{habit.category}</p>
                                </div>
                                <button
                                    className="btn btn-success btn-sm"
                                    onClick={() => handleLogHabit(habit.id)}
                                >
                                    Done Today
                                </button>
                            </div>
                        </div>
                    </div>
                ))}
            </div>

            {habits.length === 0 && !showAddForm && (
                <div className="text-center p-5 card">
                    <p className="text-muted">No habits found. Start your first journey!</p>
                </div>
            )}
        </div>
    );
}

export default Habits;
