# Conclave dev Makefile. `make help` (the default) lists every target.
# See docs/backend/dev-workflow.md for the full writeup of what each one
# does and doesn't cover yet.

.DEFAULT_GOAL := help
FRONTEND := frontend

.PHONY: help test test-backend test-frontend test-e2e \
	run-desktop run-web run-native \
	docker-up docker-down migrate storybook \
	lint lint-backend lint-frontend \
	build build-backend build-frontend

help: ## Show this list of targets
	@echo "Conclave - available targets:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*##/ {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

## --- test ---------------------------------------------------------------

test: test-backend ## Run backend (Go) tests - test-frontend/test-e2e aren't wired up yet, see each target
	@echo "Note: test-frontend and test-e2e aren't wired up on this branch yet (frontend/package.json has no test script). Run 'make test-frontend' for why."

test-backend: ## Run backend Go tests (all internal packages)
	go test ./internal/...

test-frontend: ## Run frontend Vitest tests (not set up yet)
	@echo "TODO: frontend/package.json has no \"test\" script and vitest isn't a dependency yet - nothing to run. See docs/backend/dev-workflow.md and CONTEXT.md 'Stack ancestry'."
	@exit 1

test-e2e: ## Run end-to-end tests (not set up yet)
	@echo "TODO: no e2e tooling exists yet - nothing to run against (Phase 2/3's internal/api isn't wired up). See docs/backend/dev-workflow.md."
	@exit 1

## --- run ------------------------------------------------------------------

run-desktop: build ## Build and launch the Wails desktop app
	./build/bin/conclave 2>/dev/null || ./build/bin/conclave.exe

run-web: ## Run the backend in web/HTTP mode (0.0.0.0, no window) + the Vite dev server (not available yet)
	@echo "TODO: internal/api's standalone HTTP+SSE server (decision 0003, CV-9) isn't wired up yet on this branch - see docs/backend/dev-workflow.md and CONTEXT.md 'Stack ancestry'."
	@exit 1

run-native: ## Same as run-web, assuming Postgres etc. are all natively installed - no Docker (not available yet)
	@echo "TODO: depends on run-web's backend server, which doesn't exist yet. See docs/backend/dev-workflow.md."
	@exit 1

## --- docker -----------------------------------------------------------------

docker-up: ## Start the dockerized dev stack (Grafana/Loki/Prometheus only - Postgres is native-only, decision 0015)
	docker compose -f deploy/observability/docker-compose.yml up -d

docker-down: ## Stop the dockerized dev stack
	docker compose -f deploy/observability/docker-compose.yml down

## --- db ---------------------------------------------------------------------

migrate: ## Apply DB migrations against the configured native Postgres
	go run ./cmd/migrate

## --- storybook ----------------------------------------------------------------

storybook: ## Run Storybook locally (not set up yet)
	@echo "TODO: frontend/package.json has no \"storybook\" script and storybook isn't a dependency yet - nothing to run. See docs/backend/dev-workflow.md and CONTEXT.md 'Stack ancestry'."
	@exit 1

## --- lint -----------------------------------------------------------------

lint: lint-backend ## Lint backend Go code (go vet) - lint-frontend isn't wired up yet, see that target
	@echo "Note: lint-frontend isn't wired up on this branch yet (frontend/package.json has no lint script). Run 'make lint-frontend' for why."

lint-backend: ## Lint backend Go code (go vet)
	go vet ./internal/...

lint-frontend: ## Lint frontend code (not set up yet)
	@echo "TODO: frontend/package.json has no \"lint\" script and eslint isn't a dependency yet - nothing to run. See docs/backend/dev-workflow.md and CONTEXT.md 'Stack ancestry'."
	@exit 1

## --- build ------------------------------------------------------------------

build: build-backend ## Build everything (frontend bundle + backend binary) - one `wails build` does both

build-frontend: ## Build the frontend bundle alone (frontend/dist)
	wails generate module
	cd $(FRONTEND) && npm run build

build-backend: ## Build the Wails desktop binary (generates JS bindings + builds the frontend itself)
	wails build
