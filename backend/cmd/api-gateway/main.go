package main

import (
	"fmt"
	"log"

	"github.com/rohanranjan/custom-rwa-system/adapters"
	"github.com/rohanranjan/custom-rwa-system/api-gateway/handlers"
	"github.com/rohanranjan/custom-rwa-system/api-gateway/router"
	"github.com/rohanranjan/custom-rwa-system/config"
	"github.com/rohanranjan/custom-rwa-system/core"
	"github.com/rohanranjan/custom-rwa-system/database"
	"github.com/rohanranjan/custom-rwa-system/events"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.NewPostgresDB(cfg.Database.GetDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize MongoDB (for metadata storage)
	mongoDB, err := database.NewMongoDB(cfg.MongoDB.URI, cfg.MongoDB.Database)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoDB.Close()

	// Initialize Redis (for caching)
	redisClient, err := database.NewRedisClient(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize blockchain adapter factory
	adapterFactory := adapters.NewAdapterFactory(cfg)

	// Initialize event processor
	eventProcessor := events.NewEventProcessor(db)

	// Initialize core services
	assetManager := core.NewAssetManager(db)
	transactionOrchestrator := core.NewTransactionOrchestrator(adapterFactory, db, eventProcessor)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db, cfg.JWT.Secret, cfg.JWT.Expiry)
	assetHandler := handlers.NewAssetHandler(assetManager)
	transactionHandler := handlers.NewTransactionHandler(transactionOrchestrator)

	// Setup router
	r := router.SetupRouter(cfg, authHandler, assetHandler, transactionHandler)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Starting RWA System API Gateway on %s", addr)
	log.Printf("Environment: %s", cfg.Server.Environment)
	
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
