package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go_test_task/internal/app/product/usecases/activate_product"
	productv1 "go_test_task/proto/product/v1"
)

// ActivateProduct handles the ActivateProduct gRPC method
func (h *Handler) ActivateProduct(ctx context.Context, req *productv1.ActivateProductRequest) (*productv1.ActivateProductReply, error) {
	// Validate request
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Map proto request to use case request
	ucReq := activate_product.Request{
		ProductID: req.GetProductId(),
	}

	// Execute use case
	err := h.commands.ActivateProduct.Execute(ctx, ucReq)
	if err != nil {
		return nil, mapDomainError(err)
	}

	// Return empty response on success
	return &productv1.ActivateProductReply{}, nil
}

// DeactivateProduct handles the DeactivateProduct gRPC method
func (h *Handler) DeactivateProduct(ctx context.Context, req *productv1.DeactivateProductRequest) (*productv1.DeactivateProductReply, error) {
	// Validate request
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Map proto request to use case request
	ucReq := activate_product.DeactivateRequest{
		ProductID: req.GetProductId(),
	}

	// Execute use case
	err := h.commands.DeactivateProduct.Execute(ctx, ucReq)
	if err != nil {
		return nil, mapDomainError(err)
	}

	// Return empty response on success
	return &productv1.DeactivateProductReply{}, nil
}
