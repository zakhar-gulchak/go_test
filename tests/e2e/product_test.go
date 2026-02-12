package e2e

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	database "cloud.google.com/go/spanner/admin/database/apiv1"
	databasepb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	instancepb "cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/iterator"

	"go_test_task/internal/app/product/domain"
	"go_test_task/internal/app/product/queries/get_product"
	"go_test_task/internal/app/product/queries/list_products"
	"go_test_task/internal/app/product/repo"
	"go_test_task/internal/app/product/usecases/activate_product"
	"go_test_task/internal/app/product/usecases/apply_discount"
	"go_test_task/internal/app/product/usecases/create_product"
	"go_test_task/internal/app/product/usecases/remove_discount"
	"go_test_task/internal/app/product/usecases/update_product"
	"go_test_task/internal/pkg/clock"
	"go_test_task/internal/pkg/committer"
)

const (
	projectID  = "test-project"
	instanceID = "test-instance"
)

var (
	testClient     *spanner.Client
	testDatabaseID string
)

type outboxEvent struct {
	EventID     string
	EventType   string
	AggregateID string
	Status      string
	CreatedAt   time.Time
}

type testEnv struct {
	client            *spanner.Client
	createProduct     *create_product.Interactor
	updateProduct     *update_product.Interactor
	activateProduct   *activate_product.Interactor
	deactivateProduct *activate_product.DeactivateInteractor
	applyDiscount     *apply_discount.Interactor
	removeDiscount    *remove_discount.Interactor
	getProduct        *get_product.Query
	listProducts      *list_products.Query
	clock             *clock.FakeClock
}

func TestMain(m *testing.M) {
	emulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")
	if emulatorHost == "" {
		fmt.Println("SPANNER_EMULATOR_HOST not set, skipping e2e tests")
		os.Exit(0)
	}

	ctx := context.Background()
	testDatabaseID = fmt.Sprintf("test-db-%d", time.Now().UnixNano())

	if err := setupTestDatabase(ctx); err != nil {
		fmt.Printf("Failed to setup test database: %v\n", err)
		os.Exit(1)
	}

	databasePath := fmt.Sprintf("projects/%s/instances/%s/databases/%s", projectID, instanceID, testDatabaseID)
	client, err := spanner.NewClient(ctx, databasePath)
	if err != nil {
		fmt.Printf("Failed to create Spanner client: %v\n", err)
		os.Exit(1)
	}
	testClient = client
	defer client.Close()

	exitCode := m.Run()

	if err := cleanupTestDatabase(ctx); err != nil {
		fmt.Printf("Warning: Failed to cleanup test database: %v\n", err)
	}

	os.Exit(exitCode)
}

func setupTestDatabase(ctx context.Context) error {
	instanceAdminClient, err := instance.NewInstanceAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create instance admin client: %w", err)
	}
	defer instanceAdminClient.Close()

	instancePath := fmt.Sprintf("projects/%s/instances/%s", projectID, instanceID)
	instanceOp, err := instanceAdminClient.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     fmt.Sprintf("projects/%s", projectID),
		InstanceId: instanceID,
		Instance: &instancepb.Instance{
			Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", projectID),
			DisplayName: "Test Instance",
			NodeCount:   1,
		},
	})
	if err != nil {
		fmt.Printf("Note: Instance creation returned: %v\n", err)
	} else {
		if _, err := instanceOp.Wait(ctx); err != nil {
			fmt.Printf("Note: Instance creation wait returned: %v\n", err)
		}
	}

	databaseAdminClient, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create database admin client: %w", err)
	}
	defer databaseAdminClient.Close()

	schema := []string{
		`CREATE TABLE products (
			product_id STRING(36) NOT NULL,
			name STRING(255) NOT NULL,
			description STRING(MAX),
			category STRING(100) NOT NULL,
			base_price_numerator INT64 NOT NULL,
			base_price_denominator INT64 NOT NULL,
			discount_percent NUMERIC,
			discount_start_date TIMESTAMP,
			discount_end_date TIMESTAMP,
			status STRING(20) NOT NULL,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL,
			archived_at TIMESTAMP,
		) PRIMARY KEY (product_id)`,
		`CREATE TABLE outbox_events (
			event_id STRING(36) NOT NULL,
			event_type STRING(100) NOT NULL,
			aggregate_id STRING(36) NOT NULL,
			payload JSON NOT NULL,
			status STRING(20) NOT NULL,
			created_at TIMESTAMP NOT NULL,
			processed_at TIMESTAMP,
		) PRIMARY KEY (event_id)`,
		`CREATE INDEX idx_outbox_status ON outbox_events(status, created_at)`,
		`CREATE INDEX idx_products_category ON products(category, status)`,
	}

	databaseOp, err := databaseAdminClient.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
		Parent:          instancePath,
		CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", testDatabaseID),
		ExtraStatements: schema,
	})
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	if _, err := databaseOp.Wait(ctx); err != nil {
		return fmt.Errorf("failed to wait for database creation: %w", err)
	}

	return nil
}

