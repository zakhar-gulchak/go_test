package services

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go_test_task/internal/app/product/domain"
)

func TestCalculateEffectivePrice(t *testing.T) {
	now := time.Now()
	start := now
	end := now.Add(7 * 24 * time.Hour)

	t.Run("returns base price when discount is nil", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		effectivePrice := CalculateEffectivePrice(basePrice, nil, now)

		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("returns copy not affecting original base price", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100)

		effectivePrice := CalculateEffectivePrice(basePrice, nil, now)

		// Modify effective price
		effectivePrice.Mul(effectivePrice, big.NewRat(2, 1))

		// Base price should remain unchanged
		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, basePrice)
	})

	t.Run("returns base price when discount is expired", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		discount, err := domain.NewDiscount(20.0, start, end)
		require.NoError(t, err)

		afterEnd := end.Add(1 * time.Hour)
		effectivePrice := CalculateEffectivePrice(basePrice, discount, afterEnd)

		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("returns base price when discount not yet started", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		futureStart := now.Add(7 * 24 * time.Hour)
		futureEnd := now.Add(14 * 24 * time.Hour)
		discount, err := domain.NewDiscount(20.0, futureStart, futureEnd)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("applies 20% discount correctly", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		discount, err := domain.NewDiscount(20.0, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 100 * (1 - 0.20) = 80
		expectedFloat, _ := effectivePrice.Float64()
		assert.InDelta(t, 80.0, expectedFloat, 0.01)
	})

	t.Run("applies 50% discount correctly", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		discount, err := domain.NewDiscount(50.0, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 100 * (1 - 0.50) = 50
		expected := new(big.Rat).SetFrac64(5000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("applies 10% discount correctly", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		discount, err := domain.NewDiscount(10.0, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 100 * (1 - 0.10) = 90
		expectedFloat, _ := effectivePrice.Float64()
		assert.InDelta(t, 90.0, expectedFloat, 0.01)
	})

	t.Run("applies 100% discount correctly", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		discount, err := domain.NewDiscount(100.0, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 100 * (1 - 1.00) = 0
		expected := new(big.Rat).SetFrac64(0, 1)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("applies 0% discount returns base price", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		discount, err := domain.NewDiscount(0.0, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 100 * (1 - 0.00) = 100
		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("handles fractional percentage discount", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100) // $100.00

		discount, err := domain.NewDiscount(15.5, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 100 * (1 - 0.155) = 84.5
		expectedFloat, _ := effectivePrice.Float64()
		assert.InDelta(t, 84.5, expectedFloat, 0.001)
	})

	t.Run("handles complex base price with discount", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(9999, 100) // $99.99

		discount, err := domain.NewDiscount(25.0, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 99.99 * (1 - 0.25) = 74.9925
		expectedFloat, _ := effectivePrice.Float64()
		assert.InDelta(t, 74.9925, expectedFloat, 0.001)
	})

	t.Run("validates discount at start boundary", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100)

		discount, err := domain.NewDiscount(20.0, start, end)
		require.NoError(t, err)

		// Exactly at start time
		effectivePrice := CalculateEffectivePrice(basePrice, discount, start)

		expectedFloat, _ := effectivePrice.Float64()
		assert.InDelta(t, 80.0, expectedFloat, 0.01)
	})

	t.Run("validates discount at end boundary", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(10000, 100)

		discount, err := domain.NewDiscount(20.0, start, end)
		require.NoError(t, err)

		// Exactly at end time (exclusive)
		effectivePrice := CalculateEffectivePrice(basePrice, discount, end)

		// Should return base price since end is exclusive
		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("handles very large base price", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(999999900, 100) // $9,999,999.00

		discount, err := domain.NewDiscount(30.0, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 9,999,999 * (1 - 0.30) = 6,999,999.30
		expectedFloat, _ := effectivePrice.Float64()
		assert.InDelta(t, 6999999.30, expectedFloat, 1.0)
	})

	t.Run("handles very small base price", func(t *testing.T) {
		basePrice := new(big.Rat).SetFrac64(1, 100) // $0.01

		discount, err := domain.NewDiscount(10.0, start, end)
		require.NoError(t, err)

		effectivePrice := CalculateEffectivePrice(basePrice, discount, now)

		// 0.01 * (1 - 0.10) = 0.009
		expectedFloat, _ := effectivePrice.Float64()
		assert.InDelta(t, 0.009, expectedFloat, 0.0001)
	})
}
