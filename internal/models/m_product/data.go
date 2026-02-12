package m_product

import (
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
)

type Data struct {
	ProductID            string
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
	DiscountPercent      *big.Rat // NUMERIC in Spanner maps to *big.Rat
	DiscountStartDate    *time.Time
	DiscountEndDate      *time.Time
	Status               string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	ArchivedAt           *time.Time
}

func InsertMut(d *Data) *spanner.Mutation {
	return spanner.InsertMap(TableName, map[string]interface{}{
		ProductID:            d.ProductID,
		Name:                 d.Name,
		Description:          d.Description,
		Category:             d.Category,
		BasePriceNumerator:   d.BasePriceNumerator,
		BasePriceDenominator: d.BasePriceDenominator,
		DiscountPercent:      d.DiscountPercent,
		DiscountStartDate:    d.DiscountStartDate,
		DiscountEndDate:      d.DiscountEndDate,
		Status:               d.Status,
		CreatedAt:            d.CreatedAt,
		UpdatedAt:            d.UpdatedAt,
		ArchivedAt:           d.ArchivedAt,
	})
}

func UpdateMut(id string, updates map[string]interface{}) *spanner.Mutation {
	updates[ProductID] = id
	return spanner.UpdateMap(TableName, updates)
}
