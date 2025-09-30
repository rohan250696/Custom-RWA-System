package grpc

// NOTE: This file requires protobuf code generation
// Run: make proto (after installing protoc)
// Temporarily commented out for initial setup

/*
import (
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/rohanranjan/custom-rwa-system/adapters"
	"github.com/rohanranjan/custom-rwa-system/config"
	pb "github.com/rohanranjan/custom-rwa-system/proto/blockchain"
)
*/

import (
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/rohanranjan/custom-rwa-system/adapters"
	"github.com/rohanranjan/custom-rwa-system/config"
)

// Server represents the gRPC server
type Server struct {
	grpcServer         *grpc.Server
	blockchainSrv      *BlockchainServer
	multiChainCoord    *MultiChainCoordinator
	config             *config.Config
}

// NewServer creates a new gRPC server with multi-chain support
func NewServer(cfg *config.Config, adapterFactory adapters.AdapterFactory) *Server {
	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(10 * 1024 * 1024), // 10MB
		grpc.MaxSendMsgSize(10 * 1024 * 1024), // 10MB
	)

	// Create service servers
	blockchainSrv := NewBlockchainServer(adapterFactory)
	multiChainCoord := NewMultiChainCoordinator(adapterFactory)

	// Register services (uncomment after running: make proto)
	// pb.RegisterBlockchainServiceServer(grpcServer, blockchainSrv)
	
	_ = blockchainSrv    // Prevent unused variable error
	_ = multiChainCoord  // Prevent unused variable error

	// Register reflection service (for debugging with grpcurl)
	reflection.Register(grpcServer)

	return &Server{
		grpcServer:      grpcServer,
		blockchainSrv:   blockchainSrv,
		multiChainCoord: multiChainCoord,
		config:          cfg,
	}
}

// Start starts the gRPC server
func (s *Server) Start(port string) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	log.Printf("gRPC server listening on :%s", port)

	return s.grpcServer.Serve(lis)
}

// Stop stops the gRPC server gracefully
func (s *Server) Stop() {
	log.Println("Stopping gRPC server...")
	s.grpcServer.GracefulStop()
}

// GetServer returns the underlying gRPC server
func (s *Server) GetServer() *grpc.Server {
	return s.grpcServer
}
