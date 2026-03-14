import React, { useState, useEffect } from 'react';
import { useAppStore } from '../store/store';
import { manualSync } from '../services/syncService';
import toast from 'react-hot-toast';

function SyncStatus() {
  const [isOnline, setIsOnline] = useState(navigator.onLine);
  const syncInProgress = useAppStore((state) => state.syncInProgress);
  const lastSyncTime = useAppStore((state) => state.lastSyncTime);

  useEffect(() => {
    const handleOnline = () => {
        setIsOnline(true);
        toast.success('Back online! Syncing data...');
    };
    const handleOffline = () => {
        setIsOnline(false);
        toast.error('You are offline. Changes will be saved locally.');
    };

    window.addEventListener('online', handleOnline);
    window.addEventListener('offline', handleOffline);

    return () => {
      window.removeEventListener('online', handleOnline);
      window.removeEventListener('offline', handleOffline);
    };
  }, []);

  const handleManualSync = async () => {
    if (!isOnline) {
      toast.error('Cannot sync while offline');
      return;
    }
    await manualSync();
    toast.success('Sync complete');
  };

  return (
    <div className={`sync-status-bar ${isOnline ? 'online' : 'offline'}`}>
      <div className="flex items-center gap-2 text-xs font-medium">
        <span className={`status-indicator ${isOnline ? 'bg-green-500' : 'bg-red-500'}`}></span>
        <span>{isOnline ? 'Online' : 'Offline Mode'}</span>
        {lastSyncTime && (
          <span className="text-slate-400">
            • Last synced: {new Date(lastSyncTime).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
          </span>
        )}
      </div>
      <button 
        className={`sync-btn ${syncInProgress ? 'spinning' : ''}`}
        onClick={handleManualSync}
        disabled={!isOnline || syncInProgress}
        title="Manual Sync"
      >
        🔄
      </button>
      <style jsx>{`
        .sync-status-bar {
          display: flex;
          align-items: center;
          justify-content: space-between;
          padding: 8px 12px;
          border-radius: 8px;
          margin-bottom: 12px;
          transition: all 0.3s ease;
        }
        .sync-status-bar.online {
          background: rgba(240, 253, 244, 0.5);
          border: 1px solid rgba(187, 247, 208, 0.5);
        }
        .sync-status-bar.offline {
          background: rgba(254, 242, 242, 0.5);
          border: 1px solid rgba(254, 202, 202, 0.5);
        }
        .status-indicator {
          width: 8px;
          height: 8px;
          border-radius: 50%;
          display: inline-block;
        }
        .sync-btn {
          border: none;
          background: none;
          cursor: pointer;
          font-size: 14px;
          padding: 2px;
          opacity: 0.7;
          transition: opacity 0.2s;
        }
        .sync-btn:hover {
          opacity: 1;
        }
        .sync-btn:disabled {
          cursor: not-allowed;
          filter: grayscale(1);
        }
        .spinning {
          animation: spin 1s linear infinite;
        }
        @keyframes spin {
          from { transform: rotate(0deg); }
          to { transform: rotate(360deg); }
        }
      `}</style>
    </div>
  );
}

export default SyncStatus;
