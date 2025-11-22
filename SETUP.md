# Quick Setup Guide

## Environment Variables

Create a `.env` file in the project root with the following variables:

```bash
# Backend Environment Variables
FIREBASE_SERVICE_ACCOUNT_PATH=./firebase-service-account.json
FIRESTORE_SUBCOLLECTION_ID=workshop-2024
ADMIN_PASSWORD=change-me-in-production
PORT=8080
CORS_ORIGIN=http://localhost:5173
```

Create `frontend/.env`:

```bash
# Frontend Environment Variables (Vite uses VITE_ prefix)
VITE_API_BASE_URL=http://localhost:8080/api
```

## Firebase Service Account

1. Download your Firebase service account JSON from Firebase Console
2. Save it as `firebase-service-account.json` in the project root
3. **DO NOT commit this file** (already in `.gitignore`)

## Quick Start

### Option 1: Local Development

**Terminal 1 - Backend:**
```bash
cd backend
go mod download
go run main.go
```

**Terminal 2 - Frontend:**
```bash
cd frontend
npm install
npm run dev
```

### Option 2: Docker

```bash
docker-compose up --build
```

## First Time Setup Checklist

- [ ] Firebase project created
- [ ] Firestore enabled
- [ ] Service account JSON downloaded and placed in project root
- [ ] `.env` file created with all variables
- [ ] `frontend/.env` file created
- [ ] Backend dependencies installed (`go mod download`)
- [ ] Frontend dependencies installed (`npm install` in frontend/)
- [ ] Backend running on port 8080
- [ ] Frontend running on port 5173
- [ ] Admin password set and remembered

## Testing the Setup

1. Open `http://localhost:5173` in your browser
2. You should see the Hero section
3. Try registering an attendee
4. Click "Admin Login" in footer and test admin access

