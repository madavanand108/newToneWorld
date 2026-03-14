import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function Courses() {
  const [courses, setCourses] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showAddForm, setShowAddForm] = useState(false);
  const [newCourse, setNewCourse] = useState({
    title: '',
    platform: '',
    total_lessons: '',
    completed_lessons: 0,
    notes: ''
  });

  useEffect(() => {
    fetchCourses();
  }, []);

  const fetchCourses = async () => {
    try {
      setLoading(true);
      const response = await API.getCourses();
      setCourses(response.data || []);
    } catch (error) {
      toast.error('Failed to fetch courses');
    } finally {
      setLoading(false);
    }
  };

  const handleUpdateProgress = async (id, completed, total) => {
    try {
      const nextProgress = completed + 1;
      await API.updateCourseProgress(id, { completed_lessons: nextProgress });
      fetchCourses();
    } catch (error) {
      toast.error('Failed to update progress');
    }
  };

  const handleCreateCourse = async (e) => {
    e.preventDefault();
    try {
      await API.createCourse({
        ...newCourse,
        total_lessons: parseInt(newCourse.total_lessons),
        completed_lessons: parseInt(newCourse.completed_lessons)
      });
      setShowAddForm(false);
      setNewCourse({
        title: '',
        platform: '',
        total_lessons: '',
        completed_lessons: 0,
        notes: ''
      });
      fetchCourses();
      toast.success('Course added successfully');
    } catch (error) {
      toast.error('Failed to add course');
    }
  };

  const handleDeleteCourse = async (id) => {
    if (!window.confirm('Are you sure you want to delete this course?')) return;
    try {
      await API.deleteCourse(id);
      fetchCourses();
      toast.success('Course deleted');
    } catch (error) {
      toast.error('Failed to delete target');
    }
  };

  if (loading) return (
    <div className="loader">
      <div className="spinner"></div>
      <p className="mt-2">Loading courses...</p>
    </div>
  );

  return (
    <div className="page">
      <div className="page-header flex-between">
        <div>
          <h1>📚 Courses</h1>
          <p className="text-muted">Track your online learning progress</p>
        </div>
        <button 
          className={`btn ${showAddForm ? 'btn-danger' : 'btn-primary'}`} 
          onClick={() => setShowAddForm(!showAddForm)}
        >
          {showAddForm ? 'Cancel' : 'Add New Course'}
        </button>
      </div>

      {showAddForm && (
        <div className="card mb-3">
          <div className="card-header">
            <h3 className="card-title">Add Course</h3>
          </div>
          <div className="card-body">
            <form onSubmit={handleCreateCourse}>
              <div className="grid grid-2">
                <div className="form-group">
                  <label>Course Title</label>
                  <input
                    type="text"
                    placeholder="e.g. Master React in 30 Days"
                    value={newCourse.title}
                    onChange={(e) => setNewCourse({ ...newCourse, title: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Platform</label>
                  <input
                    type="text"
                    placeholder="e.g. Udemy, Coursera, YouTube"
                    value={newCourse.platform}
                    onChange={(e) => setNewCourse({ ...newCourse, platform: e.target.value })}
                    required
                  />
                </div>
              </div>
              <div className="grid grid-2">
                <div className="form-group">
                  <label>Total Lessons</label>
                  <input
                    type="number"
                    placeholder="Total lessons/videos"
                    value={newCourse.total_lessons}
                    onChange={(e) => setNewCourse({ ...newCourse, total_lessons: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Completed Lessons</label>
                  <input
                    type="number"
                    value={newCourse.completed_lessons}
                    onChange={(e) => setNewCourse({ ...newCourse, completed_lessons: e.target.value })}
                  />
                </div>
              </div>
              <div className="form-group">
                <label>Notes</label>
                <textarea
                  placeholder="Notes about the course..."
                  value={newCourse.notes}
                  onChange={(e) => setNewCourse({ ...newCourse, notes: e.target.value })}
                ></textarea>
              </div>
              <div className="flex justify-end mt-2">
                <button type="submit" className="btn btn-primary">Add Course</button>
              </div>
            </form>
          </div>
        </div>
      )}

      <div className="grid grid-2">
        {courses.map((course) => {
          const progress = (course.completed_lessons / course.total_lessons) * 100;
          return (
            <div key={course.id} className="card">
              <div className="card-header">
                <div>
                  <h3 className="mb-1">{course.title}</h3>
                  <span className="badge badge-primary">{course.platform}</span>
                </div>
                <button className="btn btn-sm btn-danger" onClick={() => handleDeleteCourse(course.id)}>
                  Delete
                </button>
              </div>
              <div className="card-body">
                <div className="flex-between mb-2">
                  <span>Lessons: {course.completed_lessons} / {course.total_lessons}</span>
                  <span className="font-bold">{Math.round(progress)}%</span>
                </div>
                <div style={{ backgroundColor: 'var(--border)', height: '12px', borderRadius: '6px', overflow: 'hidden' }}>
                    <div style={{
                        backgroundColor: progress >= 100 ? 'var(--success)' : 'var(--secondary)',
                        width: `${Math.min(progress, 100)}%`,
                        height: '100%',
                        transition: 'width 0.3s ease'
                    }}></div>
                </div>
                {course.notes && <p className="mt-3 text-sm italic text-muted">Notes: {course.notes}</p>}
              </div>
              <div className="card-footer">
                <div className="flex gap-2">
                  <button
                    className="btn btn-secondary btn-sm"
                    onClick={() => handleUpdateProgress(course.id, course.completed_lessons, course.total_lessons)}
                    disabled={course.completed_lessons >= course.total_lessons}
                  >
                    +1 Lesson
                  </button>
                  <button
                     className="btn btn-outline btn-sm"
                     onClick={() => {
                       const amount = prompt(`How many lessons to add?`, '1');
                       if (amount && !isNaN(amount)) {
                         handleUpdateProgress(course.id, course.completed_lessons + parseInt(amount) - 1, course.total_lessons);
                       }
                     }}
                  >
                    Custom +
                  </button>
                </div>
                {course.status === 'completed' && <span className="badge badge-success">Finished!</span>}
              </div>
            </div>
          );
        })}
      </div>

      {courses.length === 0 && !showAddForm && (
        <div className="text-center p-5 card">
          <p className="text-muted">No courses tracked yet. Start learning today!</p>
          <button className="btn btn-primary mt-3" onClick={() => setShowAddForm(true)}>
            Add Your First Course
          </button>
        </div>
      )}
    </div>
  );
}

export default Courses;
