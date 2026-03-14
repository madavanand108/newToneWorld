import React, { useState } from 'react';
import { API } from '../services/api';
import toast from 'react-hot-toast';

function Reports() {
  const [generating, setGenerating] = useState(false);

  const handleExport = async (format) => {
    try {
      setGenerating(true);
      const response = await API.exportAnalytics(format, 'monthly');
      
      toast.success(`Exporting as ${format.toUpperCase()}...`);
      
      if (format === 'csv' && typeof response.data === 'string') {
          const blob = new Blob([response.data], { type: 'text/csv' });
          const url = window.URL.createObjectURL(blob);
          const a = document.createElement('a');
          a.setAttribute('hidden', '');
          a.setAttribute('href', url);
          a.setAttribute('download', 'vitality-pulse-report.csv');
          document.body.appendChild(a);
          a.click();
          document.body.removeChild(a);
          toast.success('Download started');
      } else {
          // Simplified for JSON/other
          const dataStr = "data:text/json;charset=utf-8," + encodeURIComponent(JSON.stringify(response.data));
          const downloadAnchorNode = document.createElement('a');
          downloadAnchorNode.setAttribute("href",     dataStr);
          downloadAnchorNode.setAttribute("download", "vitality-pulse-report.json");
          document.body.appendChild(downloadAnchorNode);
          downloadAnchorNode.click();
          downloadAnchorNode.remove();
          toast.success('Download started');
      }

    } catch (error) {
      toast.error('Failed to generate report. Make sure backend is running.');
    } finally {
      setGenerating(false);
    }
  };

  const handlePDFDownload = async () => {
    try {
      setGenerating(true);
      const response = await API.downloadPDFReport();
      
      const url = window.URL.createObjectURL(new Blob([response.data]));
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', `Vitality_Pulse_Weekly_Report_${new Date().toISOString().split('T')[0]}.pdf`);
      document.body.appendChild(link);
      link.click();
      link.remove();
      toast.success('PDF downloaded successfully');
    } catch (error) {
      toast.error('Failed to generate PDF. Make sure backend is running.');
    } finally {
      setGenerating(false);
    }
  };

  return (
    <div className="page anim-fade-in">
      <div className="page-header">
        <h1>📋 Reports</h1>
        <p className="text-muted">Generate and export your activity data</p>
      </div>

      <div className="grid grid-2">
        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Data Export</h3>
          </div>
          <div className="card-body">
            <p>Download your complete activity history for backup or external analysis.</p>
            <div className="flex gap-2 mt-3">
              <button 
                className="btn btn-primary" 
                onClick={() => handleExport('csv')}
                disabled={generating}
              >
                {generating ? <span className="spinner"></span> : 'Export as CSV'}
              </button>
              <button 
                className="btn btn-outline" 
                onClick={() => handleExport('json')}
                disabled={generating}
              >
                Export as JSON
              </button>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Weekly Summaries</h3>
          </div>
          <div className="card-body">
            <p>Generate a high-level summary of your performance this week in PDF format.</p>
            <button 
              className="btn btn-secondary mt-3"
              onClick={handlePDFDownload}
              disabled={generating}
            >
              {generating ? <span className="spinner"></span> : 'Generate Weekly PDF'}
            </button>
          </div>
        </div>
      </div>

      <div className="card mt-3">
        <div className="card-header flex-between">
          <h3 className="card-title">Archive History</h3>
          <span className="text-sm text-muted">0 Reports</span>
        </div>
        <div className="card-body">
          <div className="text-center p-5 border-dashed border-2 rounded">
            <p className="text-muted font-italic">No reports have been archived yet.</p>
          </div>
        </div>
      </div>
    </div>
  );
}

export default Reports;
