build:
	@mkdir -p ./bin
	@go build -o ./bin/main ./cmd/server/main.go

run:build
	@./bin/main

dev:
	@go run -race ./cmd/server/

test:
	@go test ./... -v
