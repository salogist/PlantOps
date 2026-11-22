.PHONY: all build test test-race vet lint migrate-up migrate-down migrate-status run generate clean docker-build

all: build test

build:
	@mkdir -p bin
	go build -o bin/api cmd/api/main.go
	go build -o bin/migrate cmd/migrate/main.go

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

docker-build:
	docker build -t plantops:latest .

clean:
	rm -rf bin
