package domain

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProduct(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)

	t.Run("creates product with draft status and emits ProductCreatedEvent", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)

		require.NoError(t, err)
		require.NotNil(t, product)

		assert.Equal(t, "prod-1", product.ID())
		assert.Equal(t, "Laptop", product.Name())
		assert.Equal(t, "Gaming laptop", product.Description())
		assert.Equal(t, "Electronics", product.Category())
		assert.Equal(t, basePrice, product.BasePrice())
		assert.Nil(t, product.Discount())
		assert.Equal(t, StatusDraft, product.Status())
		assert.Equal(t, now, product.CreatedAt())
		assert.Equal(t, now, product.UpdatedAt())
		assert.Nil(t, product.ArchivedAt())

		// Check event emission
		events := product.DomainEvents()
		require.Len(t, events, 1)
		event, ok := events[0].(*ProductCreatedEvent)
		require.True(t, ok)
		assert.Equal(t, "product.created", event.EventType())
		assert.Equal(t, "prod-1", event.AggregateID())
		assert.Equal(t, "Laptop", event.Name())
		assert.Equal(t, "Electronics", event.Category())
		assert.Equal(t, now, event.OccurredAt())
	})

	t.Run("validates name is not empty", func(t *testing.T) {
		product, err := NewProduct("prod-1", "", "Description", "Electronics", basePrice, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrEmptyProductName)
		assert.Nil(t, product)
	})

	t.Run("validates category is not empty", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Description", "", basePrice, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrEmptyProductCategory)
		assert.Nil(t, product)
	})

	t.Run("validates price is not nil", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Description", "Electronics", nil, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidPrice)
		assert.Nil(t, product)
	})
}

func TestProduct_Update(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)

	t.Run("updates name and marks field dirty", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		product.ClearEvents()
		newName := "Gaming Laptop Pro"
		laterTime := now.Add(1 * time.Hour)

		err = product.Update(&newName, nil, nil, laterTime)

		require.NoError(t, err)
		assert.Equal(t, "Gaming Laptop Pro", product.Name())
		assert.Equal(t, laterTime, product.UpdatedAt())
		assert.True(t, product.Changes().Dirty(FieldName))
		assert.False(t, product.Changes().Dirty(FieldDescription))
		assert.False(t, product.Changes().Dirty(FieldCategory))

		// Check event emission
		events := product.DomainEvents()
		require.Len(t, events, 1)
		event, ok := events[0].(*ProductUpdatedEvent)
		require.True(t, ok)
		assert.Equal(t, "product.updated", event.EventType())
		assert.Equal(t, "prod-1", event.AggregateID())
	})

	t.Run("updates description and marks field dirty", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		product.ClearEvents()
		newDesc := "High-performance gaming laptop"
		laterTime := now.Add(1 * time.Hour)

		err = product.Update(nil, &newDesc, nil, laterTime)

		require.NoError(t, err)
		assert.Equal(t, "High-performance gaming laptop", product.Description())
		assert.True(t, product.Changes().Dirty(FieldDescription))
		assert.False(t, product.Changes().Dirty(FieldName))
	})

	t.Run("updates category and marks field dirty", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		product.ClearEvents()
		newCat := "Computers"
		laterTime := now.Add(1 * time.Hour)

		err = product.Update(nil, nil, &newCat, laterTime)

		require.NoError(t, err)
		assert.Equal(t, "Computers", product.Category())
		assert.True(t, product.Changes().Dirty(FieldCategory))
	})

	t.Run("updates multiple fields at once", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		product.ClearEvents()
		newName := "Gaming Laptop Pro"
		newDesc := "Ultimate gaming experience"
		newCat := "Computers"
		laterTime := now.Add(1 * time.Hour)

		err = product.Update(&newName, &newDesc, &newCat, laterTime)

		require.NoError(t, err)
		assert.Equal(t, "Gaming Laptop Pro", product.Name())
		assert.Equal(t, "Ultimate gaming experience", product.Description())
		assert.Equal(t, "Computers", product.Category())
		assert.True(t, product.Changes().Dirty(FieldName))
		assert.True(t, product.Changes().Dirty(FieldDescription))
		assert.True(t, product.Changes().Dirty(FieldCategory))
	})

	t.Run("with nil fields doesn't change them", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		product.ClearEvents()
		laterTime := now.Add(1 * time.Hour)

		err = product.Update(nil, nil, nil, laterTime)

		require.NoError(t, err)
		assert.Equal(t, "Laptop", product.Name())
		assert.Equal(t, "Gaming laptop", product.Description())
		assert.Equal(t, "Electronics", product.Category())
		// No fields should be dirty
		assert.False(t, product.Changes().Dirty(FieldName))
		assert.False(t, product.Changes().Dirty(FieldDescription))
		assert.False(t, product.Changes().Dirty(FieldCategory))
		// No event should be emitted
		assert.Len(t, product.DomainEvents(), 0)
	})

	t.Run("with same values doesn't emit event", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		product.ClearEvents()
		sameName := "Laptop"
		laterTime := now.Add(1 * time.Hour)

		err = product.Update(&sameName, nil, nil, laterTime)

		require.NoError(t, err)
		assert.Len(t, product.DomainEvents(), 0)
	})

	t.Run("validates name is not empty", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		emptyName := ""
		err = product.Update(&emptyName, nil, nil, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrEmptyProductName)
		assert.Equal(t, "Laptop", product.Name()) // Name should remain unchanged
	})

	t.Run("validates category is not empty", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		emptyCat := ""
		err = product.Update(nil, nil, &emptyCat, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrEmptyProductCategory)
		assert.Equal(t, "Electronics", product.Category()) // Category should remain unchanged
	})

	t.Run("fails when product is archived", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Archive(now)
		require.NoError(t, err)

		newName := "New Name"
		err = product.Update(&newName, nil, nil, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductArchived)
	})
}

