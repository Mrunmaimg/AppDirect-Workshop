import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { motion } from 'framer-motion';
import { useApp } from '../context/AppContext';
import { getAllAttendees, getDesignationBreakdown, getAllSpeakers, getAllSessions, clearAdminPassword } from '../services/api';
import AttendeesTab from '../components/admin/AttendeesTab';
import SpeakersTab from '../components/admin/SpeakersTab';
import SessionsTab from '../components/admin/SessionsTab';
import AnalyticsTab from '../components/admin/AnalyticsTab';

const AdminDashboard = () => {
  const [activeTab, setActiveTab] = useState('attendees');
  const navigate = useNavigate();
  const { setIsAdmin } = useApp();

  const handleLogout = () => {
    clearAdminPassword();
    setIsAdmin(false);
    navigate('/');
  };

  const tabs = [
    { id: 'attendees', label: 'Attendees' },
    { id: 'speakers', label: 'Speakers' },
    { id: 'sessions', label: 'Sessions' },
    { id: 'analytics', label: 'Analytics' },
  ];

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <div className="flex justify-between items-center">
            <h1 className="text-2xl font-bold text-gray-900">Admin Dashboard</h1>
            <button
              onClick={handleLogout}
              className="px-4 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700 transition-colors"
            >
              Logout
            </button>
          </div>
        </div>
      </header>

      {/* Tabs */}
      <div className="bg-white border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex space-x-8">
            {tabs.map((tab) => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`py-4 px-1 border-b-2 font-medium text-sm transition-colors ${
                  activeTab === tab.id
                    ? 'border-purple-600 text-purple-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                {tab.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Content */}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <motion.div
          key={activeTab}
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.3 }}
        >
          {activeTab === 'attendees' && <AttendeesTab />}
          {activeTab === 'speakers' && <SpeakersTab />}
          {activeTab === 'sessions' && <SessionsTab />}
          {activeTab === 'analytics' && <AnalyticsTab />}
        </motion.div>
      </main>
    </div>
  );
};

export default AdminDashboard;

