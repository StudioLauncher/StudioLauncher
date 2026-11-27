# Convenience targets for development on Linux. Windows developers can run
# the same go commands directly (see docs/development/building.md).

VERSION ?= 0.0.0-dev
PKG     := github.com/StudioLauncher/StudioLauncher/internal/buildinfo
LDFLAGS := -s -w -X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(shell git rev-parse HEAD 2>/dev/null)

.PHONY: build run test lint tidy docs docs-serve catalog clean

build: ## Build the launcher for the current platform
	go build -trimpath -ldflags "$(LDFLAGS)" -o dist/studiolauncher ./cmd/studiolauncher

run: ## Run the launcher with a throw-away data directory
	go run ./cmd/studiolauncher --data-dir ./.devdata --debug

test: ## Run the unit tests of all packages that do not need a display
	go test -count=1 $$(go list ./... | grep -v '/internal/ui$$' | grep -v '/cmd/')

lint: ## Run go vet and golangci-lint
	go vet ./...
	golangci-lint run

tidy: ## Update go.mod and go.sum
	go mod tidy

docs: ## Build the documentation site into ./site
	mkdocs build --strict

docs-serve: ## Serve the documentation locally with live reload
	mkdocs serve

catalog: ## Regenerate the plugin catalog (needs network, GITHUB_TOKEN recommended)
	go run ./tools/catalog-gen -sources catalog/sources.json -out catalog/plugins.json

clean:
	rm -rf dist site .devdata
