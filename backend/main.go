package main

import (
	"log"
	"os"
	"path/filepath"

	"appdirect-workshop/firestore"
	"appdirect-workshop/handlers"
	"appdirect-workshop/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file from project root (one level up from backend/)
	envPath := filepath.Join("..", ".env")
	if _, err := os.Stat(envPath); err == nil {
		if err := godotenv.Load(envPath); err != nil {
			log.Printf("Warning: Could not load .env file from %s: %v", envPath, err)
		} else {
			log.Printf("Loaded .env file from %s", envPath)
		}
	} else {
		// Try current directory
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: Could not load .env file: %v", err)
		} else {
			log.Printf("Loaded .env file from current directory")
		}
	}
	
	// Log admin password status (for debugging - remove in production)
	adminPass := os.Getenv("ADMIN_PASSWORD")
	if adminPass == "" {
		log.Printf("Warning: ADMIN_PASSWORD not set, using default 'admin123'")
	} else {
		log.Printf("Admin password loaded from environment")
	}

	// Load environment variables
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	corsOrigin := os.Getenv("CORS_ORIGIN")
	if corsOrigin == "" {
		corsOrigin = "http://localhost:5173"
	}

	// Initialize Firestore client
	fsClient, err := firestore.NewClient()
	if err != nil {
		log.Fatalf("Failed to initialize Firestore client: %v", err)
	}
	defer fsClient.Close()

	// Initialize handlers
	attendeeHandler := handlers.NewAttendeeHandler(fsClient)
	speakerHandler := handlers.NewSpeakerHandler(fsClient)
	sessionHandler := handlers.NewSessionHandler(fsClient)
	adminHandler := handlers.NewAdminHandler()

	// Setup Gin router
	r := gin.Default()

	// CORS middleware
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{corsOrigin}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.AllowCredentials = true
	r.Use(cors.New(config))

	// Public routes
	api := r.Group("/api")
	{
		// Attendees
		api.GET("/attendees/count", attendeeHandler.GetCount)
		api.POST("/attendees", attendeeHandler.Create)

		// Speakers
		api.GET("/speakers", speakerHandler.GetAll)

		// Sessions
		api.GET("/sessions", sessionHandler.GetAll)

		// Admin
		api.POST("/admin/login", adminHandler.Login)
	}

	// Protected admin routes
	admin := api.Group("/admin")
	admin.Use(middleware.AdminAuth())
	{
		// Attendees (admin only)
		admin.GET("/attendees", attendeeHandler.GetAll)
		admin.GET("/attendees/designation-breakdown", attendeeHandler.GetByDesignation)

		// Speakers (admin only)
		admin.POST("/speakers", speakerHandler.Create)
		admin.PUT("/speakers/:id", speakerHandler.Update)
		admin.DELETE("/speakers/:id", speakerHandler.Delete)

		// Sessions (admin only)
		admin.POST("/sessions", sessionHandler.Create)
		admin.PUT("/sessions/:id", sessionHandler.Update)
		admin.DELETE("/sessions/:id", sessionHandler.Delete)
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

