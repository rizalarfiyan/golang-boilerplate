.DEFAULT_GOAL := help
.PHONY: help setup tools run build generate generate-check fmt fmt-check vet lint test test-race test-cover test-integration test-e2e vuln migrate-new migrate-up migrate-down migrate-status docker-build docker-up docker-down docker-logs check clean
help: ## Show commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "%-22s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
setup: ## Install pinned Go and download modules
	mise install
	go mod download
	@test -f .env || cp .env.example .env
tools: ## Download pinned Go tools
	go mod download
run: ## Run API with explicitly selected development dotenv
	DOTENV_FILE=.env go run ./cmd/api
build: ## Build API and admin CLI
	go build -trimpath -o bin/api ./cmd/api
	go build -trimpath -o bin/admin ./cmd/admin
generate: ## Generate OpenAPI models and strict server
	go tool oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml
generate-check: ## Fail on generated drift
	@temporary=$$(mktemp); configuration=$$(mktemp); trap 'rm -f "$$temporary" "$$configuration"' EXIT; \
	sed "s|^output:.*|output: $$temporary|" api/oapi-codegen.yaml > "$$configuration"; \
	go tool oapi-codegen -config "$$configuration" api/openapi.yaml && \
	cmp internal/generated/api/api.gen.go "$$temporary"
fmt: ## Format Go source
	gofmt -w $$(git ls-files --cached --others --exclude-standard '*.go')
fmt-check: ## Check formatting
	@test -z "$$(gofmt -l $$(git ls-files --cached --others --exclude-standard '*.go'))"
vet: ## Run Go vet
	go vet ./...
lint: ## Run pinned golangci-lint
	go tool golangci-lint run
test: ## Run unit tests
	go test ./...
test-race: ## Detect races
	go test -race ./...
test-cover: ## Enforce business coverage
	go test -coverprofile=coverage.out ./internal/...
	go tool cover -func=coverage.out
	python3 scripts/coverage.py coverage.out
test-integration: ## Run integration tests on isolated configured services
	go test -tags=integration -count=1 ./tests/integration/...
test-e2e: ## Run E2E against a real API process
	go test -tags=e2e -count=1 ./tests/e2e/...
vuln: ## Scan reachable Go vulnerabilities
	go tool govulncheck ./...
migrate-new: ## Create sequential migration with name=<name>
	@test -n "$(name)"
	go tool tern new --migrations migrations "$(name)"
migrate-up: ## Apply migrations using PG* environment
	go tool tern migrate --migrations migrations
migrate-down: ## Roll back one migration with explicit production destination
	@test "$$APP_ENV" != production || test -n "$(destination)"
	go tool tern migrate --migrations migrations --destination=$(or $(destination),-1)
migrate-status: ## Show migration version
	go tool tern status --migrations migrations
docker-build: ## Build runtime image
	docker build -t golang-starter:local .
docker-up: ## Start services, migrate, and wait for readiness
	docker compose up --build -d --wait
docker-down: ## Stop Compose services
	docker compose down
docker-logs: ## Follow service logs
	docker compose logs -f
check: generate-check fmt-check vet lint test test-race test-cover vuln build ## Run local quality checks
clean: ## Remove generated build artifacts
	go clean
	rm -rf bin coverage.out coverage.html
