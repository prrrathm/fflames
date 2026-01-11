.PHONY: fmt fmt-check run dev build test clean install-tools install-air install-deps migrate-create migrate-up migrate-down migrate-force migrate-version migrate-drop

# Load environment variables from .env file
ifneq (,$(wildcard .env))
    include .env
    export
endif

# Format all Go files with gofmt and goimports
fmt:
	@echo "Formatting Go files..."
	@gofmt -w -s .
	@GOIMPORTS=$$(go env GOPATH)/bin/goimports; \
	if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	elif [ -f $$GOIMPORTS ]; then \
		$$GOIMPORTS -w .; \
	else \
		echo ""; \
		echo "ERROR: goimports is not installed!"; \
		echo ""; \
		echo "Please install it by running:"; \
		echo "  make install-tools"; \
		echo ""; \
		echo "Or manually with:"; \
		echo "  go install golang.org/x/tools/cmd/goimports@latest"; \
		echo ""; \
		exit 1; \
	fi
	@echo "Formatting complete!"

# Check if files are formatted
fmt-check:
	@echo "Checking Go file formatting..."
	@if [ -n "$$(gofmt -l .)" ]; then \
		echo "The following files are not formatted:"; \
		gofmt -l .; \
		exit 1; \
	fi
	@echo "All files are properly formatted!"

# Run the server
run:
	@go run main.go

# Run the server with hot reload using Air
dev:
	@AIR=$$(go env GOPATH)/bin/air; \
	if command -v air >/dev/null 2>&1; then \
		air; \
	elif [ -f $$AIR ]; then \
		$$AIR; \
	else \
		echo ""; \
		echo "ERROR: Air is not installed!"; \
		echo ""; \
		echo "Please install it by running:"; \
		echo "  make install-air"; \
		echo ""; \
		echo "Or manually with:"; \
		echo "  go install github.com/air-verse/air@latest"; \
		echo ""; \
		exit 1; \
	fi

# Build the binary
build:
	@echo "Building fflames-server..."
	@go build -o fflames-server .
	@echo "Build complete!"

# Run tests
test:
	@go test -v ./...

# Clean build artifacts
clean:
	@rm -f fflames-server
	@rm -rf tmp/
	@rm -f build-errors.log
	@echo "Clean complete!"

# Install all development tools
install-tools:
	@echo "Installing Go development tools..."
	@echo "  - Installing goimports..."
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "  - Installing Air (hot reload)..."
	@go install github.com/air-verse/air@latest
	@echo ""
	@echo "Tools installed successfully!"
	@echo ""
	@GOBIN=$$(go env GOPATH)/bin; \
	if ! echo $$PATH | grep -q $$GOBIN; then \
		echo "⚠️  IMPORTANT: Add Go bin directory to your PATH"; \
		echo ""; \
		echo "Run this command:"; \
		echo "  export PATH=\$$PATH:\$$GOBIN"; \
		echo ""; \
		echo "Or add it permanently to your shell config (~/.zshrc or ~/.bashrc):"; \
		echo "  echo 'export PATH=\$$PATH:\$$(go env GOPATH)/bin' >> ~/.zshrc"; \
		echo "  source ~/.zshrc"; \
		echo ""; \
	else \
		echo "Available commands:"; \
		echo "  make dev       - Run server with hot reload"; \
		echo "  make fmt       - Format code with goimports"; \
		echo "  make install-deps - Install Go dependencies"; \
	fi

# Install Air for hot reloading
install-air:
	@echo "Installing Air..."
	@go install github.com/air-verse/air@latest
	@echo "Air installed! Run 'make dev' to start development server with hot reload."

# Install Go dependencies
install-deps:
	@echo "Installing Go dependencies..."
	@echo "  - Installing GCP Storage SDK..."
	@go get cloud.google.com/go/storage
	@go get google.golang.org/api/option
	@echo "  - Tidying go.mod and go.sum..."
	@go mod tidy
	@echo ""
	@echo "Dependencies installed successfully!"
	@echo ""
	@echo "Note: FFmpeg is required for video processing."
	@echo "Install it with:"
	@echo "  macOS:        brew install ffmpeg"
	@echo "  Ubuntu/Debian: sudo apt-get install ffmpeg"
	@echo ""

# Database migration commands
# Usage: make migrate-create name=create_users_table
migrate-create:
ifndef name
	@echo "Error: name parameter is required. Usage: make migrate-create name=create_users_table"
	@exit 1
endif
	@echo "Creating new migration: $(name)"
	@migrate create -ext sql -dir database/migrations -seq $(name)
	@echo "Migration files created in database/migrations/"

# Run all pending migrations
migrate-up:
ifndef DATABASE_URL
	@echo "Error: DATABASE_URL environment variable is required"
	@exit 1
endif
	@echo "Running database migrations..."
	@migrate -path database/migrations -database "$(DATABASE_URL)" up
	@echo "Migrations complete!"

# Rollback the last migration
migrate-down:
ifndef DATABASE_URL
	@echo "Error: DATABASE_URL environment variable is required"
	@exit 1
endif
	@echo "Rolling back last migration..."
	@migrate -path database/migrations -database "$(DATABASE_URL)" down 1
	@echo "Rollback complete!"

# Force migration version (use with caution)
# Usage: make migrate-force version=1
migrate-force:
ifndef DATABASE_URL
	@echo "Error: DATABASE_URL environment variable is required"
	@exit 1
endif
ifndef version
	@echo "Error: version parameter is required. Usage: make migrate-force version=1"
	@exit 1
endif
	@echo "Forcing migration version to $(version)..."
	@migrate -path database/migrations -database "$(DATABASE_URL)" force $(version)
	@echo "Version forced!"

# Show current migration version
migrate-version:
ifndef DATABASE_URL
	@echo "Error: DATABASE_URL environment variable is required"
	@exit 1
endif
	@migrate -path database/migrations -database "$(DATABASE_URL)" version

# Drop everything from the database (use with caution!)
migrate-drop:
ifndef DATABASE_URL
	@echo "Error: DATABASE_URL environment variable is required"
	@exit 1
endif
	@echo "WARNING: This will drop everything from the database!"
	@read -p "Are you sure? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		migrate -path database/migrations -database "$(DATABASE_URL)" drop -f; \
		echo "Database dropped!"; \
	else \
		echo "Operation cancelled."; \
	fi
