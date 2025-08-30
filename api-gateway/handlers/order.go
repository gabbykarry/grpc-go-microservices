package handlers

import (
	pb "api-gateway/api-gateway/proto"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type OrderHandler struct {
	OrderClient pb.OrderServiceClient
	Log         *zap.Logger
}

func NewOrderHandler(orderClient pb.OrderServiceClient, log *zap.Logger) *OrderHandler {
	return &OrderHandler{OrderClient: orderClient, Log: log}
}

func (h *OrderHandler) CreateOrder(c echo.Context) error {
	var req struct {
		UserID string          `json:"user_id"`
		Items  []*pb.OrderItem `json:"items"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	grpcReq := &pb.CreateOrderRequest{
		UserId: req.UserID,
		Items:  req.Items,
	}

	order, err := h.OrderClient.CreateOrder(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) GetOrder(c echo.Context) error {
	id := c.Param("id")

	grpcReq := &pb.GetOrderRequest{Id: id}
	order, err := h.OrderClient.GetOrder(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) ListOrders(c echo.Context) error {
	userID := c.QueryParam("user_id")
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page == 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 10
	}

	grpcReq := &pb.ListOrdersRequest{
		UserId: userID,
		Page:   int32(page),
		Limit:  int32(limit),
	}

	response, err := h.OrderClient.ListOrders(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, response)
}

func (h *OrderHandler) UpdateOrderStatus(c echo.Context) error {
	id := c.Param("id")

	var req struct {
		Status string `json:"status"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	grpcReq := &pb.UpdateOrderStatusRequest{
		Id:     id,
		Status: req.Status,
	}

	order, err := h.OrderClient.UpdateOrderStatus(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, order)
}
