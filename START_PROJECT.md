# How to Start the Project

## Current Status
- ✅ Frontend: Running on http://localhost:5173
- ❌ Backend: Needs Firebase service account file

## Quick Start (If you have Firebase file)

### Option 1: Using Docker (Recommended since Go is not installed)

1. **Make sure Docker Desktop is running**

2. **Place your Firebase service account JSON file** in the project root as `firebase-service-account.json`

3. **Start the backend:**
   ```bash
   cd backend
   docker build -t workshop-backend .
   docker run -p 8080:8080 --env-file ../.env -v $(pwd)/../firebase-service-account.json:/app/firebase-service-account.json workshop-backend
   ```

### Option 2: Install Go and Run Locally

1. **Install Go:**
   - Download from: https://go.dev/dl/
   - Install it
   - Verify: `go version`

2. **Get Firebase service account:**
   - Go to Firebase Console
   - Project Settings → Service Accounts
   - Generate new private key
   - Save as `firebase-service-account.json` in project root

3. **Start backend:**
   ```bash
   cd backend
   go mod download
   go run main.go
   ```

## Get Firebase Service Account File

1. Go to https://console.firebase.google.com/
2. Select your project (or create one)
3. Go to **Project Settings** (gear icon)
4. Click **Service Accounts** tab
5. Click **Generate New Private Key**
6. Save the JSON file as `firebase-service-account.json` in the project root

## Verify Everything is Running

- Frontend: http://localhost:5173 ✅
- Backend: http://localhost:8080/api/attendees/count (should return `{"count":0}`)

## Admin Login
- Password: `admin123` (as set in `.env` file)

