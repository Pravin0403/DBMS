import React, { useEffect, useState } from 'react';
import './TaskForm.css';

function EventForm({ eventItem, onSubmit, onCancel }) {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [startTime, setStartTime] = useState('');
  const [endTime, setEndTime] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  useEffect(() => {
    if (eventItem) {
      setTitle(eventItem.title || '');
      setDescription(eventItem.description || '');
      setStartTime(eventItem.start_time ? new Date(eventItem.start_time).toISOString().slice(0,16) : '');
      setEndTime(eventItem.end_time ? new Date(eventItem.end_time).toISOString().slice(0,16) : '');
    }
  }, [eventItem]);

  const handleSubmit = (e) => {
    e.preventDefault();
    e.stopPropagation();
    if (!title.trim() || !startTime || !endTime || isSubmitting) return;
    setIsSubmitting(true);
    onSubmit({
      title: title.trim(),
      description: description.trim(),
      start_time: new Date(startTime).toISOString(),
      end_time: new Date(endTime).toISOString(),
    });
    setTimeout(() => setIsSubmitting(false), 500);
  };

  return (
    <div className="task-form-overlay">
      <div className="task-form">
        <h2>{eventItem ? 'Edit Event' : 'Create New Event'}</h2>
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Title *</label>
            <input
              type="text"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Enter event title"
              required
              autoFocus
            />
          </div>

          <div className="form-group">
            <label>Description</label>
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Enter event description (optional)"
              rows={4}
            />
          </div>

          <div className="form-group">
            <label>Start Time *</label>
            <input
              type="datetime-local"
              value={startTime}
              onChange={(e) => setStartTime(e.target.value)}
              required
            />
          </div>

          <div className="form-group">
            <label>End Time *</label>
            <input
              type="datetime-local"
              value={endTime}
              onChange={(e) => setEndTime(e.target.value)}
              required
            />
          </div>

          <div className="form-actions">
            <button type="button" onClick={(e) => { e.stopPropagation(); onCancel(); }} className="btn-cancel">Cancel</button>
            <button type="submit" disabled={isSubmitting} className="btn-submit">{isSubmitting ? 'Processing...' : (eventItem ? 'Update' : 'Create')}</button>
          </div>
        </form>
      </div>
    </div>
  );
}

export default EventForm;
