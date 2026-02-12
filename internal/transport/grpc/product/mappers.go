package product

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"go_test_task/internal/app/product/contracts"
	productv1 "go_test_task/proto/product/v1"
)

// mapProductDTOToView converts a ProductDTO to a ProductView proto message
func mapProductDTOToView(dto *contracts.ProductDTO) (*productv1.ProductView, error) {
	if dto == nil {
		return nil, fmt.Errorf("dto is nil")
	}

	// Parse timestamps
	createdAt, err := parseTimestamp(dto.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}

	updatedAt, err := parseTimestamp(dto.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse updated_at: %w", err)
	}

	// Build the product view
	view := &productv1.ProductView{
		ProductId:      dto.ProductID,
		Name:           dto.Name,
		Description:    dto.Description,
		Category:       dto.Category,
		BasePrice:      dto.BasePrice,
		EffectivePrice: dto.EffectivePrice,
		Status:         dto.Status,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}

	// Map discount information if present
	if dto.DiscountPercent != nil {
		discount := &productv1.DiscountView{
			Percent: *dto.DiscountPercent,
		}

		if dto.DiscountStartDate != nil {
			startDate, err := parseTimestamp(*dto.DiscountStartDate)
			if err != nil {
				return nil, fmt.Errorf("failed to parse discount_start_date: %w", err)
			}
			discount.StartDate = startDate
		}

		if dto.DiscountEndDate != nil {
			endDate, err := parseTimestamp(*dto.DiscountEndDate)
			if err != nil {
				return nil, fmt.Errorf("failed to parse discount_end_date: %w", err)
			}
			discount.EndDate = endDate
		}

		view.Discount = discount
	}

	return view, nil
}

// parseTimestamp parses an RFC3339 timestamp string into a timestamppb.Timestamp
func parseTimestamp(s string) (*timestamppb.Timestamp, error) {
	if s == "" {
		return nil, fmt.Errorf("timestamp string is empty")
	}

	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		// Try RFC3339 without nano precision
		t, err = time.Parse(time.RFC3339, s)
		if err != nil {
			return nil, err
		}
	}

	return timestamppb.New(t), nil
}
