package server

import (
	"context"
	"log"
	"time"

	"order-service/models"
	pb "order-service/shared/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderServer struct {
	pb.UnimplementedOrderServiceServer
	repo *models.OrderRepository
}

func NewOrderServer(repo *models.OrderRepository) *OrderServer {
	return &OrderServer{repo: repo}
}

func (s *OrderServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
	var items []models.OrderItem
	for _, item := range req.Items {
		items = append(items, models.OrderItem{
			ProductID: item.ProductId,
			Quantity:  int(item.Quantity),
			Price:     item.Price,
		})
	}

	order := &models.Order{
		UserID:      req.UserId,
		Items:       items,
		TotalAmount: calculateTotal(items),
		Status:      models.StatusPending,
	}

	if err := s.repo.Create(ctx, order); err != nil {
		log.Printf("Error creating order: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create order")
	}

	return convertToPBOrder(order), nil
}

func (s *OrderServer) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	order, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		log.Printf("Error finding order: %v", err)
		return nil, status.Errorf(codes.NotFound, "order not found")
	}

	return convertToPBOrder(order), nil
}

func (s *OrderServer) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	page := int(req.Page)
	if page == 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit == 0 {
		limit = 10
	}

	orders, total, err := s.repo.ListByUser(ctx, req.UserId, page, limit)
	if err != nil {
		log.Printf("Error listing orders: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to list orders")
	}

	var pbOrders []*pb.Order
	for _, order := range orders {
		pbOrders = append(pbOrders, convertToPBOrder(order))
	}

	return &pb.ListOrdersResponse{
		Orders: pbOrders,
		Total:  int32(total),
		Page:   int32(page),
		Limit:  int32(limit),
	}, nil
}

func (s *OrderServer) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.Order, error) {
	statusMap := map[string]models.OrderStatus{
		"pending":   models.StatusPending,
		"paid":      models.StatusPaid,
		"shipped":   models.StatusShipped,
		"delivered": models.StatusDelivered,
		"cancelled": models.StatusCancelled,
	}

	orderStatus, ok := statusMap[req.Status]
	if !ok {
		return nil, status.Errorf(codes.InvalidArgument, "invalid status")
	}

	if err := s.repo.UpdateStatus(ctx, req.Id, orderStatus); err != nil {
		log.Printf("Error updating order status: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to update order status")
	}

	order, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch updated order")
	}

	return convertToPBOrder(order), nil
}

func calculateTotal(items []models.OrderItem) float64 {
	var total float64
	for _, item := range items {
		total += item.Price * float64(item.Quantity)
	}
	return total
}

func convertToPBOrder(order *models.Order) *pb.Order {
	var pbItems []*pb.OrderItem
	for _, item := range order.Items {
		pbItems = append(pbItems, &pb.OrderItem{
			ProductId: item.ProductID,
			Quantity:  int32(item.Quantity),
			Price:     item.Price,
		})
	}

	return &pb.Order{
		Id:          order.ID,
		UserId:      order.UserID,
		Items:       pbItems,
		TotalAmount: order.TotalAmount,
		Status:      string(order.Status),
		CreatedAt:   order.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   order.UpdatedAt.Format(time.RFC3339),
	}
}
