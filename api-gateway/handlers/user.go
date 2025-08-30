package handlers

import (
	"net/http"
	"strconv"

	pb "api-gateway/api-gateway/proto"
	"api-gateway/errors"
	"api-gateway/middleware"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type UserHandler struct {
	UserClient pb.UserServiceClient
	Log        *zap.Logger
}

func NewUserHandler(userClient pb.UserServiceClient, log *zap.Logger) *UserHandler {
	return &UserHandler{UserClient: userClient, Log: log}
}

func (h *UserHandler) CreateUser(c echo.Context) error {
	var req struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	grpcReq := &pb.CreateUserRequest{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	user, err := h.UserClient.CreateUser(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetUser(c echo.Context) error {
	id := c.Param("id")

	grpcReq := &pb.GetUserRequest{Id: id}
	user, err := h.UserClient.GetUser(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, user)
}

func (h *UserHandler) Authenticate(c echo.Context) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	grpcReq := &pb.AuthenticateRequest{
		Email:    req.Email,
		Password: req.Password,
	}

	response, err := h.UserClient.Authenticate(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	// Generate JWT token with user info
	token, err := middleware.GenerateJWT(response.User.Id, response.User.Email)
	if err != nil {
		h.Log.Error("Failed to generate JWT", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, errors.NewAPIError(
			http.StatusInternalServerError, "Failed to generate token", ""))
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user":  response.User,
		"token": token,
	})
}

func (h *UserHandler) ListUsers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page == 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 10
	}

	grpcReq := &pb.ListUsersRequest{
		Page:  int32(page),
		Limit: int32(limit),
	}

	response, err := h.UserClient.ListUsers(c.Request().Context(), grpcReq)
	if err != nil {
		h.Log.Error("gRPC error", zap.Error(err))
		return handleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, response)
}
