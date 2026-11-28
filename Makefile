.PHONY: check fmt cover benchmark-latency

# Run every check. GitHub runs this same command on each push.
# Prints only short step names, plus details when something fails.
check:
	@echo "==> database"
	@[ -n "$$DATABASE_URL" ] || { echo "DATABASE_URL is not set (see README: Database)"; exit 1; }
	@psql "$$DATABASE_URL" -qtAc 'select 1' > /dev/null || { echo "Cannot reach the database at DATABASE_URL (see README: Database)"; exit 1; }
	@echo "==> format"
	@out=$$(gofmt -l $$(go list -f '{{.Dir}}' ./...)); \
		if [ -n "$$out" ]; then echo "Not formatted (fix with: make fmt):"; echo "$$out"; exit 1; fi
	@echo "==> go.mod tidy"
	@go mod tidy -diff
	@echo "==> sqlc up to date"
	@go tool -modfile=tools.mod sqlc diff || { echo "Generated code is out of date (fix with: go tool -modfile=tools.mod sqlc generate)"; exit 1; }
	@echo "==> lint (includes go vet)"
	@golangci-lint run ./...
	@echo "==> test"
	@go test -race -cover ./...
	@echo "All checks passed."

# Format all Go files in place.
fmt:
	go fmt ./...

# Coverage report: prints the total, and writes coverage.html (open it to see which lines tests run).
cover:
	@go test -coverprofile=coverage.out ./... > /dev/null
	@go tool cover -func=coverage.out | tail -1
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Wrote coverage.html"

# Latency under load: builds and starts the server, then k6 plays many games at once (see load/play.js).
# Needs k6 (brew install k6) and a free port 8080. Prints latency percentiles at the end. Server log: bin/server.log.
benchmark-latency:
	@command -v k6 > /dev/null || { echo "k6 is not installed (brew install k6)"; exit 1; }
	@if curl -s -o /dev/null localhost:8080; then echo "Port 8080 is in use. Stop the server running there first."; exit 1; fi
	@go build -o bin/game ./cmd/game
	@./bin/game 2> bin/server.log & pid=$$!; trap "kill $$pid" EXIT; \
		until curl -s -o /dev/null localhost:8080; do \
			kill -0 $$pid 2> /dev/null || { echo "Server did not start, see bin/server.log"; exit 1; }; sleep 0.1; \
		done; \
		k6 run load/play.js