func cleanupTestDatabase(ctx context.Context) error {
	databaseAdminClient, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		return err
	}
	defer databaseAdminClient.Close()

	databasePath := fmt.Sprintf("projects/%s/instances/%s/databases/%s", projectID, instanceID, testDatabaseID)
	return databaseAdminClient.DropDatabase(ctx, &databasepb.DropDatabaseRequest{
		Database: databasePath,
	})
}

func setupTestEnv(t *testing.T, client *spanner.Client) *testEnv {
	fakeClock := &clock.FakeClock{FixedTime: time.Now().UTC().Truncate(time.Microsecond)}
	cm := committer.NewCommitter(client)
	productRepo := repo.NewProductRepo(client)
	outboxRepo := repo.NewOutboxRepo()
	readModel := repo.NewReadModel(client)

	return &testEnv{
		client:            client,
		createProduct:     create_product.NewInteractor(productRepo, outboxRepo, cm, fakeClock),
		updateProduct:     update_product.NewInteractor(productRepo, outboxRepo, cm, fakeClock),
		activateProduct:   activate_product.NewInteractor(productRepo, outboxRepo, cm, fakeClock),
		deactivateProduct: activate_product.NewDeactivateInteractor(productRepo, outboxRepo, cm, fakeClock),
		applyDiscount:     apply_discount.NewInteractor(productRepo, outboxRepo, cm, fakeClock),
		removeDiscount:    remove_discount.NewInteractor(productRepo, outboxRepo, cm, fakeClock),
		getProduct:        get_product.NewQuery(readModel),
		listProducts:      list_products.NewQuery(readModel),
		clock:             fakeClock,
	}
}

func getOutboxEvents(t *testing.T, client *spanner.Client, aggregateID string) []outboxEvent {
	ctx := context.Background()
	stmt := spanner.Statement{
		SQL: `SELECT event_id, event_type, aggregate_id, status, created_at
			  FROM outbox_events
			  WHERE aggregate_id = @aggregateID
			  ORDER BY created_at ASC`,
		Params: map[string]interface{}{
			"aggregateID": aggregateID,
		},
	}

	var events []outboxEvent
	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()

	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		require.NoError(t, err)

		var event outboxEvent
		err = row.Columns(
			&event.EventID,
			&event.EventType,
			&event.AggregateID,
			&event.Status,
			&event.CreatedAt,
		)
		require.NoError(t, err)
		events = append(events, event)
	}

	return events
}

// createAndGetProduct is a helper that creates a product and returns its ID.
func createAndGetProduct(t *testing.T, env *testEnv, name, category string, priceNum, priceDenom int64) string {
	ctx := context.Background()
	req := create_product.Request{
		Name:                 name,
		Description:          "test description",
		Category:             category,
		BasePriceNumerator:   priceNum,
		BasePriceDenominator: priceDenom,
	}
	productID, err := env.createProduct.Execute(ctx, req)
	require.NoError(t, err)
	require.NotEmpty(t, productID)
	return productID
}

func TestProductCreationFlow(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set")
	}

	env := setupTestEnv(t, testClient)
	ctx := context.Background()

	// Create a product
	req := create_product.Request{
		Name:                 "Test Product",
		Description:          "A test product",
		Category:             "electronics",
		BasePriceNumerator:   1999,
		BasePriceDenominator: 100,
	}

	productID, err := env.createProduct.Execute(ctx, req)
	require.NoError(t, err, "Product creation should succeed")
	require.NotEmpty(t, productID)

	// Query the product
	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err, "Should be able to query the product")
	require.NotNil(t, product)

	// Verify product fields
	assert.Equal(t, "Test Product", product.Name)
	assert.Equal(t, "A test product", product.Description)
	assert.Equal(t, "electronics", product.Category)
	assert.Equal(t, "draft", product.Status)
	assert.Equal(t, "19.99", product.BasePrice)
	assert.Equal(t, "19.99", product.EffectivePrice)

	// Verify outbox events
	events := getOutboxEvents(t, testClient, productID)
	require.Len(t, events, 1, "Should have exactly one outbox event")
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, productID, events[0].AggregateID)
}

