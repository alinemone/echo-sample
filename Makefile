# Development targets. The go.work file wires the local backbone modules.

.PHONY: run-api run-worker run-scheduler build test test-integration lint tidy migrate-up migrate-down docker-build rename

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker

run-scheduler:
	go run ./cmd/scheduler

build:
	go build ./...

test:
	go test -race ./...

# Needs a live PostgreSQL, e.g.:
#   make test-integration ORM_TEST_DSN=postgres://postgres:postgres@localhost:5432/app_test?sslmode=disable
test-integration:
	ORM_TEST_DSN=$(ORM_TEST_DSN) go test ./...

lint:
	golangci-lint run

# go mod tidy -e tolerates the not-yet-published backbone modules (they are
# resolved by go.work). Drop the -e once backbone is on a git host.
tidy:
	go mod tidy -e

migrate-up:
	migrate -path internal/database/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path internal/database/migrations -database "$(DATABASE_URL)" down 1

# Build from the parent directory so the local backbone modules are in the
# docker context (pre-publish workflow, see Dockerfile).
docker-build:
	cd .. && docker build -f go-service-template/Dockerfile -t $(or $(IMAGE),go-service-template) .

# Copy the template into a new service:
#   make rename NAME=my-service            (run inside the copied directory)
rename:
	@test -n "$(NAME)" || (echo "usage: make rename NAME=my-service" && exit 1)
	grep -rl "go-service-template" --include="*.go" --include="go.mod" --include=".env.example" . | \
		xargs sed -i "s/go-service-template/$(NAME)/g"
	@echo "renamed module and app to $(NAME)"
