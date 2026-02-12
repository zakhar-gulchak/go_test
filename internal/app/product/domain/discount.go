package domain

import (
	"time"
)

// Discount represents a time-bound percentage discount on a product.
type Discount struct {
	percentage float64
	startDate  time.Time
	endDate    time.Time
}

// NewDiscount creates a new Discount value object.
// Returns an error if the percentage is not between 0 and 100, or if startDate is not before endDate.
func NewDiscount(percentage float64, startDate, endDate time.Time) (*Discount, error) {
	if percentage < 0 || percentage > 100 {
		return nil, ErrInvalidDiscountPercentage
	}
	if !startDate.Before(endDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{
		percentage: percentage,
		startDate:  startDate,
		endDate:    endDate,
	}, nil
}

// Percentage returns the discount percentage.
func (d *Discount) Percentage() float64 {
	return d.percentage
}

// StartDate returns the discount start date.
func (d *Discount) StartDate() time.Time {
	return d.startDate
}

// EndDate returns the discount end date.
func (d *Discount) EndDate() time.Time {
	return d.endDate
}

// IsValidAt checks if the discount is valid at the given time.
// Returns true if t is between startDate (inclusive) and endDate (exclusive).
func (d *Discount) IsValidAt(t time.Time) bool {
	return (t.Equal(d.startDate) || t.After(d.startDate)) && t.Before(d.endDate)
}
