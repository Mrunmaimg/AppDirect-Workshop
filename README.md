# AppDirect India AI Workshop - Event Registration SPA

A production-ready React Single Page Application (SPA) for event registration with a Golang backend and Firestore database integration.

## Features

- **Modern React Frontend**: Built with Vite, React, Tailwind CSS, and Framer Motion
- **Golang REST API**: Fast and efficient backend with Gin framework
- **Firestore Database**: Cloud-based NoSQL database with subcollection support
- **Admin Dashboard**: Password-protected admin panel with CRUD operations
- **Real-time Updates**: Live attendee count and analytics
- **Responsive Design**: Mobile-first, premium UI with smooth animations
- **Docker Support**: Containerized deployment ready

## Project Structure

```
AppDirect-Workshop/
├── frontend/          # React SPA
│   ├── src/
│   │   ├── components/    # React components
│   │   ├── pages/         # Page components
│   │   ├── services/      # API service layer
│   │   └── context/       # React Context
│   └── package.json
├── backend/           # Golang REST API
│   ├── handlers/      # HTTP handlers
│   ├── models/        # Data models
│   ├── firestore/     # Firestore client
│   ├── middleware/    # Auth, CORS middleware
│   └── main.go
├── docker-compose.yml
└── README.md
```

## Prerequisites

- **Node.js** (v18 or higher)
- **Go** (v1.21 or higher)
- **Firebase Account** with Firestore enabled
- **Docker** (optional, for containerized deployment)

## Firebase Setup

1. **Create a Firebase Project**:
   - Go to [Firebase Console](https://console.firebase.google.com/)
   - Create a new project or use an existing one
   - Enable Firestore Database

2. **Generate Service Account Key**:
   - Navigate to Project Settings → Service Accounts
   - Click "Generate New Private Key"
   - Save the JSON file as `firebase-service-account.json` in the project root
   - **Important**: This file is excluded from git (see `.gitignore`)

3. **Firestore Structure**:
   The application uses the following structure:
   ```
   workshop/
     └── {FIRESTORE_SUBCOLLECTION_ID}/
         ├── attendees/
         ├── speakers/
         └── sessions/
   ```

## Environment Variables

Create a `.env` file in the project root (use `.env.example` as a template):

### Backend Variables
```bash
FIREBASE_SERVICE_ACCOUNT_PATH=./firebase-service-account.json
FIRESTORE_SUBCOLLECTION_ID=workshop-2024
ADMIN_PASSWORD=your-secure-password-here
PORT=8080
CORS_ORIGIN=http://localhost:5173
```

### Frontend Variables
Create `frontend/.env`:
```bash
VITE_API_BASE_URL=http://localhost:8080/api
```

## Local Development Setup

### Backend Setup

1. **Navigate to backend directory**:
   ```bash
   cd backend
   ```

2. **Install Go dependencies**:
   ```bash
   go mod download
   ```

3. **Run the server**:
   ```bash
   go run main.go
   ```

   The backend will start on `http://localhost:8080`

### Frontend Setup

1. **Navigate to frontend directory**:
   ```bash
   cd frontend
   ```

2. **Install dependencies**:
   ```bash
   npm install
   ```

3. **Start development server**:
   ```bash
   npm run dev
   ```

   The frontend will start on `http://localhost:5173`

## Docker Deployment

### Using Docker Compose

1. **Ensure environment variables are set** in `.env` file

2. **Place Firebase service account JSON** in project root as `firebase-service-account.json`

3. **Build and run**:
   ```bash
   docker-compose up --build
   ```

   This will start both frontend and backend services.

### Individual Docker Builds

**Backend**:
```bash
cd backend
docker build -t workshop-backend .
docker run -p 8080:8080 --env-file ../.env -v $(pwd)/../firebase-service-account.json:/app/firebase-service-account.json workshop-backend
```

**Frontend**:
```bash
cd frontend
docker build -t workshop-frontend .
docker run -p 80:80 workshop-frontend
```

## API Endpoints

### Public Endpoints

- `GET /api/attendees/count` - Get total attendee count
- `POST /api/attendees` - Register a new attendee
- `GET /api/speakers` - Get all speakers
- `GET /api/sessions` - Get all sessions with speaker details
- `POST /api/admin/login` - Admin login

### Admin Endpoints (Require password in header: `X-Admin-Password`)

- `GET /api/admin/attendees` - Get all attendees
- `GET /api/admin/attendees/designation-breakdown` - Get breakdown by designation
- `POST /api/admin/speakers` - Create speaker
- `PUT /api/admin/speakers/:id` - Update speaker
- `DELETE /api/admin/speakers/:id` - Delete speaker
- `POST /api/admin/sessions` - Create session
- `PUT /api/admin/sessions/:id` - Update session
- `DELETE /api/admin/sessions/:id` - Delete session

## Admin Dashboard

1. Click "Admin Login" in the footer
2. Enter the admin password (set in `ADMIN_PASSWORD` environment variable)
3. Access the dashboard with:
   - **Attendees**: View all registered attendees
   - **Speakers**: Add, edit, delete speakers
   - **Sessions**: Add, edit, delete sessions
   - **Analytics**: View pie chart of attendee breakdown by designation

## Security Best Practices

- ✅ No sensitive data in repository
- ✅ Environment variables for all secrets
- ✅ Firebase service account excluded from git
- ✅ CORS configured for specific origins
- ✅ Password-protected admin routes
- ✅ Input validation on both frontend and backend

## Development

### Frontend Scripts
- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run preview` - Preview production build

### Backend
- `go run main.go` - Run development server
- `go build` - Build binary

## Troubleshooting

### Firebase Connection Issues
- Verify service account JSON path is correct
- Check that Firestore is enabled in Firebase Console
- Ensure the service account has Firestore permissions

### CORS Errors
- Verify `CORS_ORIGIN` matches your frontend URL
- Check that backend is running on the correct port

### Admin Login Fails
- Verify `ADMIN_PASSWORD` environment variable is set
- Check browser console for API errors
- Ensure backend is running and accessible

## License

This project is proprietary and confidential.

## Support

For issues or questions, please contact the development team.

