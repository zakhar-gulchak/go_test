package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"cloud.google.com/go/spanner"
	database "cloud.google.com/go/spanner/admin/database/apiv1"
	databasepb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	instancepb "cloud.google.com/go/spanner/admin/instance/apiv1/instancepb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"go_test_task/internal/pkg/clock"
	"go_test_task/internal/services"
	productv1 "go_test_task/proto/product/v1"
)

func main() {
	project := flag.String("project", "test-project", "GCP project ID")
	inst := flag.String("instance", "test-instance", "Spanner instance ID")
	db := flag.String("database", "test-db", "Spanner database name")
	port := flag.String("port", "50051", "gRPC server port")
	migrate := flag.Bool("migrate", false, "Run migrations and exit")
	flag.Parse()

	ctx := context.Background()
	dbPath := fmt.Sprintf("projects/%s/instances/%s/databases/%s", *project, *inst, *db)

	if *migrate {
		if err := runMigrations(ctx, *project, *inst, *db); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
		log.Println("migrations applied successfully")
		return
	}

	client, err := spanner.NewClient(ctx, dbPath)
	if err != nil {
		log.Fatalf("failed to create spanner client: %v", err)
	}
	defer client.Close()

	container := services.NewContainer(client, clock.RealClock{})

	server := grpc.NewServer()
	productv1.RegisterProductServiceServer(server, container.Handler)
	reflection.Register(server)

	lis, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Printf("gRPC server listening on :%s", *port)
	if err := server.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func runMigrations(ctx context.Context, project, inst, db string) error {
	instanceAdmin, err := instance.NewInstanceAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("create instance admin client: %w", err)
	}
	defer instanceAdmin.Close()

	// Create instance if it doesn't exist (for emulator)
	instancePath := fmt.Sprintf("projects/%s/instances/%s", project, inst)
	_, err = instanceAdmin.GetInstance(ctx, &instancepb.GetInstanceRequest{Name: instancePath})
	if err != nil {
		op, err := instanceAdmin.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
			Parent:     fmt.Sprintf("projects/%s", project),
			InstanceId: inst,
			Instance: &instancepb.Instance{
				Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", project),
				DisplayName: inst,
				NodeCount:   1,
			},
		})
		if err != nil {
			return fmt.Errorf("create instance: %w", err)
		}
		if _, err := op.Wait(ctx); err != nil {
			return fmt.Errorf("wait for instance creation: %w", err)
		}
		log.Println("instance created")
	}

	dbAdmin, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("create database admin client: %w", err)
	}
	defer dbAdmin.Close()

	// Read migration file
	migrationSQL, err := os.ReadFile("migrations/001_initial_schema.sql")
	if err != nil {
		return fmt.Errorf("read migration file: %w", err)
	}

	// Parse statements (split on semicolons, skip empty)
	var statements []string
	for _, stmt := range strings.Split(string(migrationSQL), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt != "" {
			statements = append(statements, stmt)
		}
	}

	// Create database with DDL statements
	dbPath := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, inst, db)
	_, err = dbAdmin.GetDatabase(ctx, &databasepb.GetDatabaseRequest{Name: dbPath})
	if err != nil {
		op, err := dbAdmin.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
			Parent:          instancePath,
			CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", db),
			ExtraStatements: statements,
		})
		if err != nil {
			return fmt.Errorf("create database: %w", err)
		}
		if _, err := op.Wait(ctx); err != nil {
			return fmt.Errorf("wait for database creation: %w", err)
		}
		log.Println("database created with schema")
	} else {
		// Database exists, update schema
		op, err := dbAdmin.UpdateDatabaseDdl(ctx, &databasepb.UpdateDatabaseDdlRequest{
			Database:   dbPath,
			Statements: statements,
		})
		if err != nil {
			return fmt.Errorf("update database ddl: %w", err)
		}
		if err := op.Wait(ctx); err != nil {
			log.Printf("schema update (may already exist): %v", err)
		} else {
			log.Println("schema updated")
		}
	}

	return nil
}
