package contracts

import "context"

type ProductDTO struct {
	ProductID         string
	Name              string
	Description       string
	Category          string
	BasePrice         string // formatted string
	EffectivePrice    string // formatted string with discount applied
	Status            string
	DiscountPercent   *float64
	DiscountStartDate *string
	DiscountEndDate   *string
	CreatedAt         string
	UpdatedAt         string
}

type ListFilter struct {
	Category string
	Limit    int
	Offset   int
}

type ListResult struct {
	Products []ProductDTO
	Total    int
}

type ProductReadModel interface {
	GetByID(ctx context.Context, id string) (*ProductDTO, error)
	List(ctx context.Context, filter ListFilter) (*ListResult, error)
}
