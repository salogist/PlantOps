DATABASE_URL ?= postgres://plantops:plantops_secret_password@localhost:5432/plantops_dev?sslmode=disable
TEST_DATABASE_URL ?= postgres://plantops:plantops_secret_password@localhost:5432/plantops_test?sslmode=disable
export DATABASE_URL
export TEST_DATABASE_URL

.PHONY: all build test test-race vet lint migrate-up migrate-down migrate-status run generate clean docker-build web-dev web-build

all: build test

build:
	@mkdir -p bin
	go build -o bin/api cmd/api/main.go
	go build -o bin/migrate cmd/migrate/main.go
	go build -o bin/worker cmd/worker/main.go

test:
	go test -v ./...

test-race:
	go test -race -v ./...

vet:
	go vet ./...

generate:
	sqlc generate

migrate-up:
	go run cmd/migrate/main.go up

migrate-down:
	go run cmd/migrate/main.go down

migrate-status:
	go run cmd/migrate/main.go status

run: build
	./bin/api

run-worker: build
	./bin/worker

seed:
	go run cmd/seed/main.go

docker-build:
	docker build -t plantops:latest .

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

clean:
	rm -rf bin web/dist
