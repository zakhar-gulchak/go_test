package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	productv1 "go_test_task/proto/product/v1"
)

// GetProduct handles the GetProduct gRPC method
func (h *Handler) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductReply, error) {
	// Validate request
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Execute query
	productDTO, err := h.queries.GetProduct.Execute(ctx, req.GetProductId())
	if err != nil {
		return nil, mapDomainError(err)
	}

	// Map DTO to proto response
	productView, err := mapProductDTOToView(productDTO)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to map product: %v", err)
	}

	return &productv1.GetProductReply{
		Product: productView,
	}, nil
}
