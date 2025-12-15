.PHONY: fmt fmt-check run build test clean install-tools migrate-create migrate-up migrate-down migrate-force migrate-version migrate-drop

# Format all Go files with gofmt and goimports
fmt:
	@echo "Formatting Go files..."
	@gofmt -w -s .
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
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
	@echo "Clean complete!"

# Install formatting tools
install-tools:
	@echo "Installing Go formatting tools..."
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "Tools installed!"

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
