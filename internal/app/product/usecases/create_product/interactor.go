package create_product

import (
	"context"

	"github.com/google/uuid"
	"go_test_task/internal/app/product/contracts"
	"go_test_task/internal/app/product/domain"
	"go_test_task/internal/app/product/repo"
	"go_test_task/internal/pkg/clock"
	"go_test_task/internal/pkg/committer"
)

type Request struct {
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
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

func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	now := it.clock.Now()
	basePrice := domain.NewMoney(req.BasePriceNumerator, req.BasePriceDenominator)

	product, err := domain.NewProduct(uuid.NewString(), req.Name, req.Description, req.Category, basePrice, now)
	if err != nil {
		return "", err
	}

	plan := committer.NewPlan()
	plan.Add(it.repo.InsertMut(product))

	for _, event := range product.DomainEvents() {
		plan.Add(it.outbox.InsertMut(event))
	}

	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
