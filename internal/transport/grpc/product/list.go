package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go_test_task/internal/app/product/queries/list_products"
	productv1 "go_test_task/proto/product/v1"
)

// ListProducts handles the ListProducts gRPC method
func (h *Handler) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsReply, error) {
	// Validate request
	limit := req.GetLimit()
	if limit < 0 {
		return nil, status.Error(codes.InvalidArgument, "limit cannot be negative")
	}
	if limit == 0 {
		limit = 20 // Default limit
	}
	if limit > 100 {
		limit = 100 // Maximum limit
	}

	offset := req.GetOffset()
	if offset < 0 {
		return nil, status.Error(codes.InvalidArgument, "offset cannot be negative")
	}

	// Map proto request to query request
	queryReq := list_products.Request{
		Category: req.GetCategory(),
		Limit:    int(limit),
		Offset:   int(offset),
	}

	// Execute query
	result, err := h.queries.ListProducts.Execute(ctx, queryReq)
	if err != nil {
		return nil, mapDomainError(err)
	}

	// Map DTOs to proto response
	products := make([]*productv1.ProductView, 0, len(result.Products))
	for _, dto := range result.Products {
		productView, err := mapProductDTOToView(&dto)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to map product %s: %v", dto.ProductID, err)
		}
		products = append(products, productView)
	}

	return &productv1.ListProductsReply{
		Products: products,
		Total:    int32(result.Total),
	}, nil
}
