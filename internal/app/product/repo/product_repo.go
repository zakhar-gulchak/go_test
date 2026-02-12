package repo

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
	"go_test_task/internal/app/product/domain"
	"go_test_task/internal/models/m_product"
)

type ProductRepo struct {
	client *spanner.Client
}

func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{client: client}
}

func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, []string{
		m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenominator,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.CreatedAt, m_product.UpdatedAt, m_product.ArchivedAt,
	})
	if err != nil {
		return nil, fmt.Errorf("read product %s: %w", id, err)
	}

	var (
		productID            string
		name                 string
		description          string
		category             string
		basePriceNumerator   int64
		basePriceDenominator int64
		discountPercent      spanner.NullNumeric
		discountStartDate    spanner.NullTime
		discountEndDate      spanner.NullTime
		status               string
		createdAt            time.Time
		updatedAt            time.Time
		archivedAt           spanner.NullTime
	)

	if err := row.Columns(
		&productID, &name, &description, &category,
		&basePriceNumerator, &basePriceDenominator,
		&discountPercent, &discountStartDate, &discountEndDate,
		&status, &createdAt, &updatedAt, &archivedAt,
	); err != nil {
		return nil, fmt.Errorf("scan product %s: %w", id, err)
	}

	basePrice := domain.NewMoney(basePriceNumerator, basePriceDenominator)

	var discount *domain.Discount
	if discountPercent.Valid && discountStartDate.Valid && discountEndDate.Valid {
		pctFloat, _ := discountPercent.Numeric.Float64()
		discount, _ = domain.NewDiscount(pctFloat, discountStartDate.Time, discountEndDate.Time)
	}

	var archivedAtPtr *time.Time
	if archivedAt.Valid {
		archivedAtPtr = &archivedAt.Time
	}

	return domain.Reconstitute(
		productID, name, description, category,
		basePrice, discount, domain.ProductStatus(status),
		createdAt, updatedAt, archivedAtPtr,
	), nil
}

func (r *ProductRepo) InsertMut(product *domain.Product) *spanner.Mutation {
	data := &m_product.Data{
		ProductID:            product.ID(),
		Name:                 product.Name(),
		Description:          product.Description(),
		Category:             product.Category(),
		BasePriceNumerator:   product.BasePrice().Numerator(),
		BasePriceDenominator: product.BasePrice().Denominator(),
		Status:               string(product.Status()),
		CreatedAt:            product.CreatedAt(),
		UpdatedAt:            product.UpdatedAt(),
	}
	if d := product.Discount(); d != nil {
		pct := new(big.Rat).SetFloat64(d.Percentage())
		data.DiscountPercent = pct
		start := d.StartDate()
		end := d.EndDate()
		data.DiscountStartDate = &start
		data.DiscountEndDate = &end
	}
	return m_product.InsertMut(data)
}

func (r *ProductRepo) UpdateMut(product *domain.Product) *spanner.Mutation {
	updates := make(map[string]interface{})
	changes := product.Changes()

	if changes.Dirty(domain.FieldName) {
		updates[m_product.Name] = product.Name()
	}
	if changes.Dirty(domain.FieldDescription) {
		updates[m_product.Description] = product.Description()
	}
	if changes.Dirty(domain.FieldCategory) {
		updates[m_product.Category] = product.Category()
	}
	if changes.Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(product.Status())
	}
	if changes.Dirty(domain.FieldDiscount) {
		if d := product.Discount(); d != nil {
			pct := new(big.Rat).SetFloat64(d.Percentage())
			updates[m_product.DiscountPercent] = pct
			updates[m_product.DiscountStartDate] = d.StartDate()
			updates[m_product.DiscountEndDate] = d.EndDate()
		} else {
			updates[m_product.DiscountPercent] = nil
			updates[m_product.DiscountStartDate] = nil
			updates[m_product.DiscountEndDate] = nil
		}
	}
	if changes.Dirty(domain.FieldArchivedAt) {
		updates[m_product.ArchivedAt] = product.ArchivedAt()
	}

	if len(updates) == 0 {
		return nil
	}

	updates[m_product.UpdatedAt] = product.UpdatedAt()
	return m_product.UpdateMut(product.ID(), updates)
}
