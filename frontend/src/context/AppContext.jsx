import { createContext, useContext, useState, useEffect } from 'react';
import { getAttendeeCount, getAllSessions } from '../services/api';

const AppContext = createContext();

export const useApp = () => {
  const context = useContext(AppContext);
  if (!context) {
    throw new Error('useApp must be used within AppProvider');
  }
  return context;
};

export const AppProvider = ({ children }) => {
  const [attendeeCount, setAttendeeCount] = useState(0);
  const [sessions, setSessions] = useState([]);
  const [isAdmin, setIsAdmin] = useState(false);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadInitialData();
    const interval = setInterval(loadAttendeeCount, 30000); // Update every 30 seconds
    return () => clearInterval(interval);
  }, []);

  const loadInitialData = async () => {
    try {
      await Promise.all([loadAttendeeCount(), loadSessions()]);
    } catch (error) {
      console.error('Error loading initial data:', error);
    } finally {
      setLoading(false);
    }
  };

  const loadAttendeeCount = async () => {
    try {
      const response = await getAttendeeCount();
      setAttendeeCount(response.data.count);
    } catch (error) {
      console.error('Error loading attendee count:', error);
    }
  };

  const loadSessions = async () => {
    try {
      const response = await getAllSessions();
      setSessions(response.data);
    } catch (error) {
      console.error('Error loading sessions:', error);
    }
  };

  const refreshData = () => {
    loadAttendeeCount();
    loadSessions();
  };

  return (
    <AppContext.Provider
      value={{
        attendeeCount,
        setAttendeeCount,
        sessions,
        setSessions,
        isAdmin,
        setIsAdmin,
        loading,
        refreshData,
      }}
    >
      {children}
    </AppContext.Provider>
  );
};

