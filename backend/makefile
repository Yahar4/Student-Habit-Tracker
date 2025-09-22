include .env
export

# Project configuration
PROJECT_NAME := travel_planner
CMD_PATH := cmd/travel_planner/main.go
BINARY_NAME := $(PROJECT_NAME)
VERSION := 1.0.0

# Go variables
GO := go
GOBUILD := $(GO) build
GOCLEAN := $(GO) clean
GOTEST := $(GO) test
GOMOD := $(GO) mod

# Migration configuration
MIGRATION_PATH := ./database/migrations
DSN := $(DSN)

# Build flags
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

db-status:
	@GOOSE_DRIVER=postgres GOOSE_DBSTRING=$(DSN) goose -dir=$(MIGRATION_PATH) status

db-up:
	@GOOSE_DRIVER=postgres GOOSE_DBSTRING=$(DSN) goose -dir=$(MIGRATION_PATH) up

db-down:
	@GOOSE_DRIVER=postgres GOOSE_DBSTRING=$(DSN) goose -dir=$(MIGRATION_PATH) down

db-reset:
	@GOOSE_DRIVER=postgres GOOSE_DBSTRING=$(DSN) goose -dir=$(MIGRATION_PATH) reset

db-create:
	@echo "Enter migration name: " && read name && \
	GOOSE_DRIVER=postgres GOOSE_DBSTRING=$(DSN) goose -dir=$(MIGRATION_PATH) create "$$name" sql

build-app:
	docker-compose up -d --build
