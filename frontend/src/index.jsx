import React from 'react';
import ReactDOM from 'react-dom/client';
import App from './App';
import { initSync } from './services/syncService';
import * as serviceWorkerRegistration from './serviceWorkerRegistration';
import './index.css';

const root = ReactDOM.createRoot(document.getElementById('root'));

// Initialize sync system
initSync();

// Register service worker
serviceWorkerRegistration.register();

root.render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);
