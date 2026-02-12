package repo

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
	"go_test_task/internal/app/product/contracts"
	"go_test_task/internal/models/m_product"
	"google.golang.org/api/iterator"
)

type ReadModel struct {
	client *spanner.Client
}

func NewReadModel(client *spanner.Client) *ReadModel {
	return &ReadModel{client: client}
}

func (r *ReadModel) GetByID(ctx context.Context, id string) (*contracts.ProductDTO, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.TableName, spanner.Key{id}, []string{
		m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenominator,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.CreatedAt, m_product.UpdatedAt,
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
	)

	if err := row.Columns(
		&productID, &name, &description, &category,
		&basePriceNumerator, &basePriceDenominator,
		&discountPercent, &discountStartDate, &discountEndDate,
		&status, &createdAt, &updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan product %s: %w", id, err)
	}

	basePrice := new(big.Rat).SetFrac64(basePriceNumerator, basePriceDenominator)
	basePriceFloat, _ := basePrice.Float64()
	basePriceStr := fmt.Sprintf("%.2f", basePriceFloat)

	effectivePrice := basePriceStr // Default: no discount
	dto := &contracts.ProductDTO{
		ProductID:      productID,
		Name:           name,
		Description:    description,
		Category:       category,
		BasePrice:      basePriceStr,
		EffectivePrice: effectivePrice,
		Status:         status,
		CreatedAt:      createdAt.Format(time.RFC3339),
		UpdatedAt:      updatedAt.Format(time.RFC3339),
	}

	if discountPercent.Valid && discountStartDate.Valid && discountEndDate.Valid {
		pctFloat, _ := discountPercent.Numeric.Float64()
		dto.DiscountPercent = &pctFloat
		startStr := discountStartDate.Time.Format(time.RFC3339)
		endStr := discountEndDate.Time.Format(time.RFC3339)
		dto.DiscountStartDate = &startStr
		dto.DiscountEndDate = &endStr

		now := time.Now()
		if (now.Equal(discountStartDate.Time) || now.After(discountStartDate.Time)) && now.Before(discountEndDate.Time) {
			discountFactor := 1.0 - pctFloat/100.0
			effFloat, _ := basePrice.Float64()
			effFloat *= discountFactor
			dto.EffectivePrice = fmt.Sprintf("%.2f", effFloat)
		}
	}

	return dto, nil
}

func (r *ReadModel) List(ctx context.Context, filter contracts.ListFilter) (*contracts.ListResult, error) {
	// Build query - only list active products (or filter by category)
	query := fmt.Sprintf("SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s FROM %s WHERE 1=1",
		m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenominator,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.CreatedAt, m_product.UpdatedAt,
		m_product.TableName,
	)

	params := map[string]interface{}{}

	if filter.Category != "" {
		query += " AND category = @category"
		params["category"] = filter.Category
	}

	// Count total first
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE 1=1", m_product.TableName)
	if filter.Category != "" {
		countQuery += " AND category = @category"
	}

	var total int64
	countStmt := spanner.Statement{SQL: countQuery, Params: params}
	countIter := r.client.Single().Query(ctx, countStmt)
	defer countIter.Stop()
	countRow, err := countIter.Next()
	if err != nil {
		return nil, fmt.Errorf("count products: %w", err)
	}
	if err := countRow.Columns(&total); err != nil {
		return nil, fmt.Errorf("scan count: %w", err)
	}

	// Apply pagination
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	query += fmt.Sprintf(" ORDER BY %s LIMIT @limit OFFSET @offset", m_product.CreatedAt)
	params["limit"] = int64(limit)
	params["offset"] = int64(filter.Offset)

	stmt := spanner.Statement{SQL: query, Params: params}
	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var products []contracts.ProductDTO
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("iterate products: %w", err)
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
		)

		if err := row.Columns(
			&productID, &name, &description, &category,
			&basePriceNumerator, &basePriceDenominator,
			&discountPercent, &discountStartDate, &discountEndDate,
			&status, &createdAt, &updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan product row: %w", err)
		}

		bp := new(big.Rat).SetFrac64(basePriceNumerator, basePriceDenominator)
		bpFloat, _ := bp.Float64()
		bpStr := fmt.Sprintf("%.2f", bpFloat)
		effStr := bpStr

		dto := contracts.ProductDTO{
			ProductID:      productID,
			Name:           name,
			Description:    description,
			Category:       category,
			BasePrice:      bpStr,
			EffectivePrice: effStr,
			Status:         status,
			CreatedAt:      createdAt.Format(time.RFC3339),
			UpdatedAt:      updatedAt.Format(time.RFC3339),
		}

		if discountPercent.Valid && discountStartDate.Valid && discountEndDate.Valid {
			pctFloat, _ := discountPercent.Numeric.Float64()
			dto.DiscountPercent = &pctFloat
			startStr := discountStartDate.Time.Format(time.RFC3339)
			endStr := discountEndDate.Time.Format(time.RFC3339)
			dto.DiscountStartDate = &startStr
			dto.DiscountEndDate = &endStr

			now := time.Now()
			if (now.Equal(discountStartDate.Time) || now.After(discountStartDate.Time)) && now.Before(discountEndDate.Time) {
				discountFactor := 1.0 - pctFloat/100.0
				effFloat := bpFloat * discountFactor
				dto.EffectivePrice = fmt.Sprintf("%.2f", effFloat)
			}
		}

		products = append(products, dto)
	}

	return &contracts.ListResult{
		Products: products,
		Total:    int(total),
	}, nil
}
