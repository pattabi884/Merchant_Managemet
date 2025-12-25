package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	myhttp "paywize-backend/internal/adapters/incoming/http"
	"paywize-backend/internal/adapters/outgoing/keycloak"
	"paywize-backend/internal/adapters/outgoing/postgres"
	"paywize-backend/internal/core/services"
)

func main() {
	// 1. Load Environment Variables
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: No .env file found")
	}

	// 2. Connect to Database (Postgres)
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		// Default for local development
		dbURL = "postgres://postgres:pattabi@localhost:5432/paywize?sslmode=disable"
	}

	dbPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbPool.Close()
	fmt.Println("Connected to Postgres successfully!")

	// 3. Initialize Adapters (The Tools)
	repo := postgres.NewPostgresRepository(dbPool)
	kcClient := keycloak.NewKeycloakClient()

	// 4. Initialize Services (The Brains)
	// NOTICE: We inject the repo and kcClient here!
	adminService := services.NewAdminService(repo, kcClient)
	onboardingService := services.NewOnboardingService(repo) // NEW

	// 5. Initialize Handlers (The Waiters)
	adminHandler := myhttp.NewAdminHandler(adminService)
	onboardingHandler := myhttp.NewOnboardingHandler(onboardingService) 
	// 6. Setup Router (The Map)
	router := myhttp.NewRouter(adminHandler, onboardingHandler)

	// 7. Start the Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Server starting on port %s...\n", port)

	err = http.ListenAndServe(":"+port, router)
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
