package domain

import (
	"fmt"
	"math/big"
)

// Money represents a monetary value using rational numbers for precise arithmetic.
// It stores the value as a numerator/denominator pair to avoid floating-point errors.
type Money struct {
	numerator   int64
	denominator int64
}

// NewMoney creates a new Money value object from numerator and denominator.
// The denominator must not be zero.
func NewMoney(numerator, denominator int64) *Money {
	if denominator == 0 {
		panic("denominator cannot be zero")
	}
	return &Money{
		numerator:   numerator,
		denominator: denominator,
	}
}

// Numerator returns the numerator of the money value.
func (m *Money) Numerator() int64 {
	return m.numerator
}

// Denominator returns the denominator of the money value.
func (m *Money) Denominator() int64 {
	return m.denominator
}

// Rat returns a copy of the money value as a *big.Rat.
func (m *Money) Rat() *big.Rat {
	return new(big.Rat).SetFrac64(m.numerator, m.denominator)
}

// String formats the money value as a decimal string.
func (m *Money) String() string {
	rat := m.Rat()
	// Format as decimal with 2 decimal places for currency
	floatVal, _ := rat.Float64()
	return fmt.Sprintf("%.2f", floatVal)
}