func TestProductUpdateFlow(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set")
	}

	env := setupTestEnv(t, testClient)
	ctx := context.Background()

	productID := createAndGetProduct(t, env, "Original Product", "electronics", 5000, 100)

	// Update the product
	updatedName := "Updated Product"
	updatedCategory := "books"
	updateReq := update_product.Request{
		ProductID: productID,
		Name:      &updatedName,
		Category:  &updatedCategory,
	}
	err := env.updateProduct.Execute(ctx, updateReq)
	require.NoError(t, err, "Product update should succeed")

	// Query and verify updates
	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, product)

	assert.Equal(t, "Updated Product", product.Name)
	assert.Equal(t, "books", product.Category)
	assert.Equal(t, "test description", product.Description) // Should remain unchanged

	// Verify outbox events
	events := getOutboxEvents(t, testClient, productID)
	require.Len(t, events, 2, "Should have product.created and product.updated events")
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.updated", events[1].EventType)
}

func TestActivationDeactivationFlow(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set")
	}

	env := setupTestEnv(t, testClient)
	ctx := context.Background()

	productID := createAndGetProduct(t, env, "Test Product", "electronics", 10000, 100)

	// Activate the product
	err := env.activateProduct.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err, "Product activation should succeed")

	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "active", product.Status)

	// Deactivate the product
	err = env.deactivateProduct.Execute(ctx, activate_product.DeactivateRequest{ProductID: productID})
	require.NoError(t, err, "Product deactivation should succeed")

	product, err = env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "inactive", product.Status)

	// Verify outbox events
	events := getOutboxEvents(t, testClient, productID)
	require.Len(t, events, 3, "Should have created, activated, and deactivated events")
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.activated", events[1].EventType)
	assert.Equal(t, "product.deactivated", events[2].EventType)
}

func TestDiscountApplicationFlow(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set")
	}

	env := setupTestEnv(t, testClient)
	ctx := context.Background()

	// Create and activate a product with base price $100
	productID := createAndGetProduct(t, env, "Discountable Product", "electronics", 10000, 100)
	require.NoError(t, env.activateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	// Apply 20% discount
	now := env.clock.Now()
	err := env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:       productID,
		DiscountPercent: 20.0,
		StartDate:       now,
		EndDate:         now.Add(24 * time.Hour),
	})
	require.NoError(t, err, "Discount application should succeed")

	// Query and verify effective price is $80
	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, product)

	assert.Equal(t, "100.00", product.BasePrice)
	assert.Equal(t, "80.00", product.EffectivePrice, "Effective price should be 20%% off base price")
	assert.NotNil(t, product.DiscountPercent)
	assert.InDelta(t, 20.0, *product.DiscountPercent, 0.01)

	// Verify outbox events
	events := getOutboxEvents(t, testClient, productID)
	require.Len(t, events, 3, "Should have created, activated, and discount.applied events")
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.activated", events[1].EventType)
	assert.Equal(t, "discount.applied", events[2].EventType)
}

func TestRemoveDiscountFlow(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set")
	}

	env := setupTestEnv(t, testClient)
	ctx := context.Background()

	// Create, activate, and apply discount
	productID := createAndGetProduct(t, env, "Product with Discount", "electronics", 15000, 100)
	require.NoError(t, env.activateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	now := env.clock.Now()
	require.NoError(t, env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:       productID,
		DiscountPercent: 25.0,
		StartDate:       now,
		EndDate:         now.Add(48 * time.Hour),
	}))

	// Remove discount
	err := env.removeDiscount.Execute(ctx, remove_discount.Request{ProductID: productID})
	require.NoError(t, err, "Discount removal should succeed")

	// Query and verify effective price equals base price
	product, err := env.getProduct.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, product)

	assert.Equal(t, "150.00", product.BasePrice)
	assert.Equal(t, "150.00", product.EffectivePrice, "Effective price should equal base price after discount removal")
	assert.Nil(t, product.DiscountPercent)

	// Verify outbox events
	events := getOutboxEvents(t, testClient, productID)
	require.Len(t, events, 4, "Should have created, activated, discount.applied, and discount.removed events")
	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.activated", events[1].EventType)
	assert.Equal(t, "discount.applied", events[2].EventType)
	assert.Equal(t, "discount.removed", events[3].EventType)
}

