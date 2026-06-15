IMAGE = sterks/kafka-pipe
VERSION ?= dev

-include .env

help: ## Show this help.
	@fgrep -h "##" $(MAKEFILE_LIST) | fgrep -v fgrep | sed -e 's/\\$$//' | sed -e 's/##//'

install-tools: ## Install necessary tools for targets
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

lint: ## Run linter
	go mod tidy
	golangci-lint run

test: ## Run unit tests with race detector and coverage
	go test -race -cover ./...

up: ## Start local infrastructure (Postgres, Kafka, ClickHouse, MinIO)
	docker compose up -d --wait

down: ## Stop local infrastructure and remove volumes
	docker compose down -v

test-integration: ## Run integration tests against docker-compose services (requires: make up)
	go test -race -tags integration -count=1 ./...

web-install: ## Install web panel dependencies
	cd web/app && pnpm install

web-build: ## Build the embedded Vue control-room panel (required before go build)
	cd web/app && pnpm install && pnpm build

web-dev: ## Run the Vite dev server (proxies /api and /health to :8081)
	cd web/app && pnpm dev

run: ## Build and run the full stack (infra + control-plane + panel on :8081)
	docker compose up -d --build

stop: ## Stop the full stack
	docker compose down

logs: ## Tail control-plane logs
	docker compose logs -f kafka-pipe

build: ## Build docker image
	docker build --build-arg "VERSION=$(VERSION)" -t $(IMAGE):$(VERSION) .

push: ## Push built docker image to DockerHub
	docker push $(IMAGE):$(VERSION)
