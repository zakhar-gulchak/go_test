package get_product

import (
	"context"

	"go_test_task/internal/app/product/contracts"
)

type Query struct {
	readModel contracts.ProductReadModel
}

func NewQuery(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

func (q *Query) Execute(ctx context.Context, productID string) (*contracts.ProductDTO, error) {
	return q.readModel.GetByID(ctx, productID)
}