func TestBusinessRuleValidation(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set")
	}

	env := setupTestEnv(t, testClient)
	ctx := context.Background()

	t.Run("Cannot apply discount to draft product", func(t *testing.T) {
		productID := createAndGetProduct(t, env, "Draft Product", "electronics", 5000, 100)

		now := env.clock.Now()
		err := env.applyDiscount.Execute(ctx, apply_discount.Request{
			ProductID:       productID,
			DiscountPercent: 10.0,
			StartDate:       now,
			EndDate:         now.Add(24 * time.Hour),
		})
		assert.ErrorIs(t, err, domain.ErrProductNotActive, "Should not allow discount on draft product")
	})

	t.Run("Cannot activate already active product", func(t *testing.T) {
		productID := createAndGetProduct(t, env, "Active Product", "electronics", 5000, 100)
		require.NoError(t, env.activateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

		err := env.activateProduct.Execute(ctx, activate_product.Request{ProductID: productID})
		assert.ErrorIs(t, err, domain.ErrProductAlreadyActive, "Should not allow activating already active product")
	})

	t.Run("Cannot deactivate non-active product", func(t *testing.T) {
		productID := createAndGetProduct(t, env, "Draft Product", "electronics", 5000, 100)

		err := env.deactivateProduct.Execute(ctx, activate_product.DeactivateRequest{ProductID: productID})
		assert.ErrorIs(t, err, domain.ErrProductNotActive, "Should not allow deactivating non-active product")
	})

	t.Run("Cannot remove discount when none applied", func(t *testing.T) {
		productID := createAndGetProduct(t, env, "Product Without Discount", "electronics", 5000, 100)

		err := env.removeDiscount.Execute(ctx, remove_discount.Request{ProductID: productID})
		assert.ErrorIs(t, err, domain.ErrNoDiscountApplied, "Should not allow removing non-existent discount")
	})
}

func TestOutboxEventCreation(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set")
	}

	env := setupTestEnv(t, testClient)
	ctx := context.Background()

	productID := createAndGetProduct(t, env, "Event Test Product", "electronics", 8000, 100)

	// Activate the product
	require.NoError(t, env.activateProduct.Execute(ctx, activate_product.Request{ProductID: productID}))

	// Apply discount
	now := env.clock.Now()
	require.NoError(t, env.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:       productID,
		DiscountPercent: 15.0,
		StartDate:       now,
		EndDate:         now.Add(72 * time.Hour),
	}))

	// Query outbox events
	events := getOutboxEvents(t, testClient, productID)
	require.Len(t, events, 3, "Should have exactly 3 outbox events")

	assert.Equal(t, "product.created", events[0].EventType)
	assert.Equal(t, "product.activated", events[1].EventType)
	assert.Equal(t, "discount.applied", events[2].EventType)

	for _, event := range events {
		assert.Equal(t, productID, event.AggregateID)
		assert.NotEmpty(t, event.EventID)
	}
}

func TestListProductsQuery(t *testing.T) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("SPANNER_EMULATOR_HOST not set")
	}

	env := setupTestEnv(t, testClient)
	ctx := context.Background()

	// Use a unique category to isolate this test
	uniqueCategory := fmt.Sprintf("cat-%s", uuid.New().String()[:8])

	createAndGetProduct(t, env, "Laptop", uniqueCategory, 100000, 100)
	createAndGetProduct(t, env, "Phone", uniqueCategory, 50000, 100)
	createAndGetProduct(t, env, "Go Programming", "books", 3999, 100)

	// Test filtering by unique category
	result, err := env.listProducts.Execute(ctx, list_products.Request{
		Category: uniqueCategory,
		Limit:    10,
		Offset:   0,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 2, result.Total, "Should have exactly 2 products in the unique category")
	assert.Len(t, result.Products, 2)

	for _, product := range result.Products {
		assert.Equal(t, uniqueCategory, product.Category)
	}
}
