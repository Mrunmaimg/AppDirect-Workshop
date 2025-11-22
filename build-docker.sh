#!/bin/bash

echo "🐳 Building Docker Images for AppDirect Workshop"
echo "=================================================="

# Check if Docker is running
if ! docker ps > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker Desktop first."
    exit 1
fi

echo ""
echo "📦 Building Frontend Image..."
cd frontend
docker build -t appdirect-workshop-frontend:latest .
if [ $? -eq 0 ]; then
    echo "✅ Frontend image built successfully"
else
    echo "❌ Frontend image build failed"
    exit 1
fi

cd ..

echo ""
echo "📦 Building Backend Image (Golang)..."
cd backend
docker build -t appdirect-workshop-backend:latest .
if [ $? -eq 0 ]; then
    echo "✅ Backend image built successfully"
else
    echo "❌ Backend image build failed"
    exit 1
fi

cd ..

echo ""
echo "📦 Building Mock Backend Image (Node.js)..."
cd backend-mock
docker build -t appdirect-workshop-backend-mock:latest .
if [ $? -eq 0 ]; then
    echo "✅ Mock Backend image built successfully"
else
    echo "❌ Mock Backend image build failed"
    exit 1
fi

cd ..

echo ""
echo "=================================================="
echo "✅ All Docker images built successfully!"
echo ""
echo "Available images:"
docker images | grep appdirect-workshop
echo ""
echo "To run with docker-compose:"
echo "  docker-compose up -d"
echo ""
echo "Or run individually:"
echo "  docker run -p 8080:8080 --env-file .env appdirect-workshop-backend"
echo "  docker run -p 80:80 appdirect-workshop-frontend"

