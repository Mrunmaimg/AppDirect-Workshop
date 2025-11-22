# Building Docker Images

## Prerequisites

1. **Docker Desktop** must be installed and running
2. **Firebase service account file** (for production backend) - `firebase-service-account.json` in project root

## Quick Build

### Windows
```bash
build-docker.bat
```

### Linux/Mac
```bash
chmod +x build-docker.sh
./build-docker.sh
```

## Manual Build

### 1. Build Frontend Image
```bash
cd frontend
docker build -t appdirect-workshop-frontend:latest .
```

### 2. Build Backend Image (Golang - Production)
```bash
cd backend
docker build -t appdirect-workshop-backend:latest .
```

### 3. Build Mock Backend Image (Node.js - Development)
```bash
cd backend-mock
docker build -t appdirect-workshop-backend-mock:latest .
```

## Verify Images

```bash
docker images | grep appdirect-workshop
```

You should see:
- `appdirect-workshop-frontend:latest`
- `appdirect-workshop-backend:latest`
- `appdirect-workshop-backend-mock:latest`

## Running the Images

### Option 1: Using Docker Compose (Recommended)

```bash
# Make sure .env file exists with all variables
docker-compose up -d
```

This will start:
- Frontend on http://localhost:80
- Backend on http://localhost:8080

### Option 2: Run Individual Containers

**Backend (Production - requires Firebase file):**
```bash
docker run -d \
  -p 8080:8080 \
  --env-file .env \
  -v $(pwd)/firebase-service-account.json:/app/firebase-service-account.json:ro \
  --name workshop-backend \
  appdirect-workshop-backend:latest
```

**Backend (Mock - no Firebase needed):**
```bash
docker run -d \
  -p 8080:8080 \
  -e ADMIN_PASSWORD=admin123 \
  --name workshop-backend-mock \
  appdirect-workshop-backend-mock:latest
```

**Frontend:**
```bash
docker run -d \
  -p 80:80 \
  --name workshop-frontend \
  appdirect-workshop-frontend:latest
```

## Environment Variables

For the backend, you need a `.env` file with:
```bash
FIREBASE_SERVICE_ACCOUNT_PATH=/app/firebase-service-account.json
FIRESTORE_SUBCOLLECTION_ID=workshop-2024
ADMIN_PASSWORD=admin123
PORT=8080
CORS_ORIGIN=http://localhost
```

## Troubleshooting

### Docker Desktop Not Running
- Start Docker Desktop application
- Wait for it to fully start (whale icon in system tray)
- Verify with: `docker ps`

### Build Fails
- Check Docker Desktop is running
- Ensure you have enough disk space
- Try: `docker system prune` to clean up

### Port Already in Use
- Stop existing containers: `docker stop <container-name>`
- Or change ports in docker-compose.yml

### Firebase File Missing
- Use the mock backend for development
- Or get Firebase service account from Firebase Console

## Image Sizes

Expected sizes:
- Frontend: ~50-100 MB
- Backend (Golang): ~20-30 MB
- Backend Mock (Node.js): ~150-200 MB

