package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go_test_task/internal/app/product/usecases/update_product"
	productv1 "go_test_task/proto/product/v1"
)

// UpdateProduct handles the UpdateProduct gRPC method
func (h *Handler) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductReply, error) {
	// Validate request
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Check that at least one field is being updated
	if req.Name == nil && req.Description == nil && req.Category == nil {
		return nil, status.Error(codes.InvalidArgument, "at least one field must be provided for update")
	}

	// Map proto request to use case request
	ucReq := update_product.Request{
		ProductID:   req.GetProductId(),
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
	}

	// Execute use case
	err := h.commands.UpdateProduct.Execute(ctx, ucReq)
	if err != nil {
		return nil, mapDomainError(err)
	}

	// Return empty response on success
	return &productv1.UpdateProductReply{}, nil
}
