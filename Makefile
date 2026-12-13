.DEFAULT_GOAL := help

.PHONY: help build run preview gallery draw test lint dist deploy deploy-config clean

DIST_DIR := dist
HOST ?= bunpi
DEPLOY_DIR := /tmp/bunboard-deploy

# Where the drawing app listens; 0.0.0.0:8787 makes it reachable on the LAN.
ADDR ?= localhost:8787

# Local development config; copy deployments/native/config.example.toml here.
LOCAL_CONFIG ?= config.local.toml

# staticcheck lives in $GOPATH/bin, which isn't on PATH in every shell
STATICCHECK ?= $(shell command -v staticcheck 2>/dev/null || echo $(shell go env GOPATH)/bin/staticcheck)

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-10s %s\n", $$1, $$2}'

build: ## Build local binary
	go build ./cmd/bunboard

run: ## Run the service in dry-run mode with the local config
	BUNBOARD_CONFIG=$(LOCAL_CONFIG) go run ./cmd/bunboard --dry-run

preview: ## Preview the board (SCREEN=name, AT=HH:MM, both optional)
	BUNBOARD_CONFIG=$(LOCAL_CONFIG) go run ./cmd/bunboard preview $(if $(AT),--at $(AT)) $(SCREEN)

gallery: ## Show every art picture
	go run ./cmd/bunboard gallery

draw: ## Open the drawing app (ADDR=0.0.0.0:8787 to reach it from another machine)
	go run ./cmd/draw -dir art/drafts -addr $(ADDR)

test: lint ## Run lint then all tests
	go test ./...

lint: ## Format and vet all source files
	go fmt ./...
	go vet ./...
	$(STATICCHECK) ./...

dist: ## Cross-compile release binaries for all platforms (output: dist/)
	@mkdir -p $(DIST_DIR)
	GOOS=darwin  GOARCH=amd64       CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST_DIR)/bunboard-darwin-amd64 ./cmd/bunboard
	GOOS=darwin  GOARCH=arm64       CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST_DIR)/bunboard-darwin-arm64 ./cmd/bunboard
	GOOS=linux   GOARCH=amd64       CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST_DIR)/bunboard-linux-amd64  ./cmd/bunboard
	GOOS=linux   GOARCH=arm64       CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST_DIR)/bunboard-linux-arm64  ./cmd/bunboard
	GOOS=linux   GOARCH=arm  GOARM=7 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST_DIR)/bunboard-linux-armhf  ./cmd/bunboard

# The Pi has no scp, so files are streamed over ssh.
deploy: ## Build for arm64 and install on the Pi over ssh (HOST=bunpi)
	@mkdir -p $(DIST_DIR)
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(DIST_DIR)/bunboard-linux-arm64 ./cmd/bunboard
	ssh $(HOST) 'rm -rf $(DEPLOY_DIR) && mkdir -p $(DEPLOY_DIR)'
	ssh $(HOST) 'cat > $(DEPLOY_DIR)/bunboard' < $(DIST_DIR)/bunboard-linux-arm64
	ssh $(HOST) 'cat > $(DEPLOY_DIR)/install.sh' < deployments/native/install.sh
	ssh $(HOST) 'cat > $(DEPLOY_DIR)/config.example.toml' < deployments/native/config.example.toml
	ssh $(HOST) 'cat > $(DEPLOY_DIR)/bunboard.service' < deployments/native/bunboard.service
	ssh $(HOST) 'sudo BINARY=$(DEPLOY_DIR)/bunboard CONFIG_EXAMPLE=$(DEPLOY_DIR)/config.example.toml SERVICE_TEMPLATE=$(DEPLOY_DIR)/bunboard.service bash $(DEPLOY_DIR)/install.sh; status=$$?; rm -rf $(DEPLOY_DIR); exit $$status'

deploy-config: ## Copy the local config to the Pi, check it, and restart bunboard if running
	ssh $(HOST) 'sudo tee /etc/bunboard/config.toml >/dev/null' < $(LOCAL_CONFIG)
	ssh $(HOST) 'sudo runuser -u bunboard -- env BUNBOARD_CONFIG=/etc/bunboard/config.toml bunboard preview'
	ssh $(HOST) 'sudo systemctl try-restart bunboard'

clean: ## Remove build output
	rm -f bunboard
	rm -rf dist
