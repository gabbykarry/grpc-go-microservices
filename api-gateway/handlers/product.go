package handlers

import (
	"net/http"
	"strconv"

	pb "api-gateway/api-gateway/proto"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProductHandler struct {
	ProductClient pb.ProductServiceClient
	Log           *zap.Logger
}

func NewProductHandler(productClient pb.ProductServiceClient, log *zap.Logger) *ProductHandler {
	return &ProductHandler{ProductClient: productClient, Log: log}
}

func (h *ProductHandler) CreateProduct(c echo.Context) error {
	var req struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		Stock       int32   `json:"stock"`
		Category    string  `json:"category"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	grpcReq := &pb.CreateProductRequest{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
	}

	product, err := h.ProductClient.CreateProduct(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) GetProduct(c echo.Context) error {
	id := c.Param("id")

	grpcReq := &pb.GetProductRequest{Id: id}
	product, err := h.ProductClient.GetProduct(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) ListProducts(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page == 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 10
	}

	category := c.QueryParam("category")

	grpcReq := &pb.ListProductsRequest{
		Page:     int32(page),
		Limit:    int32(limit),
		Category: category,
	}

	response, err := h.ProductClient.ListProducts(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, response)
}

func (h *ProductHandler) UpdateProduct(c echo.Context) error {
	id := c.Param("id")

	var req struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		Stock       int32   `json:"stock"`
		Category    string  `json:"category"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	grpcReq := &pb.UpdateProductRequest{
		Id:          id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
	}

	product, err := h.ProductClient.UpdateProduct(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) DeleteProduct(c echo.Context) error {
	id := c.Param("id")

	grpcReq := &pb.DeleteProductRequest{Id: id}
	_, err := h.ProductClient.DeleteProduct(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.NoContent(http.StatusNoContent)
}

func handleGRPCError(c echo.Context, err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
	}

	switch st.Code() {
	case codes.NotFound:
		return c.JSON(http.StatusNotFound, map[string]string{"error": st.Message()})
	case codes.InvalidArgument:
		return c.JSON(http.StatusBadRequest, map[string]string{"error": st.Message()})
	case codes.Unauthenticated:
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": st.Message()})
	case codes.PermissionDenied:
		return c.JSON(http.StatusForbidden, map[string]string{"error": st.Message()})
	default:
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
	}
}
