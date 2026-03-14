import { useEffect, useRef, useCallback } from 'react';
import toast from 'react-hot-toast';

const useWebSocket = (isAuthenticated) => {
  const ws = useRef(null);
  const reconnectTimeout = useRef(null);

  const connect = useCallback(() => {
    if (!isAuthenticated) return;

    const token = localStorage.getItem('auth_token');
    if (!token) return;

    // Use wss if https, otherwise ws
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = process.env.REACT_APP_WS_URL || 'localhost:8080';
    const wsUrl = `${protocol}//${host}/api/ws?token=${token}`;

    console.log('Connecting to WebSocket...');
    ws.current = new WebSocket(wsUrl);

    ws.current.onopen = () => {
      console.log('WebSocket Connected');
      if (reconnectTimeout.current) {
        clearTimeout(reconnectTimeout.current);
        reconnectTimeout.current = null;
      }
    };

    ws.current.onmessage = (event) => {
      try {
        const notification = JSON.parse(event.data);
        showNotification(notification);
      } catch (error) {
        console.error('WS message error:', error);
      }
    };

    ws.current.onclose = () => {
      console.log('WebSocket Disconnected. Reconnecting in 5s...');
      reconnectTimeout.current = setTimeout(connect, 5000);
    };

    ws.current.onerror = (error) => {
      console.error('WebSocket Error:', error);
      ws.current.close();
    };
  }, [isAuthenticated]);

  const showNotification = (notif) => {
    toast((t) => (
      <div className="flex items-start gap-4" onClick={() => toast.dismiss(t.id)}>
        <div className="text-2xl mt-1">
          {notif.type === 'achievement' ? '🏆' : notif.type === 'alert' ? '⚠️' : '⏰'}
        </div>
        <div>
          <p className="font-bold text-slate-800">{notif.title}</p>
          <p className="text-sm text-slate-600">{notif.message}</p>
        </div>
      </div>
    ), {
      duration: 5000,
      position: 'top-right',
      style: {
        background: '#fff',
        color: '#333',
        padding: '16px',
        borderRadius: '12px',
        boxShadow: '0 10px 15px -3px rgba(0, 0, 0, 0.1)',
      }
    });
  };

  useEffect(() => {
    if (isAuthenticated) {
      connect();
    } else {
      if (ws.current) {
        ws.current.close();
      }
    }

    return () => {
      if (ws.current) {
        ws.current.close();
      }
      if (reconnectTimeout.current) {
        clearTimeout(reconnectTimeout.current);
      }
    };
  }, [isAuthenticated, connect]);

  return ws.current;
};

export default useWebSocket;
