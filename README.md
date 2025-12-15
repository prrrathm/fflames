# FFlames

A modern real-time messaging application built with Go, HTMX, and Tailwind CSS.

## Overview

FFlames is a full-stack messaging application demonstrating modern web development practices:
- **Backend**: Production-ready Go server with MVC architecture
- **Frontend**: HTMX-powered client with Tailwind CSS styling
- **No JavaScript frameworks**: Dynamic updates via HTMX attributes


│       ├── templates/       # HTML templates
│       │   ├── layout.html  # Base layout
│       │   ├── pages/       # Page templates
│       │   └── partials/    # Reusable components
│       ├── static/          # Static assets
│       │   ├── css/         # Compiled CSS
│       │   ├── js/          # JavaScript files
│       │   ├── favicon.ico  # Favicon
│       │   ├── robots.txt   # SEO robots file
│       │   └── sitemap.xml  # SEO sitemap
│       ├── bin/             # Downloaded binaries
│       │   └── tailwindcss  # Standalone Tailwind CLI
│       ├── input.css        # Tailwind source
│       ├── tailwind.config.js  # Tailwind configuration
│       ├── Makefile         # Build commands
│       ├── CONTRIBUTING.md  # Client contribution guide
│       └── README.md        # Client documentation
│
├── scripts/
│   └── install-hooks.sh     # Git hooks installer
├── bin/
│   └── server               # Compiled server binary
├── Makefile                 # Root-level commands
├── CONTRIBUTING.md          # Contribution guidelines
├── .gitignore               # Git ignore rules
└── README.md                # This file
```

**No Node.js required!** All dependencies are native:
- Go tools (gofmt, goimports)
- Standalone Tailwind CSS CLI binary
- Shell scripts for git hooks
- Make for task automation

## Features

### Backend
- MVC architecture with clean separation of concerns
- RESTful JSON API endpoints
- HTMX-optimized HTML fragment endpoints
- Middleware stack (CORS, logging, recovery, method filtering)
- Environment-based configuration
- Thread-safe in-memory message storage

### Frontend
- HTMX for dynamic content without JavaScript
- Tailwind CSS for modern, responsive design
- SEO-ready with sitemap and robots.txt
- Real-time message posting and retrieval
- Smooth animations and transitions

## Quick Start

### Prerequisites
- Go 1.21+
- Make (usually pre-installed on macOS/Linux)
- curl (for downloading Tailwind CSS)

**No Node.js required!** This project uses:
- Standalone Tailwind CSS CLI
- Go's built-in formatting tools
- Shell scripts for git hooks

### Installation

1. **Initial setup:**
   ```bash
   make setup
   ```

   This will:
   - Install Go formatting tools (`gofmt`, `goimports`)
   - Download standalone Tailwind CSS CLI
   - Install git pre-commit hooks

### Running the Application

**Option 1: Run both services separately (recommended for development)**

Terminal 1 - Start the Go server:
```bash
make dev-server
# or: cd apps/server && make run
```

Terminal 2 - Watch and compile CSS (optional, only if changing styles):
```bash
make dev-client
# or: cd apps/client && make dev
```

**Option 2: Build and run**
```bash
# Build everything (CSS + server binary)
make build

# Run the server binary
./bin/server
```

Then open http://localhost:8080 in your browser.

### For Developers

**Backend Development:**
```bash
cd apps/server
make install-tools  # Install Go formatting tools
make fmt            # Format code
make run            # Run server
make test           # Run tests
```

**Frontend Development:**
```bash
cd apps/client
make install-tailwind  # Download Tailwind CSS CLI
make dev               # Watch CSS changes
make build             # Build production CSS
```

**Monorepo Commands:**
```bash
make setup          # Initial project setup
make dev-server     # Run Go server
make dev-client     # Watch and compile CSS
make build          # Build everything for production
make format         # Format all code
make test           # Run all tests
make clean          # Clean build artifacts
make install-hooks  # Install git pre-commit hooks
```

**Code Standards:**
- **Indentation**: Tabs only (both projects)
- **Pre-commit hooks**: Automatically format Go code before commits (via shell scripts)
- **Format checking**: Available via `make fmt-check` in apps/server
- **No Node.js**: Uses standalone Tailwind CLI and Go tools

See `CONTRIBUTING.md` in each project for detailed guidelines.

## Architecture

### Backend Flow
```
HTTP Request → Recovery → CORS → Logger → Routes → Controller → Model → Response
```

### Frontend Flow
```
User Action → HTMX → HTTP Request → Server → HTML Fragment → DOM Update
```

## API Endpoints

### JSON API
- `GET /api/messages` - Retrieve all messages as JSON
- `POST /api/message` - Create a new message

### HTMX API
- `GET /htmx/messages` - Get messages as HTML fragments
- `POST /htmx/add-message` - Add message and return HTML fragment

### Utility
- `GET /health` - Health check endpoint
- `GET /` - Serve static files

## Configuration

Edit `apps/server/.env`:

```env
PORT=8080
HOST=localhost
ENV=development
STATIC_DIR=../client/static
TEMPLATES_DIR=../client/templates
CORS_ENABLED=true
CORS_ALLOWED_ORIGINS=*
```

## Technology Stack

- **Backend**: Go 1.21+
- **Frontend**: HTMX 1.9.10, Tailwind CSS 3.4 (standalone CLI)
- **Architecture**: MVC pattern
- **Storage**: In-memory (thread-safe)
- **Build Tools**: Make, shell scripts (no Node.js required!)
- **Formatting**: gofmt, goimports (Go), Tailwind CLI

## Development

### Adding a New Endpoint

1. Create controller method in `controllers/`
2. Add route in `routes/routes.go`
3. Update model if needed in `models/`

### Adding Middleware

1. Create middleware in `middlewares/`
2. Apply globally in `main.go` or per-route in `routes/routes.go`

### Customizing the UI

The UI uses a template-based approach:
- **Templates**: Edit files in `apps/client/templates/`
  - `layout.html` - Base HTML structure
  - `pages/` - Full page templates
  - `partials/` - Reusable components
- **Styling**: All styling uses Tailwind utility classes
- **Theme**: Customize in `apps/client/tailwind.config.js`

### Template System

The server uses Go's `html/template` package to render templates:
- Templates are loaded from `apps/client/templates/`
- Static files are served from `apps/client/static/`
- Templates can include other templates using `{{template "name.html"}}`

## License

MIT

## Contributing

Contributions welcome! Feel free to open issues or submit pull requests.
