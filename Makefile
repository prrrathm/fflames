# FFlames Monorepo Makefile
# Zero Node.js dependencies!

.PHONY: help setup install-hooks install-deps dev build clean format test

help: ## Show this help message
	@echo "FFlames Monorepo - Available commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "Individual app commands:"
	@echo "  \033[36mmake -C apps/server\033[0m    - See server commands"
	@echo "  \033[36mmake -C apps/client\033[0m    - See client commands"

setup: ## Initial project setup
	@echo "Setting up FFlames monorepo..."
	@echo ""
	@if [ ! -d .git ]; then \
		echo "Initializing git repository..."; \
		git init; \
		echo ""; \
	fi
	@echo "Installing Go tools..."
	@cd apps/server && make install-tools
	@echo ""
	@echo "Installing Go dependencies..."
	@cd apps/server && make install-deps
	@echo ""
	@echo "Installing Tailwind CSS..."
	@cd apps/client && make install-tailwind
	@echo ""
	@echo "Installing git hooks..."
	@./scripts/install-hooks.sh
	@echo ""
	@echo "✓ Setup complete!"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Run 'make dev' to start development"
	@echo "  2. Open http://localhost:8080"

install-hooks: ## Install git pre-commit and pre-push hooks
	@if [ ! -d .git ]; then \
		echo "Initializing git repository..."; \
		git init; \
		echo ""; \
	fi
	@./scripts/install-hooks.sh

install-deps: ## Install Go dependencies
	@cd apps/server && make install-deps

dev-server: ## Run Go server (development)
	@cd apps/server && make run

dev-client: ## Watch and compile CSS
	@cd apps/client && make dev

dev: ## Instructions for running in development
	@echo "To run in development mode, open two terminals:"
	@echo ""
	@echo "Terminal 1 - Server:"
	@echo "  make dev-server"
	@echo ""
	@echo "Terminal 2 - CSS (optional, only if changing styles):"
	@echo "  make dev-client"
	@echo ""
	@echo "Then open http://localhost:8080"

build: ## Build everything for production
	@echo "Building client assets..."
	@cd apps/client && make build
	@echo ""
	@echo "Building server binary..."
	@cd apps/server && go build -o ../../bin/server .
	@echo ""
	@echo "✓ Build complete! Binary: ./bin/server"

format: ## Format all code
	@echo "Formatting server code..."
	@cd apps/server && make fmt
	@echo ""
	@echo "✓ Formatting complete!"

test: ## Run all tests
	@echo "Running server tests..."
	@cd apps/server && make test

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@cd apps/server && make clean
	@cd apps/client && make clean
	@rm -rf bin/
	@echo "✓ Clean complete!"
