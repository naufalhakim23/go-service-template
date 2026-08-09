.PHONY: start test test-race build tidy clean db-up db-down

start:
	go run .

test:
	go test ./...

test-race:
	go test -race -count=1 ./...

build:
	go build -o bin/service .

tidy:
	go mod tidy

clean:
	rm -rf bin

db-up:
	docker compose up -d postgres

db-down:
	docker compose down -v
