package list_products

import (
	"context"

	"go_test_task/internal/app/product/contracts"
)

type Request struct {
	Category string
	Limit    int
	Offset   int
}

type Query struct {
	readModel contracts.ProductReadModel
}

func NewQuery(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

func (q *Query) Execute(ctx context.Context, req Request) (*contracts.ListResult, error) {
	return q.readModel.List(ctx, contracts.ListFilter{
		Category: req.Category,
		Limit:    req.Limit,
		Offset:   req.Offset,
	})
}
