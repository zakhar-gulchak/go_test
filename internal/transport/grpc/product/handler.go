package product

import (
	"go_test_task/internal/app/product/queries/get_product"
	"go_test_task/internal/app/product/queries/list_products"
	"go_test_task/internal/app/product/usecases/activate_product"
	"go_test_task/internal/app/product/usecases/apply_discount"
	"go_test_task/internal/app/product/usecases/create_product"
	"go_test_task/internal/app/product/usecases/remove_discount"
	"go_test_task/internal/app/product/usecases/update_product"
	productv1 "go_test_task/proto/product/v1"
)

// Commands contains all command-side interactors for product operations
type Commands struct {
	CreateProduct     *create_product.Interactor
	UpdateProduct     *update_product.Interactor
	ActivateProduct   *activate_product.Interactor
	DeactivateProduct *activate_product.DeactivateInteractor
	ApplyDiscount     *apply_discount.Interactor
	RemoveDiscount    *remove_discount.Interactor
}

// Queries contains all query-side handlers for product operations
type Queries struct {
	GetProduct   *get_product.Query
	ListProducts *list_products.Query
}

// Handler implements the ProductServiceServer gRPC interface
type Handler struct {
	productv1.UnimplementedProductServiceServer
	commands Commands
	queries  Queries
}

// NewHandler creates a new gRPC handler with the provided commands and queries
func NewHandler(cmds Commands, queries Queries) *Handler {
	return &Handler{
		commands: cmds,
		queries:  queries,
	}
}
