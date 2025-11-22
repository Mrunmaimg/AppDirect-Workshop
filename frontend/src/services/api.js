import axios from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add admin password to headers if available
export const setAdminPassword = (password) => {
  api.defaults.headers.common['X-Admin-Password'] = password;
};

export const clearAdminPassword = () => {
  delete api.defaults.headers.common['X-Admin-Password'];
};

// Attendees API
export const getAttendeeCount = () => api.get('/attendees/count');
export const createAttendee = (data) => api.post('/attendees', data);
export const getAllAttendees = () => api.get('/admin/attendees');
export const getDesignationBreakdown = () => api.get('/admin/attendees/designation-breakdown');

// Speakers API
export const getAllSpeakers = () => api.get('/speakers');
export const createSpeaker = (data) => api.post('/admin/speakers', data);
export const updateSpeaker = (id, data) => api.put(`/admin/speakers/${id}`, data);
export const deleteSpeaker = (id) => api.delete(`/admin/speakers/${id}`);

// Sessions API
export const getAllSessions = () => api.get('/sessions');
export const createSession = (data) => api.post('/admin/sessions', data);
export const updateSession = (id, data) => api.put(`/admin/sessions/${id}`, data);
export const deleteSession = (id) => api.delete(`/admin/sessions/${id}`);

// Admin API
export const adminLogin = (password) => api.post('/admin/login', { password });

export default api;

