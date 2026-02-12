package services

import (
	"cloud.google.com/go/spanner"
	"go_test_task/internal/app/product/queries/get_product"
	"go_test_task/internal/app/product/queries/list_products"
	"go_test_task/internal/app/product/repo"
	"go_test_task/internal/app/product/usecases/activate_product"
	"go_test_task/internal/app/product/usecases/apply_discount"
	"go_test_task/internal/app/product/usecases/create_product"
	"go_test_task/internal/app/product/usecases/remove_discount"
	"go_test_task/internal/app/product/usecases/update_product"
	"go_test_task/internal/pkg/clock"
	"go_test_task/internal/pkg/committer"
	grpchandler "go_test_task/internal/transport/grpc/product"
)

type Container struct {
	Handler *grpchandler.Handler
}

func NewContainer(client *spanner.Client, clk clock.Clock) *Container {
	// Infrastructure
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepo(client)
	outboxRepo := repo.NewOutboxRepo()
	readModel := repo.NewReadModel(client)

	// Commands
	commands := grpchandler.Commands{
		CreateProduct:     create_product.NewInteractor(productRepo, outboxRepo, cm, clk),
		UpdateProduct:     update_product.NewInteractor(productRepo, outboxRepo, cm, clk),
		ActivateProduct:   activate_product.NewInteractor(productRepo, outboxRepo, cm, clk),
		DeactivateProduct: activate_product.NewDeactivateInteractor(productRepo, outboxRepo, cm, clk),
		ApplyDiscount:     apply_discount.NewInteractor(productRepo, outboxRepo, cm, clk),
		RemoveDiscount:    remove_discount.NewInteractor(productRepo, outboxRepo, cm, clk),
	}

	// Queries
	queries := grpchandler.Queries{
		GetProduct:   get_product.NewQuery(readModel),
		ListProducts: list_products.NewQuery(readModel),
	}

	return &Container{
		Handler: grpchandler.NewHandler(commands, queries),
	}
}