func TestProduct_Activate(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)

	t.Run("activates product from draft status", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)
		product.ClearEvents()

		laterTime := now.Add(1 * time.Hour)
		err = product.Activate(laterTime)

		require.NoError(t, err)
		assert.Equal(t, StatusActive, product.Status())
		assert.Equal(t, laterTime, product.UpdatedAt())
		assert.True(t, product.Changes().Dirty(FieldStatus))

		// Check event emission
		events := product.DomainEvents()
		require.Len(t, events, 1)
		event, ok := events[0].(*ProductActivatedEvent)
		require.True(t, ok)
		assert.Equal(t, "product.activated", event.EventType())
		assert.Equal(t, "prod-1", event.AggregateID())
	})

	t.Run("activates product from inactive status", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		// Activate then deactivate
		err = product.Activate(now)
		require.NoError(t, err)
		err = product.Deactivate(now.Add(1 * time.Hour))
		require.NoError(t, err)
		product.ClearEvents()

		laterTime := now.Add(2 * time.Hour)
		err = product.Activate(laterTime)

		require.NoError(t, err)
		assert.Equal(t, StatusActive, product.Status())
	})

	t.Run("fails when product is already active", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		err = product.Activate(now.Add(1 * time.Hour))

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductAlreadyActive)
	})

	t.Run("fails when product is archived", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Archive(now)
		require.NoError(t, err)

		err = product.Activate(now.Add(1 * time.Hour))

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductArchived)
	})
}

