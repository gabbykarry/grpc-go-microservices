package main

import (
	"context"
	"log"
	"net"

	"user-service/database"
	"user-service/models"
	"user-service/server"
	pb "user-service/shared/proto"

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
	repo := models.NewUserRepository(db)
	ctx := context.Background()
	if err := repo.AutoMigrate(ctx); err != nil {
		log.Fatalf("Failed to migrate tables: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()
	userServer := server.NewUserServer(repo)
	pb.RegisterUserServiceServer(grpcServer, userServer)

	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Printf("User Service starting on port 50053")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
