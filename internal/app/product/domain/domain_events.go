package domain

import "time"

// DomainEvent represents a domain event that occurs within the product aggregate.
type DomainEvent interface {
	EventType() string
	AggregateID() string
	OccurredAt() time.Time
}

// ProductCreatedEvent is emitted when a new product is created.
type ProductCreatedEvent struct {
	productID  string
	name       string
	category   string
	occurredAt time.Time
}

// NewProductCreatedEvent creates a new ProductCreatedEvent.
func NewProductCreatedEvent(productID, name, category string, occurredAt time.Time) *ProductCreatedEvent {
	return &ProductCreatedEvent{
		productID:  productID,
		name:       name,
		category:   category,
		occurredAt: occurredAt,
	}
}

func (e *ProductCreatedEvent) EventType() string     { return "product.created" }
func (e *ProductCreatedEvent) AggregateID() string   { return e.productID }
func (e *ProductCreatedEvent) OccurredAt() time.Time { return e.occurredAt }
func (e *ProductCreatedEvent) Name() string          { return e.name }
func (e *ProductCreatedEvent) Category() string      { return e.category }

// ProductUpdatedEvent is emitted when a product is updated.
type ProductUpdatedEvent struct {
	productID  string
	occurredAt time.Time
}

// NewProductUpdatedEvent creates a new ProductUpdatedEvent.
func NewProductUpdatedEvent(productID string, occurredAt time.Time) *ProductUpdatedEvent {
	return &ProductUpdatedEvent{
		productID:  productID,
		occurredAt: occurredAt,
	}
}

func (e *ProductUpdatedEvent) EventType() string     { return "product.updated" }
func (e *ProductUpdatedEvent) AggregateID() string   { return e.productID }
func (e *ProductUpdatedEvent) OccurredAt() time.Time { return e.occurredAt }

// ProductActivatedEvent is emitted when a product is activated.
type ProductActivatedEvent struct {
	productID  string
	occurredAt time.Time
}

// NewProductActivatedEvent creates a new ProductActivatedEvent.
func NewProductActivatedEvent(productID string, occurredAt time.Time) *ProductActivatedEvent {
	return &ProductActivatedEvent{
		productID:  productID,
		occurredAt: occurredAt,
	}
}

func (e *ProductActivatedEvent) EventType() string     { return "product.activated" }
func (e *ProductActivatedEvent) AggregateID() string   { return e.productID }
func (e *ProductActivatedEvent) OccurredAt() time.Time { return e.occurredAt }

// ProductDeactivatedEvent is emitted when a product is deactivated.
type ProductDeactivatedEvent struct {
	productID  string
	occurredAt time.Time
}

// NewProductDeactivatedEvent creates a new ProductDeactivatedEvent.
func NewProductDeactivatedEvent(productID string, occurredAt time.Time) *ProductDeactivatedEvent {
	return &ProductDeactivatedEvent{
		productID:  productID,
		occurredAt: occurredAt,
	}
}

func (e *ProductDeactivatedEvent) EventType() string     { return "product.deactivated" }
func (e *ProductDeactivatedEvent) AggregateID() string   { return e.productID }
func (e *ProductDeactivatedEvent) OccurredAt() time.Time { return e.occurredAt }

// DiscountAppliedEvent is emitted when a discount is applied to a product.
type DiscountAppliedEvent struct {
	productID  string
	percentage float64
	occurredAt time.Time
}

// NewDiscountAppliedEvent creates a new DiscountAppliedEvent.
func NewDiscountAppliedEvent(productID string, percentage float64, occurredAt time.Time) *DiscountAppliedEvent {
	return &DiscountAppliedEvent{
		productID:  productID,
		percentage: percentage,
		occurredAt: occurredAt,
	}
}

func (e *DiscountAppliedEvent) EventType() string     { return "discount.applied" }
func (e *DiscountAppliedEvent) AggregateID() string   { return e.productID }
func (e *DiscountAppliedEvent) OccurredAt() time.Time { return e.occurredAt }
func (e *DiscountAppliedEvent) Percentage() float64   { return e.percentage }

// DiscountRemovedEvent is emitted when a discount is removed from a product.
type DiscountRemovedEvent struct {
	productID  string
	occurredAt time.Time
}

// NewDiscountRemovedEvent creates a new DiscountRemovedEvent.
func NewDiscountRemovedEvent(productID string, occurredAt time.Time) *DiscountRemovedEvent {
	return &DiscountRemovedEvent{
		productID:  productID,
		occurredAt: occurredAt,
	}
}

func (e *DiscountRemovedEvent) EventType() string     { return "discount.removed" }
func (e *DiscountRemovedEvent) AggregateID() string   { return e.productID }
func (e *DiscountRemovedEvent) OccurredAt() time.Time { return e.occurredAt }
