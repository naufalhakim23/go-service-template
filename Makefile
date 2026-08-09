.PHONY: start test test-race build tidy clean db-up db-down generate generate-check

start:
	go run .

generate:
	go tool oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml

# CI target: fails when the committed generated code no longer matches the spec.
generate-check: generate
	git diff --exit-code -- internal/app/api/openapi.gen.go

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
