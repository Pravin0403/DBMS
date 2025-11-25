import React, { useState, useEffect } from 'react';
import { signOut } from 'firebase/auth';
import { auth } from '../firebase/firebase';
import { getTasks, createTask, updateTask, deleteTask, setUserId, removeUserId } from '../api/api';
import TaskItem from './TaskItem';
import TaskForm from './TaskForm';
import './TaskList.css';

function TaskList({ user }) {
  const [tasks, setTasks] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [editingTask, setEditingTask] = useState(null);

  useEffect(() => {
    
    setUserId(user.uid);
    
    fetchTasks();


    return () => {
      removeUserId();
    };
  }, [user]);

  const fetchTasks = async () => {
    try {
      setLoading(true);
      console.log('Fetching tasks...');
      const response = await getTasks();
      console.log('Tasks response:', response);
      if (response.success) {
        setTasks(response.data || []);
      } else {
        console.error('Failed to fetch tasks:', response.error);
        alert('Failed to fetch tasks: ' + (response.error || 'Unknown error'));
      }
    } catch (error) {
      console.error('Error fetching tasks:', error);
      alert('Error fetching tasks: ' + (error.response?.data?.error || error.message));
    } finally {
      setLoading(false);
    }
  };

  const handleCreateTask = async (taskData) => {
    try {
      console.log('Creating task with data:', taskData);
      const response = await createTask(taskData);
      console.log('Create task response:', response);
      if (response.success) {
        setTasks([response.data, ...tasks]);
        setShowForm(false);
      } else {
        alert('Failed to create task: ' + (response.error || 'Unknown error'));
      }
    } catch (error) {
      console.error('Error creating task:', error);
      alert('Failed to create task: ' + (error.response?.data?.error || error.message));
    }
  };

  const handleUpdateTask = async (id, taskData) => {
    try {
      console.log('Updating task with id:', id, 'data:', taskData);
      // Send only the fields that are being updated
      const dataToSend = {};
      if (taskData.title !== undefined) dataToSend.title = taskData.title;
      if (taskData.description !== undefined) dataToSend.description = taskData.description;
      if (taskData.status !== undefined) dataToSend.status = taskData.status;
      
      console.log('Sending update data:', dataToSend);
      const response = await updateTask(id, dataToSend);
      console.log('Update response:', response);
      if (response.success) {
        setTasks(tasks.map(t => t.id === id ? response.data : t));
        setEditingTask(null);
        setShowForm(false); // Close the form after successful update
      } else {
        alert('Failed to update task: ' + (response.error || 'Unknown error'));
      }
    } catch (error) {
      console.error('Error updating task:', error);
      alert('Failed to update task: ' + (error.response?.data?.error || error.message));
    }
  };

  const handleDeleteTask = async (id) => {
    try {
      const response = await deleteTask(id);
      if (response.success) {
        setTasks(tasks.filter(task => task.id !== id));
      }
    } catch (error) {
      console.error('Error deleting task:', error);
    }
  };

  const handleEdit = (task) => {
    setEditingTask(task);
    setShowForm(true);
  };

  const handleLogout = async () => {
    try {
      await signOut(auth);
      removeUserId();
    } catch (error) {
      console.error('Error signing out:', error);
    }
  };

  if (loading) {
    return (
      <div className="task-list-container">
        <div className="loading">Loading tasks...</div>
      </div>
    );
  }

  const pendingTasks = tasks.filter(task => task.status === 'pending');
  const doneTasks = tasks.filter(task => task.status === 'done');

  return (
    <div className="task-list-container">
      <div className="task-header">
        <h1>My Tasks</h1>
        <div className="user-info">
          <span>Welcome, {user.email}</span>
          <button onClick={handleLogout} className="btn-logout">
            Logout
          </button>
        </div>
      </div>

      {showForm ? (
        <TaskForm
          task={editingTask}
          onSubmit={editingTask ? (data) => handleUpdateTask(editingTask.id, data) : handleCreateTask}
          onCancel={() => {
            setShowForm(false);
            setEditingTask(null);
          }}
        />
      ) : (
        <button onClick={() => setShowForm(true)} className="btn-add-task">
          + Add New Task
        </button>
      )}

      <div className="tasks-section">
        <div className="tasks-column">
          <h2>Pending ({pendingTasks.length})</h2>
          {pendingTasks.length === 0 ? (
            <p className="empty-state">No pending tasks</p>
          ) : (
            pendingTasks.map(task => (
              <TaskItem
                key={task.id}
                task={task}
                onEdit={handleEdit}
                onDelete={handleDeleteTask}
                onStatusChange={(id, newStatus) => handleUpdateTask(id, { status: newStatus })}
              />
            ))
          )}
        </div>

        <div className="tasks-column">
          <h2>Completed ({doneTasks.length})</h2>
          {doneTasks.length === 0 ? (
            <p className="empty-state">No completed tasks</p>
          ) : (
            doneTasks.map(task => (
              <TaskItem
                key={task.id}
                task={task}
                onEdit={handleEdit}
                onDelete={handleDeleteTask}
                onStatusChange={(id, newStatus) => handleUpdateTask(id, { status: newStatus })}
              />
            ))
          )}
        </div>
      </div>
    </div>
  );
}

export default TaskList;
