package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/rohanranjan/custom-rwa-system/adapters"
	"github.com/rohanranjan/custom-rwa-system/config"
	"github.com/rohanranjan/custom-rwa-system/grpc"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize blockchain adapter factory
	adapterFactory := adapters.NewAdapterFactory(cfg)

	// Create gRPC server
	server := grpc.NewServer(cfg, adapterFactory)

	// Start server in goroutine
	go func() {
		if err := server.Start("50051"); err != nil {
			log.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	log.Println("✅ gRPC Server started on port 50051")
	log.Println("   - Blockchain Service: blockchain.BlockchainService")
	log.Println("   - Reflection enabled for debugging")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gRPC server...")
	server.Stop()
	log.Println("Server stopped")
}
