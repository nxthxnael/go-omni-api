.PHONY: lint

lint:
	@./bin/golangci-lint run ./...
