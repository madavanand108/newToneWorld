import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function FoodLogs() {
  const [logs, setLogs] = useState([]);
  const [newLog, setNewLog] = useState({
    date: new Date().toISOString().split('T')[0],
    meal: 'lunch',
    food_item: '',
    calories: 0,
    protein: 0,
    carbs: 0,
    fat: 0,
  });

  useEffect(() => {
    fetchLogs();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [newLog.date]);

  const fetchLogs = async () => {
    try {
      const response = await API.getFoodLogs(newLog.date);
      setLogs(response.data || []);
    } catch (error) {
      toast.error('Failed to fetch food logs');
    }
  };

  const handleAddLog = async () => {
    try {
      await API.createFoodLog({ ...newLog, date: new Date(newLog.date) });
      toast.success('Food log added!');
      setNewLog({
        date: new Date().toISOString().split('T')[0],
        meal: 'lunch',
        food_item: '',
        calories: 0,
        protein: 0,
        carbs: 0,
        fat: 0,
      });
      fetchLogs();
    } catch (error) {
      toast.error('Failed to add food log');
    }
  };

  return (
    <div className="page">
      <div className="page-header">
        <h1>🍽️ Food Logs</h1>
        <p>Track your meals and nutritional intake</p>
      </div>

      <div className="card mb-3">
        <div className="card-header">
          <h3>Add New Log</h3>
        </div>
        <div className="card-body">
          <div className="grid grid-4">
            <div className="form-group">
              <label>Date</label>
              <input
                type="date"
                value={newLog.date}
                onChange={(e) => setNewLog({ ...newLog, date: e.target.value })}
              />
            </div>
            <div className="form-group">
              <label>Meal Type</label>
              <select value={newLog.meal} onChange={(e) => setNewLog({ ...newLog, meal: e.target.value })}>
                <option value="breakfast">Breakfast</option>
                <option value="lunch">Lunch</option>
                <option value="dinner">Dinner</option>
                <option value="snack">Snack</option>
              </select>
            </div>
            <div className="form-group">
              <label>Food Item</label>
              <input
                type="text"
                value={newLog.food_item}
                onChange={(e) => setNewLog({ ...newLog, food_item: e.target.value })}
                placeholder="e.g., Grilled Chicken"
              />
            </div>
            <div className="form-group">
              <label>Calories</label>
              <input
                type="number"
                value={newLog.calories}
                onChange={(e) => setNewLog({ ...newLog, calories: parseInt(e.target.value) })}
              />
            </div>
          </div>
          <button className="btn btn-primary" onClick={handleAddLog}>
            Add Log
          </button>
        </div>
      </div>

      <div className="card">
        <div className="card-header">
          <h3>Today's Logs</h3>
        </div>
        <div className="card-body">
          <table>
            <thead>
              <tr>
                <th>Meal</th>
                <th>Food</th>
                <th>Calories</th>
                <th>Protein</th>
                <th>Carbs</th>
                <th>Fat</th>
              </tr>
            </thead>
            <tbody>
              {logs.map((log) => (
                <tr key={log.id}>
                  <td>{log.meal}</td>
                  <td>{log.food_item}</td>
                  <td>{log.calories}</td>
                  <td>{log.protein}g</td>
                  <td>{log.carbs}g</td>
                  <td>{log.fat}g</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

export default FoodLogs;
