package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go_test_task/internal/app/product/usecases/create_product"
	productv1 "go_test_task/proto/product/v1"
)

// CreateProduct handles the CreateProduct gRPC method
func (h *Handler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductReply, error) {
	// Validate request
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetCategory() == "" {
		return nil, status.Error(codes.InvalidArgument, "category is required")
	}
	if req.GetBasePriceNumerator() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "base_price_numerator must be positive")
	}
	if req.GetBasePriceDenominator() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "base_price_denominator must be positive")
	}

	// Map proto request to use case request
	ucReq := create_product.Request{
		Name:                 req.GetName(),
		Description:          req.GetDescription(),
		Category:             req.GetCategory(),
		BasePriceNumerator:   req.GetBasePriceNumerator(),
		BasePriceDenominator: req.GetBasePriceDenominator(),
	}

	// Execute use case
	productID, err := h.commands.CreateProduct.Execute(ctx, ucReq)
	if err != nil {
		return nil, mapDomainError(err)
	}

	// Map result to proto response
	return &productv1.CreateProductReply{
		ProductId: productID,
	}, nil
}
