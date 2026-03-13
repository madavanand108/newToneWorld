import React from 'react';
import ReactDOM from 'react-dom/client';
import App from './App';
import { initSync } from './services/syncService';
import './index.css';

const root = ReactDOM.createRoot(document.getElementById('root'));

// Initialize sync system
initSync();

root.render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);
