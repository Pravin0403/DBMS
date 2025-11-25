import axios from 'axios';

const API_URL = 'http://localhost:8080/api/v1';

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add user ID to all requests
export const setUserId = (userId) => {
  api.defaults.headers.common['X-User-ID'] = userId;
  console.log('User ID set for API requests:', userId);
};

export const removeUserId = () => {
  delete api.defaults.headers.common['X-User-ID'];
  console.log('User ID removed from API requests');
};

// Task API functions
export const getTasks = async () => {
  const response = await api.get('/tasks');
  return response.data;
};

export const getTask = async (id) => {
  const response = await api.get(`/tasks/${id}`);
  return response.data;
};

export const createTask = async (task) => {
  try {
    const response = await api.post('/tasks', task);
    return response.data;
  } catch (error) {
    console.error('Create task error:', error.response?.data || error.message);
    throw error;
  }
};

export const updateTask = async (id, task) => {
  try {
    const response = await api.put(`/tasks/${id}`, task);
    return response.data;
  } catch (error) {
    console.error('Update task error:', error.response?.data || error.message);
    throw error;
  }
};

export const deleteTask = async (id) => {
  try {
    const response = await api.delete(`/tasks/${id}`);
    return response.data;
  } catch (error) {
    console.error('Delete task error:', error.response?.data || error.message);
    throw error;
  }
};

// Calendar Events API functions
export const getEvents = async () => {
  const response = await api.get('/events');
  return response.data;
};

export const getEvent = async (id) => {
  const response = await api.get(`/events/${id}`);
  return response.data;
};

export const getEventsInRange = async (startISO, endISO) => {
  const response = await api.get('/events/range', { params: { start: startISO, end: endISO } });
  return response.data;
};

export const createEvent = async (event) => {
  try {
    const response = await api.post('/events', event);
    return response.data;
  } catch (error) {
    console.error('Create event error:', error.response?.data || error.message);
    throw error;
  }
};

export const updateEvent = async (id, event) => {
  try {
    const response = await api.put(`/events/${id}`, event);
    return response.data;
  } catch (error) {
    console.error('Update event error:', error.response?.data || error.message);
    throw error;
  }
};

export const deleteEvent = async (id) => {
  try {
    const response = await api.delete(`/events/${id}`);
    return response.data;
  } catch (error) {
    console.error('Delete event error:', error.response?.data || error.message);
    throw error;
  }
};

export default api;
