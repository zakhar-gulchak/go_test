package product

import (
	"errors"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go_test_task/internal/app/product/domain"
)

// mapDomainError maps domain errors to appropriate gRPC status codes
func mapDomainError(err error) error {
	if err == nil {
		return nil
	}

	// Check for Spanner not found error
	if spanner.ErrCode(err) == codes.NotFound {
		return status.Error(codes.NotFound, "product not found")
	}

	// Map domain-specific errors
	switch {
	// Product state errors -> FailedPrecondition
	case errors.Is(err, domain.ErrProductNotActive):
		return status.Error(codes.FailedPrecondition, "product is not active")
	case errors.Is(err, domain.ErrProductAlreadyActive):
		return status.Error(codes.FailedPrecondition, "product is already active")
	case errors.Is(err, domain.ErrProductAlreadyInactive):
		return status.Error(codes.FailedPrecondition, "product is already inactive")
	case errors.Is(err, domain.ErrProductArchived):
		return status.Error(codes.FailedPrecondition, "product is archived and cannot be modified")

	// Discount-related precondition errors
	case errors.Is(err, domain.ErrNoDiscountApplied):
		return status.Error(codes.FailedPrecondition, "no discount is currently applied to this product")

	// Validation errors -> InvalidArgument
	case errors.Is(err, domain.ErrInvalidDiscountPeriod):
		return status.Error(codes.InvalidArgument, "invalid discount period")
	case errors.Is(err, domain.ErrInvalidDiscountPercentage):
		return status.Error(codes.InvalidArgument, "invalid discount percentage")
	case errors.Is(err, domain.ErrEmptyProductName):
		return status.Error(codes.InvalidArgument, "product name cannot be empty")
	case errors.Is(err, domain.ErrEmptyProductCategory):
		return status.Error(codes.InvalidArgument, "product category cannot be empty")
	case errors.Is(err, domain.ErrInvalidPrice):
		return status.Error(codes.InvalidArgument, "invalid price")

	// Default to Internal error
	default:
		return status.Errorf(codes.Internal, "internal error: %v", err)
	}
}