func TestProduct_Deactivate(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)

	t.Run("deactivates active product", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)
		product.ClearEvents()

		laterTime := now.Add(1 * time.Hour)
		err = product.Deactivate(laterTime)

		require.NoError(t, err)
		assert.Equal(t, StatusInactive, product.Status())
		assert.Equal(t, laterTime, product.UpdatedAt())
		assert.True(t, product.Changes().Dirty(FieldStatus))

		// Check event emission
		events := product.DomainEvents()
		require.Len(t, events, 1)
		event, ok := events[0].(*ProductDeactivatedEvent)
		require.True(t, ok)
		assert.Equal(t, "product.deactivated", event.EventType())
		assert.Equal(t, "prod-1", event.AggregateID())
	})

	t.Run("fails when product is not active (draft)", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Deactivate(now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductNotActive)
	})

	t.Run("fails when product is not active (inactive)", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)
		err = product.Deactivate(now.Add(1 * time.Hour))
		require.NoError(t, err)

		err = product.Deactivate(now.Add(2 * time.Hour))

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductNotActive)
	})

	t.Run("fails when product is archived", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Archive(now)
		require.NoError(t, err)

		err = product.Deactivate(now.Add(1 * time.Hour))

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductNotActive)
	})
}

func TestProduct_Archive(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)

	t.Run("archives product and sets archivedAt", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)
		product.ClearEvents()

		laterTime := now.Add(1 * time.Hour)
		err = product.Archive(laterTime)

		require.NoError(t, err)
		assert.Equal(t, StatusArchived, product.Status())
		assert.Equal(t, laterTime, product.UpdatedAt())
		require.NotNil(t, product.ArchivedAt())
		assert.Equal(t, laterTime, *product.ArchivedAt())
		assert.True(t, product.Changes().Dirty(FieldStatus))
		assert.True(t, product.Changes().Dirty(FieldArchivedAt))
	})

	t.Run("archives active product", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		err = product.Archive(now.Add(1 * time.Hour))

		require.NoError(t, err)
		assert.Equal(t, StatusArchived, product.Status())
	})

	t.Run("fails when product is already archived", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Archive(now)
		require.NoError(t, err)

		err = product.Archive(now.Add(1 * time.Hour))

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductArchived)
	})
}

func TestProduct_ApplyDiscount(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)
	start := now
	end := now.Add(7 * 24 * time.Hour)

	t.Run("applies discount on active product", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)
		product.ClearEvents()

		discount, err := NewDiscount(20.0, start, end)
		require.NoError(t, err)

		laterTime := now.Add(1 * time.Hour)
		err = product.ApplyDiscount(discount, laterTime)

		require.NoError(t, err)
		assert.Equal(t, discount, product.Discount())
		assert.Equal(t, laterTime, product.UpdatedAt())
		assert.True(t, product.Changes().Dirty(FieldDiscount))

		// Check event emission
		events := product.DomainEvents()
		require.Len(t, events, 1)
		event, ok := events[0].(*DiscountAppliedEvent)
		require.True(t, ok)
		assert.Equal(t, "discount.applied", event.EventType())
		assert.Equal(t, "prod-1", event.AggregateID())
		assert.Equal(t, 20.0, event.Percentage())
	})

	t.Run("replaces existing discount", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		discount1, err := NewDiscount(20.0, start, end)
		require.NoError(t, err)
		err = product.ApplyDiscount(discount1, now)
		require.NoError(t, err)

		discount2, err := NewDiscount(30.0, start, end)
		require.NoError(t, err)
		err = product.ApplyDiscount(discount2, now.Add(1*time.Hour))

		require.NoError(t, err)
		assert.Equal(t, discount2, product.Discount())
		assert.Equal(t, 30.0, product.Discount().Percentage())
	})

	t.Run("fails on non-active product (draft)", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		discount, err := NewDiscount(20.0, start, end)
		require.NoError(t, err)

		err = product.ApplyDiscount(discount, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductNotActive)
		assert.Nil(t, product.Discount())
	})

	t.Run("fails on non-active product (inactive)", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)
		err = product.Deactivate(now.Add(1 * time.Hour))
		require.NoError(t, err)

		discount, err := NewDiscount(20.0, start, end)
		require.NoError(t, err)

		err = product.ApplyDiscount(discount, now.Add(2*time.Hour))

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrProductNotActive)
	})

	t.Run("fails when discount is nil", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		err = product.ApplyDiscount(nil, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidDiscountPeriod)
	})

	t.Run("fails when discount is not valid at current time", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		futureStart := now.Add(7 * 24 * time.Hour)
		futureEnd := now.Add(14 * 24 * time.Hour)
		discount, err := NewDiscount(20.0, futureStart, futureEnd)
		require.NoError(t, err)

		err = product.ApplyDiscount(discount, now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidDiscountPeriod)
	})
}

