import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function Notifications() {
  const [notifications, setNotifications] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchNotifications();
  }, []);

  const fetchNotifications = async () => {
    try {
      setLoading(true);
      const response = await API.getNotifications();
      setNotifications(response.data.notifications || []);
    } catch (error) {
      toast.error('Failed to fetch notifications');
    } finally {
      setLoading(false);
    }
  };

  const getNotifIcon = (type) => {
    switch (type) {
      case 'reminder': return '⏰';
      case 'achievement': return '🏆';
      case 'alert': return '⚠️';
      default: return '✉️';
    }
  };

  const clearNotification = (id) => {
    setNotifications(notifications.filter(n => n.id !== id));
    toast.success('Notification cleared');
  };

  if (loading) return (
    <div className="loader">
      <div className="spinner"></div>
      <p className="mt-2">Loading notifications...</p>
    </div>
  );

  return (
    <div className="page anim-fade-in">
      <div className="page-header flex-between border-b pb-4 mb-6">
        <div>
          <h1 className="text-3xl font-bold">🔔 Notifications</h1>
          <p className="text-muted text-lg">Stay on top of your daily goals and health alerts</p>
        </div>
        {notifications.length > 0 && (
            <button className="btn btn-outline hover:bg-red-50 hover:text-red-500 hover:border-red-200 transition-colors" onClick={() => { setNotifications([]); toast.success('All cleared'); }}>
                Clear All
            </button>
        )}
      </div>

      <div className="max-w-3xl mx-auto">
        {notifications.length === 0 ? (
          <div className="card text-center py-20 bg-slate-50/30 border-dashed border-2 border-slate-200 rounded-2xl">
            <div className="text-6xl mb-6">✨</div>
            <h3 className="text-2xl font-bold text-slate-800">InBox Zero!</h3>
            <p className="text-slate-500 text-lg">You're all caught up with your notifications. Great job!</p>
          </div>
        ) : (
          <div className="space-y-4">
            {notifications.map((notif) => (
              <div key={notif.id} className="card overflow-hidden hover:shadow-md transition-all cursor-pointer group relative border-l-4 border-l-blue-500 bg-white">
                <div className="p-5 flex gap-5 items-start">
                    <div className="w-14 h-14 rounded-2xl bg-slate-50 flex items-center justify-center text-3xl shadow-inner border border-slate-100 flex-shrink-0">
                        {getNotifIcon(notif.type)}
                    </div>
                    <div className="flex-1">
                        <div className="flex justify-between items-center mb-1">
                            <h4 className="font-bold text-xl text-slate-800 leading-tight">{notif.title}</h4>
                            <span className="text-xs font-medium text-slate-400 uppercase tracking-tighter">Just now</span>
                        </div>
                        <p className="text-slate-600 text-lg">{notif.message}</p>
                        <div className="mt-3 flex gap-2">
                             <span className={`px-2 py-1 rounded-md text-[10px] font-bold uppercase tracking-wider ${notif.type === 'achievement' ? 'bg-green-100 text-green-700' : 'bg-blue-100 text-blue-700'}`}>
                                {notif.type}
                             </span>
                        </div>
                    </div>
                    <button 
                        className="opacity-0 group-hover:opacity-100 transition-opacity absolute top-4 right-4 w-8 h-8 rounded-full bg-slate-100 flex items-center justify-center text-slate-400 hover:bg-red-100 hover:text-red-500 shadow-sm"
                        onClick={(e) => { e.stopPropagation(); clearNotification(notif.id); }}
                        title="Clear notification"
                    >
                        ✕
                    </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

export default Notifications;
