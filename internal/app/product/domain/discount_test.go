package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDiscount(t *testing.T) {
	now := time.Now()
	start := now
	end := now.Add(7 * 24 * time.Hour)

	t.Run("creates valid discount", func(t *testing.T) {
		discount, err := NewDiscount(20.0, start, end)

		require.NoError(t, err)
		require.NotNil(t, discount)
		assert.Equal(t, 20.0, discount.Percentage())
		assert.Equal(t, start, discount.StartDate())
		assert.Equal(t, end, discount.EndDate())
	})

	t.Run("creates discount with zero percentage", func(t *testing.T) {
		discount, err := NewDiscount(0.0, start, end)

		require.NoError(t, err)
		require.NotNil(t, discount)
		assert.Equal(t, 0.0, discount.Percentage())
	})

	t.Run("creates discount with maximum percentage", func(t *testing.T) {
		discount, err := NewDiscount(100.0, start, end)

		require.NoError(t, err)
		require.NotNil(t, discount)
		assert.Equal(t, 100.0, discount.Percentage())
	})

	t.Run("rejects negative percentage", func(t *testing.T) {
		discount, err := NewDiscount(-10.0, start, end)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidDiscountPercentage)
		assert.Nil(t, discount)
	})

	t.Run("rejects percentage above 100", func(t *testing.T) {
		discount, err := NewDiscount(101.0, start, end)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidDiscountPercentage)
		assert.Nil(t, discount)
	})

	t.Run("rejects percentage slightly above 100", func(t *testing.T) {
		discount, err := NewDiscount(100.1, start, end)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidDiscountPercentage)
		assert.Nil(t, discount)
	})

	t.Run("rejects start date equal to end date", func(t *testing.T) {
		sameTime := now
		discount, err := NewDiscount(20.0, sameTime, sameTime)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidDiscountPeriod)
		assert.Nil(t, discount)
	})

	t.Run("rejects start date after end date", func(t *testing.T) {
		discount, err := NewDiscount(20.0, end, start)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidDiscountPeriod)
		assert.Nil(t, discount)
	})
}

func TestDiscount_IsValidAt(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

	discount, err := NewDiscount(20.0, start, end)
	require.NoError(t, err)

	t.Run("returns true when time equals start date", func(t *testing.T) {
		assert.True(t, discount.IsValidAt(start))
	})

	t.Run("returns true when time is within range", func(t *testing.T) {
		midpoint := start.Add(15 * 24 * time.Hour)
		assert.True(t, discount.IsValidAt(midpoint))
	})

	t.Run("returns true one nanosecond before end", func(t *testing.T) {
		almostEnd := end.Add(-1 * time.Nanosecond)
		assert.True(t, discount.IsValidAt(almostEnd))
	})

	t.Run("returns false when time equals end date", func(t *testing.T) {
		assert.False(t, discount.IsValidAt(end))
	})

	t.Run("returns false when time is after end date", func(t *testing.T) {
		afterEnd := end.Add(1 * time.Hour)
		assert.False(t, discount.IsValidAt(afterEnd))
	})

	t.Run("returns false when time is before start date", func(t *testing.T) {
		beforeStart := start.Add(-1 * time.Hour)
		assert.False(t, discount.IsValidAt(beforeStart))
	})

	t.Run("returns false one nanosecond before start", func(t *testing.T) {
		almostStart := start.Add(-1 * time.Nanosecond)
		assert.False(t, discount.IsValidAt(almostStart))
	})
}

func TestDiscount_Getters(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

	discount, err := NewDiscount(25.5, start, end)
	require.NoError(t, err)

	t.Run("Percentage returns correct value", func(t *testing.T) {
		assert.Equal(t, 25.5, discount.Percentage())
	})

	t.Run("StartDate returns correct value", func(t *testing.T) {
		assert.Equal(t, start, discount.StartDate())
	})

	t.Run("EndDate returns correct value", func(t *testing.T) {
		assert.Equal(t, end, discount.EndDate())
	})
}