func TestProduct_RemoveDiscount(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)
	start := now
	end := now.Add(7 * 24 * time.Hour)

	t.Run("removes existing discount", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		discount, err := NewDiscount(20.0, start, end)
		require.NoError(t, err)
		err = product.ApplyDiscount(discount, now)
		require.NoError(t, err)
		product.ClearEvents()

		laterTime := now.Add(1 * time.Hour)
		err = product.RemoveDiscount(laterTime)

		require.NoError(t, err)
		assert.Nil(t, product.Discount())
		assert.Equal(t, laterTime, product.UpdatedAt())
		assert.True(t, product.Changes().Dirty(FieldDiscount))

		// Check event emission
		events := product.DomainEvents()
		require.Len(t, events, 1)
		event, ok := events[0].(*DiscountRemovedEvent)
		require.True(t, ok)
		assert.Equal(t, "discount.removed", event.EventType())
		assert.Equal(t, "prod-1", event.AggregateID())
	})

	t.Run("fails when no discount is applied", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		err = product.RemoveDiscount(now)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrNoDiscountApplied)
	})

	t.Run("fails when called twice", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		discount, err := NewDiscount(20.0, start, end)
		require.NoError(t, err)
		err = product.ApplyDiscount(discount, now)
		require.NoError(t, err)

		err = product.RemoveDiscount(now.Add(1 * time.Hour))
		require.NoError(t, err)

		err = product.RemoveDiscount(now.Add(2 * time.Hour))

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrNoDiscountApplied)
	})
}

