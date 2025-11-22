# Backend - Golang REST API

## Setup

1. Install dependencies:
   ```bash
   go mod download
   ```

   This will automatically generate `go.sum` file.

2. Set environment variables (see main README)

3. Run:
   ```bash
   go run main.go
   ```

## Dependencies

- `github.com/gin-gonic/gin` - Web framework
- `github.com/gin-contrib/cors` - CORS middleware
- `firebase.google.com/go/v4` - Firebase Admin SDK
- `google.golang.org/api` - Google API client

