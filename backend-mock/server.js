import express from 'express';
import cors from 'cors';

const app = express();
const PORT = 8080;

// Middleware
app.use(cors({
  origin: 'http://localhost:5173',
  credentials: true
}));
app.use(express.json());

// In-memory storage (for development only)
let attendees = [];
let speakers = [];
let sessions = [];

// Admin password from environment or default
const ADMIN_PASSWORD = process.env.ADMIN_PASSWORD || 'admin123';

// Middleware to check admin password
const adminAuth = (req, res, next) => {
  const password = req.headers['x-admin-password'] || req.query.password;
  if (password !== ADMIN_PASSWORD) {
    return res.status(401).json({ error: 'Unauthorized' });
  }
  next();
};

// Public routes
app.get('/api/attendees/count', (req, res) => {
  res.json({ count: attendees.length });
});

app.post('/api/attendees', (req, res) => {
  const { name, email, designation } = req.body;
  if (!name || !email || !designation) {
    return res.status(400).json({ error: 'Name, email, and designation are required' });
  }
  const attendee = {
    id: `attendee-${Date.now()}`,
    name,
    email,
    designation,
    registeredAt: new Date().toISOString()
  };
  attendees.push(attendee);
  res.status(201).json(attendee);
});

app.get('/api/speakers', (req, res) => {
  res.json(speakers);
});

app.get('/api/sessions', (req, res) => {
  const sessionsWithSpeakers = sessions.map(session => {
    const speaker = speakers.find(s => s.id === session.speakerId);
    return { ...session, speaker };
  });
  res.json(sessionsWithSpeakers);
});

app.post('/api/admin/login', (req, res) => {
  const { password } = req.body;
  if (password === ADMIN_PASSWORD) {
    res.json({ message: 'Login successful', authenticated: true });
  } else {
    res.status(401).json({ error: 'Invalid password' });
  }
});

// Admin routes
app.get('/api/admin/attendees', adminAuth, (req, res) => {
  res.json(attendees);
});

app.get('/api/admin/attendees/designation-breakdown', adminAuth, (req, res) => {
  const breakdown = {};
  attendees.forEach(attendee => {
    breakdown[attendee.designation] = (breakdown[attendee.designation] || 0) + 1;
  });
  const result = Object.entries(breakdown).map(([designation, count]) => ({
    designation,
    count
  }));
  res.json(result);
});

app.get('/api/admin/speakers', adminAuth, (req, res) => {
  res.json(speakers);
});

app.post('/api/admin/speakers', adminAuth, (req, res) => {
  const speaker = {
    id: `speaker-${Date.now()}`,
    ...req.body
  };
  speakers.push(speaker);
  res.status(201).json(speaker);
});

app.put('/api/admin/speakers/:id', adminAuth, (req, res) => {
  const index = speakers.findIndex(s => s.id === req.params.id);
  if (index === -1) {
    return res.status(404).json({ error: 'Speaker not found' });
  }
  speakers[index] = { ...speakers[index], ...req.body, id: req.params.id };
  res.json(speakers[index]);
});

app.delete('/api/admin/speakers/:id', adminAuth, (req, res) => {
  const index = speakers.findIndex(s => s.id === req.params.id);
  if (index === -1) {
    return res.status(404).json({ error: 'Speaker not found' });
  }
  speakers.splice(index, 1);
  res.json({ message: 'Speaker deleted successfully' });
});

app.post('/api/admin/sessions', adminAuth, (req, res) => {
  const session = {
    id: `session-${Date.now()}`,
    ...req.body
  };
  sessions.push(session);
  res.json(session);
});

app.put('/api/admin/sessions/:id', adminAuth, (req, res) => {
  const index = sessions.findIndex(s => s.id === req.params.id);
  if (index === -1) {
    return res.status(404).json({ error: 'Session not found' });
  }
  sessions[index] = { ...sessions[index], ...req.body, id: req.params.id };
  res.json(sessions[index]);
});

app.delete('/api/admin/sessions/:id', adminAuth, (req, res) => {
  const index = sessions.findIndex(s => s.id === req.params.id);
  if (index === -1) {
    return res.status(404).json({ error: 'Session not found' });
  }
  sessions.splice(index, 1);
  res.json({ message: 'Session deleted successfully' });
});

app.listen(PORT, () => {
  console.log(`🚀 Mock Backend Server running on http://localhost:${PORT}`);
  console.log(`📝 Admin password: ${ADMIN_PASSWORD}`);
  console.log(`⚠️  This is a development mock server - data is stored in memory only`);
});

