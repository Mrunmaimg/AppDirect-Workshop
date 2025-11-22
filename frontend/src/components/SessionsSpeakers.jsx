import { motion } from 'framer-motion';
import { useApp } from '../context/AppContext';
import { useEffect } from 'react';

const SessionsSpeakers = () => {
  const { sessions, loading, refreshData } = useApp();

  useEffect(() => {
    refreshData();
  }, []);

  if (loading) {
    return (
      <section id="sessions" className="py-20 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto">
          <div className="text-center">
            <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-purple-600 mx-auto"></div>
          </div>
        </div>
      </section>
    );
  }

  return (
    <section id="sessions" className="py-20 px-4 sm:px-6 lg:px-8 bg-white">
      <div className="max-w-7xl mx-auto">
        <motion.div
          initial={{ opacity: 0, y: 30 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="text-center mb-16"
        >
          <h2 className="text-4xl sm:text-5xl font-bold text-gray-900 mb-4">
            Sessions & Speakers
          </h2>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            Discover our lineup of expert speakers and engaging sessions
          </p>
        </motion.div>

        {sessions.length === 0 ? (
          <div className="text-center py-12">
            <p className="text-gray-500 text-lg">No sessions available yet. Check back soon!</p>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
            {sessions.map((session, index) => (
              <motion.div
                key={session.id}
                initial={{ opacity: 0, y: 30 }}
                whileInView={{ opacity: 1, y: 0 }}
                viewport={{ once: true }}
                transition={{ duration: 0.5, delay: index * 0.1 }}
                className="bg-white rounded-xl shadow-lg hover:shadow-2xl transition-all duration-300 overflow-hidden border border-gray-100"
              >
                <div className="p-6">
                  <div className="flex items-start justify-between mb-4">
                    <span className="px-3 py-1 bg-purple-100 text-purple-700 rounded-full text-sm font-semibold">
                      {session.time || 'TBA'}
                    </span>
                  </div>
                  
                  <h3 className="text-2xl font-bold text-gray-900 mb-3">
                    {session.title}
                  </h3>
                  
                  <p className="text-gray-600 mb-6 line-clamp-3">
                    {session.description}
                  </p>

                  {session.speaker && (
                    <div className="flex items-center space-x-4 pt-4 border-t border-gray-100">
                      <div className="w-12 h-12 rounded-full bg-gradient-to-br from-purple-400 to-pink-400 flex items-center justify-center text-white font-bold text-lg">
                        {session.speaker.name.charAt(0).toUpperCase()}
                      </div>
                      <div>
                        <p className="font-semibold text-gray-900">{session.speaker.name}</p>
                        {session.speaker.bio && (
                          <p className="text-sm text-gray-500 line-clamp-1">{session.speaker.bio}</p>
                        )}
                      </div>
                    </div>
                  )}
                </div>
              </motion.div>
            ))}
          </div>
        )}
      </div>
    </section>
  );
};

export default SessionsSpeakers;

