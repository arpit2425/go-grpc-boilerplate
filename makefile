# =========================
# Project configuration
# =========================
APP_NAME := connect-backend
MAIN_PATH := cmd/server/main.go
PROTO_DIR := internal/proto
IMAGE_NAME := connect-backend:latest
KIND_CLUSTER := kind

GO := go
PROTOC := protoc

.DEFAULT_GOAL := help

# =========================
# Run application locally
# =========================
run: ## Run server locally using .env
	@echo "🚀 Running $(APP_NAME)"
	$(GO) run $(MAIN_PATH)

# =========================
# Build binary
# =========================
build: ## Build Go binary
	@echo "🔨 Building binary"
	$(GO) build -o bin/$(APP_NAME) $(MAIN_PATH)

# =========================
# Proto generation
# =========================
proto: ## Generate protobuf & ConnectRPC code
	@echo "🧬 Generating protobuf code"
	$(PROTOC) \
		--go_out=. --go_opt=paths=source_relative \
		--connect-go_out=. --connect-go_opt=paths=source_relative \
		$(PROTO_DIR)/**/**/*.proto

# =========================
# Docker
# =========================
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image"
	docker build -t $(IMAGE_NAME) -f build/Dockerfile .

docker-run: ## Run Docker container
	@echo "🐳 Running Docker container"
	docker run --env-file .env -p 8080:8080 $(IMAGE_NAME)

# =========================
# Kind (Kubernetes in Docker)
# =========================
kind-create: ## Create kind cluster
	@echo "☸️ Creating kind cluster"
	kind create cluster --name $(KIND_CLUSTER) --config kind-config.yaml

kind-delete: ## Delete kind cluster
	@echo "☸️ Deleting kind cluster"
	kind delete cluster --name $(KIND_CLUSTER)

kind-load: ## Load Docker image into kind cluster
	@echo "📦 Loading image into kind"
	kind load docker-image $(IMAGE_NAME) --name $(KIND_CLUSTER)

kind-deploy: ## Deploy app to kind (build + load + apply)
	@echo "🚀 Deploying app to kind"
	make docker-build
	make kind-load
	kubectl apply -f backend.yaml



# =========================
# Cleanup
# =========================
clean: ## Clean generated files and binaries
	@echo "🧹 Cleaning up"
	rm -rf bin
	find $(PROTO_DIR) -name "*.pb.go" -delete
	find $(PROTO_DIR) -name "*pbconnect*" -type d -exec rm -rf {} +

tidy: ## Go mod tidy
	$(GO) mod tidy


curl:
	curl -X POST http://localhost:30080/user.v1.UserService/GetUser \
  -H "Content-Type: application/json" \
  -d '{}'	

# =========================
# Help
# =========================
help: ## Show available commands
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make <target>\n\nTargets:\n"} \
	/^[a-zA-Z_-]+:.*##/ { printf "  %-18s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
