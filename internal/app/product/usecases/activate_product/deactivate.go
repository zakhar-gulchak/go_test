package activate_product

import (
	"context"

	"go_test_task/internal/app/product/contracts"
	"go_test_task/internal/app/product/repo"
	"go_test_task/internal/pkg/clock"
	"go_test_task/internal/pkg/committer"
)

type DeactivateRequest struct {
	ProductID string
}

type DeactivateInteractor struct {
	repo      contracts.ProductRepository
	outbox    *repo.OutboxRepo
	committer *committer.Committer
	clock     clock.Clock
}

func NewDeactivateInteractor(r contracts.ProductRepository, outbox *repo.OutboxRepo, c *committer.Committer, clk clock.Clock) *DeactivateInteractor {
	return &DeactivateInteractor{repo: r, outbox: outbox, committer: c, clock: clk}
}

func (it *DeactivateInteractor) Execute(ctx context.Context, req DeactivateRequest) error {
	now := it.clock.Now()

	// Load product from repository
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	// Apply domain logic
	if err := product.Deactivate(now); err != nil {
		return err
	}

	// Build mutation plan
	plan := committer.NewPlan()
	plan.Add(it.repo.UpdateMut(product))

	for _, event := range product.DomainEvents() {
		plan.Add(it.outbox.InsertMut(event))
	}

	// Apply plan atomically
	if err := it.committer.Apply(ctx, plan); err != nil {
		return err
	}

	return nil
}
