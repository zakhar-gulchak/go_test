.PHONY: proto migrate test run

SPANNER_EMULATOR_HOST ?= localhost:9010
SPANNER_PROJECT ?= test-project
SPANNER_INSTANCE ?= test-instance
SPANNER_DATABASE ?= test-db

proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		-I . \
		-I /opt/homebrew/include \
		proto/product/v1/product_service.proto

migrate:
	SPANNER_EMULATOR_HOST=$(SPANNER_EMULATOR_HOST) go run cmd/server/main.go -migrate

test:
	SPANNER_EMULATOR_HOST=$(SPANNER_EMULATOR_HOST) go test ./... -v -count=1

run:
	SPANNER_EMULATOR_HOST=$(SPANNER_EMULATOR_HOST) go run cmd/server/main.go \
		-project=$(SPANNER_PROJECT) \
		-instance=$(SPANNER_INSTANCE) \
		-database=$(SPANNER_DATABASE)
