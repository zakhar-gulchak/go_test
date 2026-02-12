package domain

import "errors"

// Sentinel errors for domain validation and business rule violations.
var (
	// ErrProductNotActive indicates an operation requires the product to be active.
	ErrProductNotActive = errors.New("product is not active")

	// ErrProductAlreadyActive indicates the product is already in active status.
	ErrProductAlreadyActive = errors.New("product is already active")

	// ErrProductAlreadyInactive indicates the product is already in inactive status.
	ErrProductAlreadyInactive = errors.New("product is already inactive")

	// ErrProductArchived indicates the product has been archived and cannot be modified.
	ErrProductArchived = errors.New("product is archived")

	// ErrInvalidDiscountPeriod indicates the discount period is invalid (start date not before end date).
	ErrInvalidDiscountPeriod = errors.New("invalid discount period: start date must be before end date")

	// ErrInvalidDiscountPercentage indicates the discount percentage is not between 0 and 100.
	ErrInvalidDiscountPercentage = errors.New("invalid discount percentage: must be between 0 and 100")

	// ErrNoDiscountApplied indicates no discount is currently applied to the product.
	ErrNoDiscountApplied = errors.New("no discount applied to product")

	// ErrEmptyProductName indicates the product name cannot be empty.
	ErrEmptyProductName = errors.New("product name cannot be empty")

	// ErrEmptyProductCategory indicates the product category cannot be empty.
	ErrEmptyProductCategory = errors.New("product category cannot be empty")

	// ErrInvalidPrice indicates the product price is invalid (e.g., nil or negative).
	ErrInvalidPrice = errors.New("invalid product price")
)