func TestProduct_EffectivePrice(t *testing.T) {
	now := time.Now()
	start := now
	end := now.Add(7 * 24 * time.Hour)

	t.Run("returns base price without discount", func(t *testing.T) {
		basePrice := NewMoney(10000, 100) // $100.00
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		effectivePrice := product.EffectivePrice(now)

		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("calculates discounted price correctly", func(t *testing.T) {
		basePrice := NewMoney(10000, 100) // $100.00
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		discount, err := NewDiscount(20.0, start, end) // 20% off
		require.NoError(t, err)
		err = product.ApplyDiscount(discount, now)
		require.NoError(t, err)

		effectivePrice := product.EffectivePrice(now)

		// 100 * (1 - 0.20) = 80
		expectedFloat, _ := effectivePrice.Float64()
		assert.InDelta(t, 80.0, expectedFloat, 0.01)
	})

	t.Run("returns base price when discount is expired", func(t *testing.T) {
		basePrice := NewMoney(10000, 100) // $100.00
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		discount, err := NewDiscount(20.0, start, end)
		require.NoError(t, err)
		err = product.ApplyDiscount(discount, now)
		require.NoError(t, err)

		// Check price after discount expires
		afterEnd := end.Add(1 * time.Hour)
		effectivePrice := product.EffectivePrice(afterEnd)

		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("returns base price when discount not yet started", func(t *testing.T) {
		basePrice := NewMoney(10000, 100) // $100.00
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		futureStart := now.Add(7 * 24 * time.Hour)
		futureEnd := now.Add(14 * 24 * time.Hour)
		discount, err := NewDiscount(20.0, futureStart, futureEnd)
		require.NoError(t, err)

		// Manually set discount to test pricing logic (bypassing validation)
		reconstituted := Reconstitute(
			product.ID(),
			product.Name(),
			product.Description(),
			product.Category(),
			product.BasePrice(),
			discount,
			StatusActive,
			product.CreatedAt(),
			product.UpdatedAt(),
			nil,
		)

		effectivePrice := reconstituted.EffectivePrice(now)

		expected := new(big.Rat).SetFrac64(10000, 100)
		assert.Equal(t, expected, effectivePrice)
	})

	t.Run("calculates 50% discount correctly", func(t *testing.T) {
		basePrice := NewMoney(10000, 100) // $100.00
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		discount, err := NewDiscount(50.0, start, end)
		require.NoError(t, err)
		err = product.ApplyDiscount(discount, now)
		require.NoError(t, err)

		effectivePrice := product.EffectivePrice(now)

		// 100 * (1 - 0.50) = 50
		expected := new(big.Rat).SetFrac64(5000, 100)
		assert.Equal(t, expected, effectivePrice)
	})
}

func TestProduct_Reconstitute(t *testing.T) {
	now := time.Now()
	archivedAt := now.Add(1 * time.Hour)
	basePrice := NewMoney(1999, 100)
	discount, err := NewDiscount(20.0, now, now.Add(7*24*time.Hour))
	require.NoError(t, err)

	t.Run("creates product without emitting events", func(t *testing.T) {
		product := Reconstitute(
			"prod-1",
			"Laptop",
			"Gaming laptop",
			"Electronics",
			basePrice,
			discount,
			StatusActive,
			now,
			now,
			nil,
		)

		require.NotNil(t, product)
		assert.Equal(t, "prod-1", product.ID())
		assert.Equal(t, "Laptop", product.Name())
		assert.Equal(t, "Gaming laptop", product.Description())
		assert.Equal(t, "Electronics", product.Category())
		assert.Equal(t, basePrice, product.BasePrice())
		assert.Equal(t, discount, product.Discount())
		assert.Equal(t, StatusActive, product.Status())
		assert.Equal(t, now, product.CreatedAt())
		assert.Equal(t, now, product.UpdatedAt())
		assert.Nil(t, product.ArchivedAt())

		// No events should be emitted
		assert.Len(t, product.DomainEvents(), 0)
	})

	t.Run("creates archived product", func(t *testing.T) {
		product := Reconstitute(
			"prod-1",
			"Laptop",
			"Gaming laptop",
			"Electronics",
			basePrice,
			nil,
			StatusArchived,
			now,
			archivedAt,
			&archivedAt,
		)

		require.NotNil(t, product)
		assert.Equal(t, StatusArchived, product.Status())
		require.NotNil(t, product.ArchivedAt())
		assert.Equal(t, archivedAt, *product.ArchivedAt())
	})

	t.Run("creates product without discount", func(t *testing.T) {
		product := Reconstitute(
			"prod-1",
			"Laptop",
			"Gaming laptop",
			"Electronics",
			basePrice,
			nil,
			StatusDraft,
			now,
			now,
			nil,
		)

		require.NotNil(t, product)
		assert.Nil(t, product.Discount())
	})
}

func TestProduct_ChangeTracking(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)

	t.Run("tracks multiple field changes", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		newName := "New Name"
		err = product.Update(&newName, nil, nil, now)
		require.NoError(t, err)

		err = product.Activate(now)
		require.NoError(t, err)

		dirtyFields := product.Changes().DirtyFields()
		assert.Contains(t, dirtyFields, FieldName)
		assert.Contains(t, dirtyFields, FieldStatus)
		assert.Len(t, dirtyFields, 2)
	})
}

func TestProduct_ClearEvents(t *testing.T) {
	now := time.Now()
	basePrice := NewMoney(1999, 100)

	t.Run("clears all domain events", func(t *testing.T) {
		product, err := NewProduct("prod-1", "Laptop", "Gaming laptop", "Electronics", basePrice, now)
		require.NoError(t, err)

		assert.Len(t, product.DomainEvents(), 1)

		product.ClearEvents()

		assert.Len(t, product.DomainEvents(), 0)
	})
}
