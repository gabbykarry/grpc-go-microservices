package server

import (
	"context"
	"log"

	"product-service/models"
	pb "product-service/shared/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProductServer struct {
	pb.UnimplementedProductServiceServer
	repo *models.ProductRepository
}

func NewProductServer(repo *models.ProductRepository) *ProductServer {
	return &ProductServer{
		repo: repo,
	}
}

func (s *ProductServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       int(req.Stock),
		Category:    req.Category,
	}

	if err := s.repo.Create(ctx, product); err != nil {
		log.Printf("Error creating product: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create product")
	}

	return &pb.Product{
		Id:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       int32(product.Stock),
		Category:    product.Category,
	}, nil
}

func (s *ProductServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	product, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		log.Printf("Error finding product: %v", err)
		return nil, status.Errorf(codes.NotFound, "product not found")
	}

	return &pb.Product{
		Id:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       int32(product.Stock),
		Category:    product.Category,
	}, nil
}

func (s *ProductServer) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	page := int(req.Page)
	if page == 0 {
		page = 1
	}
	limit := int(req.Limit)
	if limit == 0 {
		limit = 10
	}

	products, total, err := s.repo.List(ctx, page, limit, req.Category)
	if err != nil {
		log.Printf("Error listing products: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to list products")
	}

	var pbProducts []*pb.Product
	for _, product := range products {
		pbProducts = append(pbProducts, &pb.Product{
			Id:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Stock:       int32(product.Stock),
			Category:    product.Category,
		})
	}

	return &pb.ListProductsResponse{
		Products: pbProducts,
		Total:    int32(total),
		Page:     int32(page),
		Limit:    int32(limit),
	}, nil
}

func (s *ProductServer) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.Product, error) {
	product := &models.Product{
		ID:          req.Id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       int(req.Stock),
		Category:    req.Category,
	}

	if err := s.repo.Update(ctx, product); err != nil {
		log.Printf("Error updating product: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to update product")
	}

	// Fetch updated product to get timestamps
	updatedProduct, err := s.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch updated product")
	}

	return &pb.Product{
		Id:          updatedProduct.ID,
		Name:        updatedProduct.Name,
		Description: updatedProduct.Description,
		Price:       updatedProduct.Price,
		Stock:       int32(updatedProduct.Stock),
		Category:    updatedProduct.Category,
	}, nil
}

func (s *ProductServer) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.EmptyResponse, error) {
	if err := s.repo.Delete(ctx, req.Id); err != nil {
		log.Printf("Error deleting product: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to delete product")
	}
	return &pb.EmptyResponse{}, nil
}
