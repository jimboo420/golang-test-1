package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"gym-api/db"
	"gym-api/middleware"
	"gym-api/routes"
)

func main() {
	// Initialize database
	err := db.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.CloseDB()

	// Run migrations
	err = db.RunMigrations()
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Setup routes
	mux := routes.SetupRoutes()

	// Configure rate limiting from environment variables
	rps := getEnvInt("RATE_LIMIT_RPS", 10)     // requests per second
	burst := getEnvInt("RATE_LIMIT_BURST", 20) // burst size

	// Create per-IP rate limiter
	rateLimiter := middleware.NewPerIPRateLimiter(rps, burst)

	// Apply rate limiting middleware
	handler := rateLimiter.Middleware(mux)

	// Start server
	log.Println("Starting Gym API server on :8080")
	log.Println("Rate limiting: ", rps, "requests/second, burst:", burst)
	log.Println("Available endpoints:")
	log.Println("  GET    /api/members      - Get all members")
	log.Println("  GET    /api/members/{id} - Get member by ID")
	log.Println("  POST   /api/members      - Create new member")
	log.Println("  PUT    /api/members/{id} - Update member")
	log.Println("  DELETE /api/members/{id} - Delete member")

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}
