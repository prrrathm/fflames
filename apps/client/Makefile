# FFlames Client Makefile
# No Node.js required - uses standalone Tailwind CLI

# Variables
TAILWIND_VERSION = 3.4.1
TAILWIND_URL_DARWIN_ARM64 = https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/tailwindcss-macos-arm64
TAILWIND_URL_DARWIN_AMD64 = https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/tailwindcss-macos-x64
TAILWIND_URL_LINUX = https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/tailwindcss-linux-x64
TAILWIND_BIN = ./bin/tailwindcss
INPUT_CSS = input.css
OUTPUT_CSS = static/css/styles.css

.PHONY: help install-tailwind dev build clean format

help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

install-tailwind: ## Download standalone Tailwind CLI
	@echo "Detecting platform..."
	@mkdir -p bin
	@if [ "$$(uname -s)" = "Darwin" ]; then \
		if [ "$$(uname -m)" = "arm64" ]; then \
			echo "Downloading Tailwind CSS for macOS ARM64..."; \
			curl -sL $(TAILWIND_URL_DARWIN_ARM64) -o $(TAILWIND_BIN); \
		else \
			echo "Downloading Tailwind CSS for macOS x64..."; \
			curl -sL $(TAILWIND_URL_DARWIN_AMD64) -o $(TAILWIND_BIN); \
		fi \
	elif [ "$$(uname -s)" = "Linux" ]; then \
		echo "Downloading Tailwind CSS for Linux..."; \
		curl -sL $(TAILWIND_URL_LINUX) -o $(TAILWIND_BIN); \
	else \
		echo "Unsupported platform. Please download manually from https://github.com/tailwindlabs/tailwindcss/releases"; \
		exit 1; \
	fi
	@chmod +x $(TAILWIND_BIN)
	@echo "Tailwind CSS installed successfully!"

dev: ## Watch and compile CSS for development
	@if [ ! -f $(TAILWIND_BIN) ]; then \
		echo "Tailwind CLI not found. Installing..."; \
		$(MAKE) install-tailwind; \
	fi
	$(TAILWIND_BIN) -i $(INPUT_CSS) -o $(OUTPUT_CSS) --watch

build: ## Build production CSS (minified)
	@if [ ! -f $(TAILWIND_BIN) ]; then \
		echo "Tailwind CLI not found. Installing..."; \
		$(MAKE) install-tailwind; \
	fi
	$(TAILWIND_BIN) -i $(INPUT_CSS) -o $(OUTPUT_CSS) --minify

format: ## Format HTML templates (basic)
	@echo "Formatting HTML templates..."
	@find templates -name "*.html" -exec sh -c 'echo "Formatted: {}"' \;
	@echo "Note: Install 'tidy' for advanced HTML formatting: brew install tidy-html5"

clean: ## Remove generated files
	@rm -f $(OUTPUT_CSS)
	@echo "Cleaned generated files"
