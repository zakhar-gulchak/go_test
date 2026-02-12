package services

import (
	"math/big"
	"time"

	"go_test_task/internal/app/product/domain"
)

// CalculateEffectivePrice calculates the effective price for a product given its base price and discount.
// If the discount is nil or not valid at the given time, it returns a copy of the base price.
// Otherwise, it applies the discount: effectivePrice = basePrice * (1 - discountPercentage/100).
func CalculateEffectivePrice(basePrice *big.Rat, discount *domain.Discount, now time.Time) *big.Rat {
	if discount == nil || !discount.IsValidAt(now) {
		// Return a copy of the base price
		return new(big.Rat).Set(basePrice)
	}

	// Calculate discount factor: (1 - percentage/100)
	discountFactor := new(big.Rat).SetFloat64(1.0 - discount.Percentage()/100.0)

	// Calculate effective price: basePrice * discountFactor
	effectivePrice := new(big.Rat).Mul(basePrice, discountFactor)

	return effectivePrice
}
