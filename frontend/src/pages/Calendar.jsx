import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';
import { 
  format, 
  startOfMonth, 
  endOfMonth, 
  startOfWeek, 
  endOfWeek, 
  eachDayOfInterval, 
  isSameMonth, 
  isSameDay, 
  addMonths, 
  subMonths 
} from 'date-fns';

function Calendar() {
  const [currentDate, setCurrentDate] = useState(new Date());
  const [monthlyData, setMonthlyData] = useState({});
  const [loading, setLoading] = useState(true);
  const [selectedDate, setSelectedDate] = useState(new Date());

  const monthStart = startOfMonth(currentDate);
  const monthEnd = endOfMonth(monthStart);
  const startDate = startOfWeek(monthStart);
  const endDate = endOfWeek(monthEnd);

  const calendarDays = eachDayOfInterval({
    start: startDate,
    end: endDate,
  });

  useEffect(() => {
    fetchMonthlyStats();
  }, [currentDate]);

  const fetchMonthlyStats = async () => {
    try {
      setLoading(true);
      const year = currentDate.getFullYear();
      const month = currentDate.getMonth() + 1;
      const response = await API.getMonthlyAnalytics(year, month);
      setMonthlyData(response.data || {});
    } catch (error) {
      toast.error('Failed to fetch monthly data');
    } finally {
      setLoading(false);
    }
  };

  const handlePrevMonth = () => setCurrentDate(subMonths(currentDate, 1));
  const handleNextMonth = () => setCurrentDate(addMonths(currentDate, 1));

  return (
    <div className="page anim-fade-in">
      <div className="page-header flex-between">
        <div>
          <h1>📅 Calendar</h1>
          <p className="text-muted">Review your history and consistency</p>
        </div>
        <div className="flex items-center gap-3 bg-card p-2 rounded shadow-sm border">
          <button className="btn btn-sm btn-outline px-3" onClick={handlePrevMonth}>&lt;</button>
          <h2 className="m-0 text-lg font-bold" style={{ minWidth: '150px', textAlign: 'center' }}>
            {format(currentDate, 'MMMM yyyy')}
          </h2>
          <button className="btn btn-sm btn-outline px-3" onClick={handleNextMonth}>&gt;</button>
        </div>
      </div>

      <div className="grid" style={{ gridTemplateColumns: '1fr 300px', gap: '1.5rem' }}>
        <div className="card p-0 overflow-hidden shadow-sm">
          <div className="grid grid-7 border-b bg-light font-bold text-center py-3">
            {['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].map(day => (
              <div key={day} className="text-sm uppercase tracking-wider text-muted-foreground">{day}</div>
            ))}
          </div>
          <div className="grid grid-7 text-center" style={{ height: '500px' }}>
            {calendarDays.map((day, idx) => {
              const dateStr = format(day, 'yyyy-MM-dd');
              const isToday = isSameDay(day, new Date());
              const isSelected = isSameDay(day, selectedDate);
              const isCurrentMonth = isSameMonth(day, monthStart);

              return (
                <div 
                  key={dateStr}
                  className={`p-2 border-r border-b relative cursor-pointer transition-colors hover:bg-slate-50 flex flex-col items-center justify-start ${!isCurrentMonth ? 'text-muted-foreground/40 bg-slate-50/50' : ''} ${isSelected ? 'bg-blue-50 ring-1 ring-inset ring-blue-500 z-10' : ''}`}
                  onClick={() => setSelectedDate(day)}
                  style={{ minHeight: '80px' }}
                >
                  <span className={`text-sm font-medium mb-1 transition-all ${isToday ? 'bg-blue-600 text-white p-1 rounded-full w-7 h-7 flex items-center justify-center shadow-sm' : 'p-1'}`}>
                    {format(day, 'd')}
                  </span>
                  <div className="flex gap-1 mt-auto pb-2">
                       {/* Visual indicators for demonstration */}
                       {isCurrentMonth && idx % 3 === 0 && <span className="w-2 h-2 bg-green-500 rounded-full shadow-sm" title="Morning Routine"></span>}
                       {isCurrentMonth && idx % 5 === 0 && <span className="w-2 h-2 bg-orange-500 rounded-full shadow-sm" title="Food Logs"></span>}
                       {isCurrentMonth && idx % 7 === 0 && <span className="w-2 h-2 bg-purple-500 rounded-full shadow-sm" title="Activity Target"></span>}
                  </div>
                </div>
              );
            })}
          </div>
        </div>

        <div className="flex flex-col gap-4">
          <div className="card shadow-md border-t-4 border-blue-600">
            <div className="card-header border-b pb-3">
              <h3 className="card-title text-xl font-bold">{format(selectedDate, 'EEEE, MMM d')}</h3>
            </div>
            <div className="card-body pt-4">
              <div className="space-y-4">
                <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-lg bg-orange-100 flex items-center justify-center text-xl">🥗</div>
                    <div>
                        <div className="font-bold">Food Logs</div>
                        <div className="text-sm text-muted">0 items tracked</div>
                    </div>
                </div>
                <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-lg bg-green-100 flex items-center justify-center text-xl">🌅</div>
                    <div>
                        <div className="font-bold">Morning Routine</div>
                        <div className="text-sm text-red-500">Not completed</div>
                    </div>
                </div>
                <div className="flex items-center gap-3">
                    <div className="w-10 h-10 rounded-lg bg-purple-100 flex items-center justify-center text-xl">🎯</div>
                    <div>
                        <div className="font-bold">Activity Targets</div>
                        <div className="text-sm text-muted">0 achieved</div>
                    </div>
                </div>
              </div>
              <button className="btn btn-primary w-full mt-6 shadow-sm" onClick={() => toast.success('Redirecting to daily view...')}>
                View Full Details
              </button>
            </div>
          </div>

          <div className="card shadow-sm">
            <div className="card-header border-b pb-3">
              <h3 className="card-title font-bold">Month Overview</h3>
            </div>
            <div className="card-body pt-4 space-y-3">
              <div className="flex justify-between items-center">
                <span className="text-muted-foreground">Total Calories</span>
                <span className="font-bold text-lg">{monthlyData.total_calories || 0}</span>
              </div>
              <hr className="border-slate-100" />
              <div className="flex justify-between items-center">
                <span className="text-muted-foreground">Goals Met</span>
                <span className="font-bold text-lg">{monthlyData.goals_completed || 0}</span>
              </div>
              <div className="mt-4 p-3 bg-blue-50 rounded-lg border border-blue-100">
                  <p className="text-xs text-blue-800 font-medium">Tip: Consistency is key! Try to maintain a 7-day streak for better results.</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export default Calendar;
