# Backend Setup Instructions

## Option 1: Install Go (Recommended for Development)

1. **Download and Install Go:**
   - Visit: https://go.dev/dl/
   - Download Go for Windows
   - Install it (default location: `C:\Program Files\Go`)
   - Add Go to your PATH if not done automatically

2. **Verify Installation:**
   ```bash
   go version
   ```

3. **Install Backend Dependencies:**
   ```bash
   cd backend
   go mod download
   ```

4. **Get Firebase Service Account:**
   - Go to Firebase Console: https://console.firebase.google.com/
   - Select your project
   - Go to Project Settings → Service Accounts
   - Click "Generate New Private Key"
   - Save the JSON file as `firebase-service-account.json` in the project root

5. **Start Backend:**
   ```bash
   cd backend
   go run main.go
   ```

## Option 2: Use Docker (Requires Firebase File)

If you have the Firebase service account file:

```bash
cd backend
docker build -t workshop-backend .
docker run -p 8080:8080 --env-file ../.env -v $(pwd)/../firebase-service-account.json:/app/firebase-service-account.json workshop-backend
```

## Current Status

- ✅ Frontend: Running on http://localhost:5173
- ❌ Backend: Needs Firebase service account file
- ❌ Go: Not installed (needed for local development)

