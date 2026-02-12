package contracts

import (
	"context"

	"cloud.google.com/go/spanner"
	"go_test_task/internal/app/product/domain"
)

type ProductRepository interface {
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	InsertMut(product *domain.Product) *spanner.Mutation
	UpdateMut(product *domain.Product) *spanner.Mutation
}
