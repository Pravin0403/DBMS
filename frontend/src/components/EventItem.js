import React from 'react';
import './TaskItem.css';

function EventItem({ eventItem, onEdit, onDelete }) {
  return (
    <div className="task-item">
      <div className="task-header-item">
        <h3 className="task-title">{eventItem.title}</h3>
      </div>

      {eventItem.description && (
        <p className="task-description">{eventItem.description}</p>
      )}

      <div className="task-footer">
        <span className="task-date">
          {new Date(eventItem.start_time).toLocaleString()} - {new Date(eventItem.end_time).toLocaleString()}
        </span>
        <div className="task-actions">
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onEdit(eventItem);
            }}
            className="btn-edit"
          >
            Edit
          </button>
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onDelete(eventItem.id);
            }}
            className="btn-delete"
          >
            Delete
          </button>
        </div>
      </div>
    </div>
  );
}

export default EventItem;
