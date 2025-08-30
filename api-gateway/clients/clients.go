package clients

import (
	"log"
	"os"

	pb "api-gateway/api-gateway/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ServiceClients struct {
	ProductClient pb.ProductServiceClient
	OrderClient   pb.OrderServiceClient
	UserClient    pb.UserServiceClient
}

func NewServiceClients() (*ServiceClients, error) {
	// Product Service Connection
	productConn, err := grpc.Dial(
		os.Getenv("PRODUCT_SERVICE_HOST"),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	// Order Service Connection
	orderConn, err := grpc.Dial(
		os.Getenv("ORDER_SERVICE_HOST"),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	// User Service Connection
	userConn, err := grpc.Dial(
		os.Getenv("USER_SERVICE_HOST"),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	log.Println("Successfully connected to all gRPC services")

	return &ServiceClients{
		ProductClient: pb.NewProductServiceClient(productConn),
		OrderClient:   pb.NewOrderServiceClient(orderConn),
		UserClient:    pb.NewUserServiceClient(userConn),
	}, nil
}
