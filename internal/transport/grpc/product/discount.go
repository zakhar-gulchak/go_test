package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go_test_task/internal/app/product/usecases/apply_discount"
	"go_test_task/internal/app/product/usecases/remove_discount"
	productv1 "go_test_task/proto/product/v1"
)

// ApplyDiscount handles the ApplyDiscount gRPC method
func (h *Handler) ApplyDiscount(ctx context.Context, req *productv1.ApplyDiscountRequest) (*productv1.ApplyDiscountReply, error) {
	// Validate request
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if req.GetDiscountPercent() <= 0 || req.GetDiscountPercent() >= 100 {
		return nil, status.Error(codes.InvalidArgument, "discount_percent must be between 0 and 100")
	}
	if req.GetStartDate() == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date is required")
	}
	if req.GetEndDate() == nil {
		return nil, status.Error(codes.InvalidArgument, "end_date is required")
	}

	// Convert proto timestamps to time.Time
	startDate := req.GetStartDate().AsTime()
	endDate := req.GetEndDate().AsTime()

	// Validate date range
	if !endDate.After(startDate) {
		return nil, status.Error(codes.InvalidArgument, "end_date must be after start_date")
	}

	// Map proto request to use case request
	ucReq := apply_discount.Request{
		ProductID:       req.GetProductId(),
		DiscountPercent: req.GetDiscountPercent(),
		StartDate:       startDate,
		EndDate:         endDate,
	}

	// Execute use case
	err := h.commands.ApplyDiscount.Execute(ctx, ucReq)
	if err != nil {
		return nil, mapDomainError(err)
	}

	// Return empty response on success
	return &productv1.ApplyDiscountReply{}, nil
}

// RemoveDiscount handles the RemoveDiscount gRPC method
func (h *Handler) RemoveDiscount(ctx context.Context, req *productv1.RemoveDiscountRequest) (*productv1.RemoveDiscountReply, error) {
	// Validate request
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Map proto request to use case request
	ucReq := remove_discount.Request{
		ProductID: req.GetProductId(),
	}

	// Execute use case
	err := h.commands.RemoveDiscount.Execute(ctx, ucReq)
	if err != nil {
		return nil, mapDomainError(err)
	}

	// Return empty response on success
	return &productv1.RemoveDiscountReply{}, nil
}
