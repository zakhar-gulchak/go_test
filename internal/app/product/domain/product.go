package domain

import (
	"math/big"
	"time"
)

// ProductStatus represents the current status of a product.
type ProductStatus string

const (
	StatusDraft    ProductStatus = "draft"
	StatusActive   ProductStatus = "active"
	StatusInactive ProductStatus = "inactive"
	StatusArchived ProductStatus = "archived"
)

// Field name constants for change tracking.
const (
	FieldName        = "name"
	FieldDescription = "description"
	FieldCategory    = "category"
	FieldStatus      = "status"
	FieldDiscount    = "discount"
	FieldArchivedAt  = "archived_at"
)

// ChangeTracker tracks which fields have been modified in the aggregate.
type ChangeTracker struct {
	dirtyFields map[string]bool
}

// NewChangeTracker creates a new ChangeTracker.
func NewChangeTracker() *ChangeTracker {
	return &ChangeTracker{
		dirtyFields: make(map[string]bool),
	}
}

// MarkDirty marks a field as modified.
func (ct *ChangeTracker) MarkDirty(field string) {
	ct.dirtyFields[field] = true
}

// Dirty checks if a field has been modified.
func (ct *ChangeTracker) Dirty(field string) bool {
	return ct.dirtyFields[field]
}

// DirtyFields returns all fields that have been marked as dirty.
func (ct *ChangeTracker) DirtyFields() []string {
	fields := make([]string, 0, len(ct.dirtyFields))
	for field := range ct.dirtyFields {
		fields = append(fields, field)
	}
	return fields
}

// Product represents the product aggregate root.
type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time
	changes     *ChangeTracker
	events      []DomainEvent
}

// NewProduct creates a new Product aggregate.
// Validates required fields and returns an error if validation fails.
func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if name == "" {
		return nil, ErrEmptyProductName
	}
	if category == "" {
		return nil, ErrEmptyProductCategory
	}
	if basePrice == nil {
		return nil, ErrInvalidPrice
	}

	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    nil,
		status:      StatusDraft,
		createdAt:   now,
		updatedAt:   now,
		archivedAt:  nil,
		changes:     NewChangeTracker(),
		events:      make([]DomainEvent, 0),
	}

	p.events = append(p.events, NewProductCreatedEvent(id, name, category, now))
	return p, nil
}

// Reconstitute creates a Product from stored data without triggering domain events.
// This is used when loading products from the database.
func Reconstitute(id, name, description, category string, basePrice *Money, discount *Discount, status ProductStatus, createdAt, updatedAt time.Time, archivedAt *time.Time) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		archivedAt:  archivedAt,
		changes:     NewChangeTracker(),
		events:      make([]DomainEvent, 0),
	}
}

// Getters

func (p *Product) ID() string                  { return p.id }
func (p *Product) Name() string                { return p.name }
func (p *Product) Description() string         { return p.description }
func (p *Product) Category() string            { return p.category }
func (p *Product) BasePrice() *Money           { return p.basePrice }
func (p *Product) Discount() *Discount         { return p.discount }
func (p *Product) Status() ProductStatus       { return p.status }
func (p *Product) CreatedAt() time.Time        { return p.createdAt }
func (p *Product) UpdatedAt() time.Time        { return p.updatedAt }
func (p *Product) ArchivedAt() *time.Time      { return p.archivedAt }
func (p *Product) Changes() *ChangeTracker     { return p.changes }
func (p *Product) DomainEvents() []DomainEvent { return p.events }

// ClearEvents clears all domain events from the aggregate.
func (p *Product) ClearEvents() {
	p.events = make([]DomainEvent, 0)
}

// Update updates the product's mutable fields.
// Fields passed as nil are not updated.
func (p *Product) Update(name, description, category *string, now time.Time) error {
	if p.status == StatusArchived {
		return ErrProductArchived
	}

	updated := false

	if name != nil && *name != p.name {
		if *name == "" {
			return ErrEmptyProductName
		}
		p.name = *name
		p.changes.MarkDirty(FieldName)
		updated = true
	}

	if description != nil && *description != p.description {
		p.description = *description
		p.changes.MarkDirty(FieldDescription)
		updated = true
	}

	if category != nil && *category != p.category {
		if *category == "" {
			return ErrEmptyProductCategory
		}
		p.category = *category
		p.changes.MarkDirty(FieldCategory)
		updated = true
	}

	if updated {
		p.updatedAt = now
		p.events = append(p.events, NewProductUpdatedEvent(p.id, now))
	}

	return nil
}

// Activate transitions the product to active status.
func (p *Product) Activate(now time.Time) error {
	if p.status == StatusArchived {
		return ErrProductArchived
	}
	if p.status == StatusActive {
		return ErrProductAlreadyActive
	}

	p.status = StatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, NewProductActivatedEvent(p.id, now))

	return nil
}

// Deactivate transitions the product to inactive status.
func (p *Product) Deactivate(now time.Time) error {
	if p.status != StatusActive {
		return ErrProductNotActive
	}

	p.status = StatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, NewProductDeactivatedEvent(p.id, now))

	return nil
}

// Archive archives the product, making it immutable.
func (p *Product) Archive(now time.Time) error {
	if p.status == StatusArchived {
		return ErrProductArchived
	}

	p.status = StatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)

	return nil
}

// ApplyDiscount applies a discount to the product.
func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != StatusActive {
		return ErrProductNotActive
	}
	if discount == nil || !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}

	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, NewDiscountAppliedEvent(p.id, discount.Percentage(), now))

	return nil
}

// RemoveDiscount removes the current discount from the product.
func (p *Product) RemoveDiscount(now time.Time) error {
	if p.discount == nil {
		return ErrNoDiscountApplied
	}

	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, NewDiscountRemovedEvent(p.id, now))

	return nil
}

// EffectivePrice calculates the effective price at the given time.
// If a valid discount is applied, it returns the discounted price; otherwise, the base price.
func (p *Product) EffectivePrice(now time.Time) *big.Rat {
	baseRat := p.basePrice.Rat()

	if p.discount == nil || !p.discount.IsValidAt(now) {
		return baseRat
	}

	// Calculate discount: effectivePrice = basePrice * (1 - percentage/100)
	discountFactor := new(big.Rat).SetFloat64(1.0 - p.discount.Percentage()/100.0)
	effectivePrice := new(big.Rat).Mul(baseRat, discountFactor)

	return effectivePrice
}
