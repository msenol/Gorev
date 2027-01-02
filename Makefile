# Gorev Project Root Makefile
# Manages gorev-mcpserver (Go), gorev-vscode (TypeScript) and gorev-web (React) modules

.PHONY: all build clean test run install lint fmt deps server-build server-test server-run extension-build extension-test web-deps web-lint web-test docker-build help

# Default target
all: deps build test

help:
	@echo "Available targets:"
	@echo "  all           - Download deps, build both modules, run tests"
	@echo "  build         - Build both server and extension"
	@echo "  test          - Run all tests (server + extension)"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Download and install dependencies"
	@echo "  fmt           - Format code (Go + TypeScript)"
	@echo "  lint          - Run linters on server, extension and Web UI"
	@echo ""
	@echo "Server specific:"
	@echo "  server-build  - Build Go server"
	@echo "  server-test   - Run Go tests"
	@echo "  server-run    - Build and run server"
	@echo ""
	@echo "Extension specific:"
	@echo "  extension-build   - Compile TypeScript extension"
	@echo "  extension-test    - Run extension tests"
	@echo "  extension-package - Package extension for marketplace"
	@echo ""
	@echo "Web UI specific:"
	@echo "  web-deps      - Install the Web UI dependencies (gorev-web)"
	@echo "  web-lint      - Lint the Web UI (gorev-web)"
	@echo ""
	@echo "Docker:"
	@echo "  docker-build  - Build the image of the server from the Dockerfile at the root"

# The compose file names the Dockerfile and the tag of the image, which builds the Web UI
# and the server; the target only builds it ahead of a docker compose up
docker-build:
	docker compose build

# Combined targets
build: server-build extension-build

test: server-test extension-test web-test

clean: server-clean extension-clean

deps: server-deps extension-deps web-deps

fmt: server-fmt extension-fmt

lint: server-lint extension-lint web-lint

# Server targets (Go)
server-build:
	cd gorev-mcpserver && make build

server-test:
	cd gorev-mcpserver && make test

server-run:
	cd gorev-mcpserver && make run

server-clean:
	cd gorev-mcpserver && make clean

server-deps:
	cd gorev-mcpserver && make deps

server-fmt:
	cd gorev-mcpserver && make fmt

server-lint:
	cd gorev-mcpserver && make lint

server-coverage:
	cd gorev-mcpserver && make test-coverage

# Extension targets (TypeScript)
extension-deps:
	cd gorev-vscode && npm install --no-bin-links

extension-build:
	cd gorev-vscode && npm run compile

extension-test:
	cd gorev-vscode && npm test

extension-clean:
	cd gorev-vscode && rm -rf out/ && rm -rf node_modules/

extension-fmt:
	cd gorev-vscode && npm run format

extension-lint:
	cd gorev-vscode && npm run lint

extension-package:
	cd gorev-vscode && npm run package

# Web UI targets (gorev-web)
web-deps:
	cd gorev-web && npm install

web-lint:
	cd gorev-web && npm run lint

web-test:
	cd gorev-web && npm test

# Release targets
release-build:
	cd gorev-mcpserver && make build-all

install: server-build
	cd gorev-mcpserver && make install

# Development convenience
dev-server:
	cd gorev-mcpserver && ./gorev serve --debug

dev-extension:
	@echo "To develop extension: Open gorev-vscode in VS Code and press F5"

# Quality checks before commit
pre-commit: fmt lint test
	@echo "✅ Pre-commit checks passed!"