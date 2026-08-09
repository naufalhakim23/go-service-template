.PHONY: start test test-race build tidy clean db-up db-down generate generate-check

start:
	go run .

generate:
	go tool oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml

# CI target: fails when the committed generated code no longer matches the spec.
# status, not diff, so staged and untracked drift is caught too.
generate-check: generate
	@test -z "$$(git status --porcelain -- internal/app/api/openapi.gen.go)" || { \
		echo "internal/app/api/openapi.gen.go is out of date, run: make generate"; \
		git --no-pager diff -- internal/app/api/openapi.gen.go; \
		exit 1; \
	}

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
