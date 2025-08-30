package main

import (
	"context"
	"log"
	"net"

	"product-service/database"
	"product-service/models"
	"product-service/server"
	pb "product-service/shared/proto"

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
	repo := models.NewProductRepository(db)
	ctx := context.Background()
	if err := repo.AutoMigrate(ctx); err != nil {
		log.Fatalf("Failed to migrate tables: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()
	productServer := server.NewProductServer(repo)
	pb.RegisterProductServiceServer(grpcServer, productServer)

	// Start server
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Printf("Product Service starting on port 50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
