import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function ActivityTargets() {
  const [targets, setTargets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showAddForm, setShowAddForm] = useState(false);
  const [newTarget, setNewTarget] = useState({
    title: '',
    category: 'fitness',
    goal: '',
    unit: '',
    frequency: 'daily',
    start_date: new Date().toISOString().split('T')[0],
    end_date: ''
  });

  useEffect(() => {
    fetchTargets();
  }, []);

  const fetchTargets = async () => {
    try {
      setLoading(true);
      const response = await API.getActivityTargets();
      setTargets(response.data || []);
    } catch (error) {
      toast.error('Failed to fetch activity targets');
    } finally {
      setLoading(false);
    }
  };

  const handleUpdateProgress = async (id, current, goal) => {
    try {
      const nextProgress = current + 1;
      await API.updateActivityProgress(id, { current: nextProgress });
      fetchTargets();
    } catch (error) {
      toast.error('Failed to update progress');
    }
  };

  const handleCreateTarget = async (e) => {
    e.preventDefault();
    try {
      await API.createActivityTarget({
        ...newTarget,
        goal: parseInt(newTarget.goal)
      });
      setShowAddForm(false);
      setNewTarget({
        title: '',
        category: 'fitness',
        goal: '',
        unit: '',
        frequency: 'daily',
        start_date: new Date().toISOString().split('T')[0],
        end_date: ''
      });
      fetchTargets();
      toast.success('Target created successfully');
    } catch (error) {
      toast.error('Failed to create target');
    }
  };

  const handleDeleteTarget = async (id) => {
    if (!window.confirm('Are you sure you want to delete this target?')) return;
    try {
      await API.deleteActivityTarget(id);
      fetchTargets();
      toast.success('Target deleted');
    } catch (error) {
      toast.error('Failed to delete target');
    }
  };

  if (loading) return (
    <div className="loader">
      <div className="spinner"></div>
      <p className="mt-2">Loading targets...</p>
    </div>
  );

  return (
    <div className="page">
      <div className="page-header flex-between">
        <div>
          <h1>🎯 Activity Targets</h1>
          <p className="text-muted">Set and track your personal goals</p>
        </div>
        <button 
          className={`btn ${showAddForm ? 'btn-danger' : 'btn-primary'}`} 
          onClick={() => setShowAddForm(!showAddForm)}
        >
          {showAddForm ? 'Cancel' : 'Add New Target'}
        </button>
      </div>

      {showAddForm && (
        <div className="card mb-3">
          <div className="card-header">
            <h3 className="card-title">New Target</h3>
          </div>
          <div className="card-body">
            <form onSubmit={handleCreateTarget}>
              <div className="grid grid-2">
                <div className="form-group">
                  <label>Title</label>
                  <input
                    type="text"
                    placeholder="e.g. Daily Steps"
                    value={newTarget.title}
                    onChange={(e) => setNewTarget({ ...newTarget, title: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Category</label>
                  <select
                    value={newTarget.category}
                    onChange={(e) => setNewTarget({ ...newTarget, category: e.target.value })}
                  >
                    <option value="fitness">Fitness</option>
                    <option value="health">Health</option>
                    <option value="learning">Learning</option>
                    <option value="work">Work</option>
                  </select>
                </div>
              </div>
              <div className="grid grid-3">
                <div className="form-group">
                  <label>Goal (Number)</label>
                  <input
                    type="number"
                    placeholder="10000"
                    value={newTarget.goal}
                    onChange={(e) => setNewTarget({ ...newTarget, goal: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Unit</label>
                  <input
                    type="text"
                    placeholder="steps"
                    value={newTarget.unit}
                    onChange={(e) => setNewTarget({ ...newTarget, unit: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Frequency</label>
                  <select
                    value={newTarget.frequency}
                    onChange={(e) => setNewTarget({ ...newTarget, frequency: e.target.value })}
                  >
                    <option value="daily">Daily</option>
                    <option value="weekly">Weekly</option>
                    <option value="monthly">Monthly</option>
                  </select>
                </div>
              </div>
              <div className="flex justify-end mt-2">
                <button type="submit" className="btn btn-primary">Create Target</button>
              </div>
            </form>
          </div>
        </div>
      )}

      <div className="grid grid-2">
        {targets.map((target) => {
          const progress = (target.current / target.goal) * 100;
          return (
            <div key={target.id} className="card">
              <div className="card-header">
                <div>
                  <h3 className="mb-1">{target.title}</h3>
                  <span className={`badge badge-primary`}>{target.category}</span>
                </div>
                <button className="btn btn-sm btn-danger" onClick={() => handleDeleteTarget(target.id)}>
                  Delete
                </button>
              </div>
              <div className="card-body">
                <div className="flex-between mb-2">
                  <span>Progress: {target.current} / {target.goal} {target.unit}</span>
                  <span className="font-bold">{Math.round(progress)}%</span>
                </div>
                <div style={{ backgroundColor: 'var(--border)', height: '12px', borderRadius: '6px', overflow: 'hidden' }}>
                    <div style={{
                        backgroundColor: progress >= 100 ? 'var(--success)' : 'var(--primary)',
                        width: `${Math.min(progress, 100)}%`,
                        height: '100%',
                        transition: 'width 0.3s ease'
                    }}></div>
                </div>
              </div>
              <div className="card-footer">
                <div className="flex gap-2">
                  <button
                    className="btn btn-success btn-sm"
                    onClick={() => handleUpdateProgress(target.id, target.current, target.goal)}
                    disabled={target.current >= target.goal}
                  >
                    +1 {target.unit}
                  </button>
                  <button
                     className="btn btn-outline btn-sm"
                     onClick={() => {
                       const amount = prompt(`Add how many ${target.unit}?`, '1');
                       if (amount && !isNaN(amount)) {
                         handleUpdateProgress(target.id, target.current + parseInt(amount) - 1, target.goal);
                       }
                     }}
                  >
                    Custom +
                  </button>
                </div>
                {target.status === 'completed' && <span className="badge badge-success">Completed!</span>}
              </div>
            </div>
          );
        })}
      </div>

      {targets.length === 0 && !showAddForm && (
        <div className="text-center p-5 card">
          <p className="text-muted">No activity targets yet. Create one to start tracking!</p>
          <button className="btn btn-primary mt-3" onClick={() => setShowAddForm(true)}>
            Create First Target
          </button>
        </div>
      )}
    </div>
  );
}

export default ActivityTargets;
