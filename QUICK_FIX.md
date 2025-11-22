# Quick Fix for Admin Password Issue

## Current Password
Your admin password is: **admin123**

## The Problem
Go doesn't automatically load `.env` files. I've updated the code to fix this, but you need to restart the backend.

## Solution

### If Backend is Running:
1. Stop the backend (Ctrl+C if running in terminal)
2. Restart it - the new code will now read the `.env` file

### If Backend is NOT Running:

**Option 1: Install Go (Best for Development)**
1. Download Go: https://go.dev/dl/
2. Install it
3. Then run:
   ```bash
   cd backend
   go mod download
   go run main.go
   ```

**Option 2: Use Docker**
```bash
# Make sure Docker Desktop is running
cd backend
docker build -t workshop-backend .
docker run -p 8080:8080 --env-file ../.env -v $(pwd)/../firebase-service-account.json:/app/firebase-service-account.json workshop-backend
```

## Test the Login
1. Open http://localhost:5173
2. Click "Admin Login" in footer
3. Enter password: **admin123**
4. Should work now!

## If Still Not Working
The backend might be using a different password. Check what password the backend is expecting by looking at the backend logs when it starts.

