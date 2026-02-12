package apply_discount

import (
	"context"
	"time"

	"go_test_task/internal/app/product/contracts"
	"go_test_task/internal/app/product/domain"
	"go_test_task/internal/app/product/repo"
	"go_test_task/internal/pkg/clock"
	"go_test_task/internal/pkg/committer"
)

type Request struct {
	ProductID       string
	DiscountPercent float64
	StartDate       time.Time
	EndDate         time.Time
}

type Interactor struct {
	repo      contracts.ProductRepository
	outbox    *repo.OutboxRepo
	committer *committer.Committer
	clock     clock.Clock
}

func NewInteractor(r contracts.ProductRepository, outbox *repo.OutboxRepo, c *committer.Committer, clk clock.Clock) *Interactor {
	return &Interactor{repo: r, outbox: outbox, committer: c, clock: clk}
}

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	now := it.clock.Now()

	// Load product from repository
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	// Create discount value object
	discount, err := domain.NewDiscount(req.DiscountPercent, req.StartDate, req.EndDate)
	if err != nil {
		return err
	}

	// Apply domain logic
	if err := product.ApplyDiscount(discount, now); err != nil {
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
