import React, { useState, useEffect } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function JobApplications() {
  const [jobs, setJobs] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showAddForm, setShowAddForm] = useState(false);
  const [newJob, setNewJob] = useState({
    company_name: '',
    job_title: '',
    notes: '',
    status: 'applied'
  });

  useEffect(() => {
    fetchJobs();
  }, []);

  const fetchJobs = async () => {
    try {
      setLoading(true);
      const response = await API.getJobApplications();
      setJobs(response.data || []);
    } catch (error) {
      toast.error('Failed to fetch job applications');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateJob = async (e) => {
    e.preventDefault();
    try {
      await API.createJobApplication(newJob);
      setShowAddForm(false);
      setNewJob({
        company_name: '',
        job_title: '',
        notes: '',
        status: 'applied'
      });
      fetchJobs();
      toast.success('Job application added');
    } catch (error) {
      toast.error('Failed to add job application');
    }
  };

  const handleUpdateStatus = async (id, status) => {
    const job = jobs.find(j => j.id === id);
    if (!job) return;

    try {
      await API.updateJobApplication(id, {
        ...job,
        status: status
      });
      fetchJobs();
      toast.success(`Status updated to ${status}`);
    } catch (error) {
      toast.error('Failed to update status');
    }
  };

  const handleDeleteJob = async (id) => {
    if (!window.confirm('Are you sure you want to delete this application?')) return;
    try {
      await API.deleteJobApplication(id);
      fetchJobs();
      toast.success('Job application deleted');
    } catch (error) {
      toast.error('Failed to delete job application');
    }
  };

  const getStatusBadgeClass = (status) => {
    switch (status) {
      case 'applied': return 'badge-primary';
      case 'interviewed': return 'badge-warning';
      case 'offer': return 'badge-success';
      case 'rejected': return 'badge-danger';
      default: return 'badge-primary';
    }
  };

  if (loading) return (
    <div className="loader">
      <div className="spinner"></div>
      <p className="mt-2">Loading applications...</p>
    </div>
  );

  return (
    <div className="page">
      <div className="page-header flex-between">
        <div>
          <h1>💼 Job Applications</h1>
          <p className="text-muted">Track your job search pipeline</p>
        </div>
        <button 
          className={`btn ${showAddForm ? 'btn-danger' : 'btn-primary'}`} 
          onClick={() => setShowAddForm(!showAddForm)}
        >
          {showAddForm ? 'Cancel' : 'Add New Application'}
        </button>
      </div>

      {showAddForm && (
        <div className="card mb-3">
          <div className="card-header">
            <h3 className="card-title">New Application</h3>
          </div>
          <div className="card-body">
            <form onSubmit={handleCreateJob}>
              <div className="grid grid-2">
                <div className="form-group">
                  <label>Company Name</label>
                  <input
                    type="text"
                    placeholder="e.g. Google, Apple"
                    value={newJob.company_name}
                    onChange={(e) => setNewJob({ ...newJob, company_name: e.target.value })}
                    required
                  />
                </div>
                <div className="form-group">
                  <label>Job Title</label>
                  <input
                    type="text"
                    placeholder="e.g. Senior Software Engineer"
                    value={newJob.job_title}
                    onChange={(e) => setNewJob({ ...newJob, job_title: e.target.value })}
                    required
                  />
                </div>
              </div>
              <div className="form-group">
                <label>Notes</label>
                <textarea
                  placeholder="Notes about the role, recruiter info, etc."
                  value={newJob.notes}
                  onChange={(e) => setNewJob({ ...newJob, notes: e.target.value })}
                ></textarea>
              </div>
              <div className="flex justify-end">
                <button type="submit" className="btn btn-primary">Save Application</button>
              </div>
            </form>
          </div>
        </div>
      )}

      <div className="card overflow-hidden p-0">
        <div style={{ overflowX: 'auto' }}>
            <table className="m-0" style={{ minWidth: '800px' }}>
              <thead>
                <tr>
                  <th>Company</th>
                  <th>Role</th>
                  <th>Status</th>
                  <th>Applied Date</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {jobs.map((job) => (
                  <tr key={job.id}>
                    <td>
                      <div className="font-bold">{job.company_name}</div>
                      {job.notes && <div className="text-sm text-muted italic truncate w-48">{job.notes}</div>}
                    </td>
                    <td>{job.job_title}</td>
                    <td>
                      <span className={`badge ${getStatusBadgeClass(job.status)}`}>
                        {job.status.charAt(0).toUpperCase() + job.status.slice(1)}
                      </span>
                    </td>
                    <td>{new Date(job.applied_at).toLocaleDateString()}</td>
                    <td>
                      <div className="flex gap-2">
                        <select
                          className="form-control btn-sm w-auto"
                          style={{ padding: '0.25rem 0.5rem' }}
                          value={job.status}
                          onChange={(e) => handleUpdateStatus(job.id, e.target.value)}
                        >
                          <option value="applied">Applied</option>
                          <option value="interviewed">Interviewed</option>
                          <option value="offer">Offer</option>
                          <option value="rejected">Rejected</option>
                        </select>
                        <button className="btn btn-sm btn-danger" onClick={() => handleDeleteJob(job.id)}>Delete</button>
                      </div>
                    </td>
                  </tr>
                ))}
                {jobs.length === 0 && (
                  <tr>
                    <td colSpan="5" className="text-center p-5 text-muted">
                      No applications tracked yet. Go get 'em!
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
        </div>
      </div>
    </div>
  );
}

export default JobApplications;
