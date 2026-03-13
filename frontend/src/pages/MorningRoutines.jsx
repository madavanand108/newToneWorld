import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function MorningRoutines() {
  const [routines, setRoutines] = useState([]);
  const [loading, setLoading] = useState(true);
  const [date, setDate] = useState(new Date().toISOString().split('T')[0]);

  useEffect(() => {
    fetchRoutines();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [date]);

  const fetchRoutines = async () => {
    try {
      setLoading(true);
      const response = await API.getMorningRoutines(date);
      setRoutines(response.data || []);
    } catch (error) {
      toast.error('Failed to fetch routines');
    } finally {
      setLoading(false);
    }
  };

  const handleToggleTask = async (routineId, taskIdx) => {
    const routine = routines.find(r => r.id === routineId);
    if (!routine) return;

    try {
      const updatedTasks = JSON.parse(routine.tasks);
      updatedTasks[taskIdx].completed = !updatedTasks[taskIdx].completed;

      await API.updateMorningRoutine(routineId, {
        ...routine,
        tasks: JSON.stringify(updatedTasks)
      });

      fetchRoutines();
    } catch (error) {
      toast.error('Failed to update task');
    }
  };

  if (loading) return <div className="p-4 text-center">Loading routines...</div>;

  return (
    <div className="page">
      <div className="page-header flex justify-between items-center">
        <div>
          <h1>🌅 Morning Routines</h1>
          <p className="text-muted">Start your day right</p>
        </div>
        <input
          type="date"
          className="form-control w-auto"
          value={date}
          onChange={(e) => setDate(e.target.value)}
        />
      </div>

      <div className="grid grid-2">
        {routines.map((routine) => {
          const tasks = JSON.parse(routine.tasks || '[]');
          return (
            <div key={routine.id} className="card">
              <div className="card-header">
                <h3 className="card-title">Tasks for {new Date(routine.date).toLocaleDateString()}</h3>
              </div>
              <div className="card-body">
                <ul className="list-unstyled">
                  {tasks.map((task, idx) => (
                    <li key={idx} className="flex items-center gap-2 mb-2">
                      <input
                        type="checkbox"
                        checked={task.completed}
                        onChange={() => handleToggleTask(routine.id, idx)}
                      />
                      <span className={task.completed ? 'text-muted line-through' : ''}>
                        {task.name}
                      </span>
                    </li>
                  ))}
                </ul>
                {routine.notes && <p className="mt-3 text-sm italic">Notes: {routine.notes}</p>}
              </div>
            </div>
          );
        })}
      </div>

      {routines.length === 0 && (
        <div className="text-center p-5 card">
          <p className="text-muted">No routine found for this date. Create one to get started!</p>
          <button className="btn btn-primary mt-2" onClick={() => toast('Feature: Create routine template coming soon!')}>
            Initialize Today's Routine
          </button>
        </div>
      )}
    </div>
  );
}

export default MorningRoutines;
