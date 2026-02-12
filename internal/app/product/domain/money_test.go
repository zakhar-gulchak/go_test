package domain

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMoney(t *testing.T) {
	t.Run("creates money with correct values", func(t *testing.T) {
		m := NewMoney(1999, 100)

		require.NotNil(t, m)
		assert.Equal(t, int64(1999), m.Numerator())
		assert.Equal(t, int64(100), m.Denominator())
	})

	t.Run("creates money with negative numerator", func(t *testing.T) {
		m := NewMoney(-500, 100)

		require.NotNil(t, m)
		assert.Equal(t, int64(-500), m.Numerator())
		assert.Equal(t, int64(100), m.Denominator())
	})

	t.Run("panics on zero denominator", func(t *testing.T) {
		assert.Panics(t, func() {
			NewMoney(100, 0)
		}, "expected panic when denominator is zero")
	})
}

func TestMoney_Rat(t *testing.T) {
	t.Run("returns correct big.Rat for simple fraction", func(t *testing.T) {
		m := NewMoney(1999, 100)
		rat := m.Rat()

		require.NotNil(t, rat)
		expected := new(big.Rat).SetFrac64(1999, 100)
		assert.Equal(t, expected, rat)
	})

	t.Run("returns correct big.Rat for whole number", func(t *testing.T) {
		m := NewMoney(100, 1)
		rat := m.Rat()

		require.NotNil(t, rat)
		expected := new(big.Rat).SetFrac64(100, 1)
		assert.Equal(t, expected, rat)
	})

	t.Run("returns correct big.Rat for negative value", func(t *testing.T) {
		m := NewMoney(-1999, 100)
		rat := m.Rat()

		require.NotNil(t, rat)
		expected := new(big.Rat).SetFrac64(-1999, 100)
		assert.Equal(t, expected, rat)
	})

	t.Run("returns a copy not affecting original", func(t *testing.T) {
		m := NewMoney(1999, 100)
		rat1 := m.Rat()
		rat2 := m.Rat()

		// Modify rat1
		rat1.Mul(rat1, big.NewRat(2, 1))

		// rat2 should remain unchanged
		expected := new(big.Rat).SetFrac64(1999, 100)
		assert.Equal(t, expected, rat2)
	})
}

func TestMoney_String(t *testing.T) {
	t.Run("formats simple decimal correctly", func(t *testing.T) {
		m := NewMoney(1999, 100)
		assert.Equal(t, "19.99", m.String())
	})

	t.Run("formats whole number with two decimal places", func(t *testing.T) {
		m := NewMoney(100, 1)
		assert.Equal(t, "100.00", m.String())
	})

	t.Run("formats zero correctly", func(t *testing.T) {
		m := NewMoney(0, 1)
		assert.Equal(t, "0.00", m.String())
	})

	t.Run("formats negative value correctly", func(t *testing.T) {
		m := NewMoney(-1999, 100)
		assert.Equal(t, "-19.99", m.String())
	})

	t.Run("rounds to two decimal places", func(t *testing.T) {
		m := NewMoney(1999, 99) // ~20.19
		str := m.String()
		// Should have exactly 2 decimal places
		assert.Regexp(t, `^\-?\d+\.\d{2}$`, str)
	})

	t.Run("formats fractional cents", func(t *testing.T) {
		m := NewMoney(12345, 1000)
		assert.Equal(t, "12.35", m.String()) // 12.345 rounded to 12.35
	})
}
