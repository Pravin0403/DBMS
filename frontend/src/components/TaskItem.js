import React from 'react';
import './TaskItem.css';

function TaskItem({ task, onEdit, onDelete, onStatusChange }) {
  const handleStatusToggle = () => {
    const newStatus = task.status === 'pending' ? 'done' : 'pending';
    onStatusChange(task.id, newStatus);
  };

  // For both pending and completed tasks, show full features
  return (
    <div className={`task-item ${task.status}`}>
      <div className="task-header-item">
        <input
          type="checkbox"
          checked={task.status === 'done'}
          onChange={handleStatusToggle}
          className="task-checkbox"
        />
        <h3 className="task-title">{task.title}</h3>
      </div>
      
      {task.description && (
        <p className="task-description">{task.description}</p>
      )}
      
      <div className="task-footer">
        <span className="task-date">
          {task.status === 'done' 
            ? `Completed on ${new Date(task.created_at).toLocaleDateString()}`
            : new Date(task.created_at).toLocaleDateString()}
        </span>
        <div className="task-actions">
          <button 
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onEdit(task);
            }} 
            className="btn-edit"
          >
            Edit
          </button>
          <button 
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onDelete(task.id);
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

export default TaskItem;
