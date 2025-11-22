@echo off
echo 🐳 Building Docker Images for AppDirect Workshop
echo ==================================================

REM Check if Docker is running
docker ps >nul 2>&1
if errorlevel 1 (
    echo ❌ Docker is not running. Please start Docker Desktop first.
    exit /b 1
)

echo.
echo 📦 Building Frontend Image...
cd frontend
docker build -t appdirect-workshop-frontend:latest .
if errorlevel 1 (
    echo ❌ Frontend image build failed
    exit /b 1
)
echo ✅ Frontend image built successfully
cd ..

echo.
echo 📦 Building Backend Image (Golang)...
cd backend
docker build -t appdirect-workshop-backend:latest .
if errorlevel 1 (
    echo ❌ Backend image build failed
    exit /b 1
)
echo ✅ Backend image built successfully
cd ..

echo.
echo 📦 Building Mock Backend Image (Node.js)...
cd backend-mock
docker build -t appdirect-workshop-backend-mock:latest .
if errorlevel 1 (
    echo ❌ Mock Backend image build failed
    exit /b 1
)
echo ✅ Mock Backend image built successfully
cd ..

echo.
echo ==================================================
echo ✅ All Docker images built successfully!
echo.
echo Available images:
docker images | findstr appdirect-workshop
echo.
echo To run with docker-compose:
echo   docker-compose up -d
echo.
echo Or run individually:
echo   docker run -p 8080:8080 --env-file .env appdirect-workshop-backend
echo   docker run -p 80:80 appdirect-workshop-frontend

