package main

import (
	"context"
	"log"
	"net"

	"order-service/database"
	"order-service/models"
	"order-service/server"
	pb "order-service/shared/proto"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	godotenv.Load()

	// Initialize database with GORM
	db, err := database.NewGORM()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate tables
	repo := models.NewOrderRepository(db)
	ctx := context.Background()
	if err := repo.AutoMigrate(ctx); err != nil {
		log.Fatalf("Failed to migrate tables: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()
	orderServer := server.NewOrderServer(repo)
	pb.RegisterOrderServiceServer(grpcServer, orderServer)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Printf("Order Service starting on port 50052")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
