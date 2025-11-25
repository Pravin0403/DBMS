import React, { useEffect, useState } from 'react';
import { signOut } from 'firebase/auth';
import { auth } from '../firebase/firebase';
import {
  getEvents,
  createEvent,
  updateEvent,
  deleteEvent,
  setUserId,
  removeUserId,
} from '../api/api';
import EventItem from './EventItem';
import EventForm from './EventForm';
import './TaskList.css';

function EventsList({ user }) {
  const [events, setEvents] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [editingEvent, setEditingEvent] = useState(null);

  useEffect(() => {
    setUserId(user.uid);
    fetchEvents();
    return () => removeUserId();
  }, [user]);

  const fetchEvents = async () => {
    try {
      setLoading(true);
      const response = await getEvents();
      if (response.success) {
        setEvents(response.data || []);
      } else {
        alert('Failed to fetch events: ' + (response.error || 'Unknown error'));
      }
    } catch (error) {
      alert('Error fetching events: ' + (error.response?.data?.error || error.message));
    } finally {
      setLoading(false);
    }
  };

  const handleCreateEvent = async (eventData) => {
    try {
      const response = await createEvent(eventData);
      if (response.success) {
        setEvents([response.data, ...events]);
        setShowForm(false);
      } else {
        alert('Failed to create event: ' + (response.error || 'Unknown error'));
      }
    } catch (error) {
      alert('Failed to create event: ' + (error.response?.data?.error || error.message));
    }
  };

  const handleUpdateEvent = async (id, eventData) => {
    try {
      const dataToSend = {};
      if (eventData.title !== undefined) dataToSend.title = eventData.title;
      if (eventData.description !== undefined) dataToSend.description = eventData.description;
      if (eventData.start_time !== undefined) dataToSend.start_time = eventData.start_time;
      if (eventData.end_time !== undefined) dataToSend.end_time = eventData.end_time;

      const response = await updateEvent(id, dataToSend);
      if (response.success) {
        setEvents(events.map(e => e.id === id ? response.data : e));
        setEditingEvent(null);
        setShowForm(false);
      } else {
        alert('Failed to update event: ' + (response.error || 'Unknown error'));
      }
    } catch (error) {
      alert('Failed to update event: ' + (error.response?.data?.error || error.message));
    }
  };

  const handleDeleteEvent = async (id) => {
    try {
      const response = await deleteEvent(id);
      if (response.success) {
        setEvents(events.filter(e => e.id !== id));
      }
    } catch (error) {
      console.error('Error deleting event:', error);
    }
  };

  const handleEdit = (event) => {
    setEditingEvent(event);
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
        <div className="loading">Loading events...</div>
      </div>
    );
  }

  return (
    <div className="task-list-container">
      <div className="task-header">
        <h1>My Events</h1>
        <div className="user-info">
          <span>Welcome, {user.email}</span>
          <button onClick={handleLogout} className="btn-logout">Logout</button>
        </div>
      </div>

      {showForm ? (
        <EventForm
          eventItem={editingEvent}
          onSubmit={editingEvent ? (data) => handleUpdateEvent(editingEvent.id, data) : handleCreateEvent}
          onCancel={() => {
            setShowForm(false);
            setEditingEvent(null);
          }}
        />
      ) : (
        <button onClick={() => setShowForm(true)} className="btn-add-task">+ Add New Event</button>
      )}

      <div className="tasks-section">
        <div className="tasks-column">
          <h2>Events ({events.length})</h2>
          {events.length === 0 ? (
            <p className="empty-state">No events</p>
          ) : (
            events.map(ev => (
              <EventItem
                key={ev.id}
                eventItem={ev}
                onEdit={handleEdit}
                onDelete={handleDeleteEvent}
              />
            ))
          )}
        </div>
      </div>
    </div>
  );
}

export default EventsList;
