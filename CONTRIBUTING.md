# Contributing to FFlames

Thank you for your interest in contributing to FFlames! This is a monorepo containing both the Go backend and HTMX frontend.

## Project Philosophy

FFlames is built with simplicity and minimal dependencies in mind:
- **No Node.js required** - Uses standalone Tailwind CLI and Go tools
- **Native tooling** - Make, shell scripts, and Go's built-in formatters
- **Clean architecture** - MVC pattern on backend, template-based frontend
- **Developer experience** - Simple setup, fast builds, clear structure

## Quick Start

### Prerequisites

- Go 1.21+
- Make (usually pre-installed on macOS/Linux)
- curl (for downloading Tailwind CSS)

**No Node.js, npm, or package managers required!**

### Initial Setup

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/fflames.git
   cd fflames
   ```

2. Run the setup script:
   ```bash
   make setup
   ```

   This will:
   - Install Go formatting tools (`gofmt`, `goimports`)
   - Download standalone Tailwind CSS CLI
   - Install git pre-commit hooks

3. Start developing:
   ```bash
   # Terminal 1 - Run server
   make dev-server

   # Terminal 2 - Watch CSS (optional, only if editing styles)
   make dev-client
   ```

## Monorepo Structure

```
fflames/
├── apps/
│   ├── server/          # Go backend - See apps/server/CONTRIBUTING.md
│   └── client/          # HTMX frontend - See apps/client/CONTRIBUTING.md
├── scripts/             # Build and setup scripts
├── Makefile             # Root-level commands
└── CONTRIBUTING.md      # This file
```

## Development Workflow

### Working on the Backend

See detailed guidelines in [`apps/server/CONTRIBUTING.md`](apps/server/CONTRIBUTING.md)

Quick commands:
```bash
cd apps/server
make install-tools    # Install Go formatting tools
make fmt              # Format Go code
make run              # Run server
make test             # Run tests
```

### Working on the Frontend

See detailed guidelines in [`apps/client/CONTRIBUTING.md`](apps/client/CONTRIBUTING.md)

Quick commands:
```bash
cd apps/client
make install-tailwind  # Download Tailwind CLI
make dev               # Watch and compile CSS
make build             # Build production CSS
```

### Monorepo-Level Commands

From the root directory:

```bash
make help          # Show all available commands
make setup         # Initial project setup
make dev-server    # Run Go server
make dev-client    # Watch and compile CSS
make build         # Build everything for production
make format        # Format all code
make test          # Run all tests
make clean         # Clean build artifacts
make install-hooks # Install git pre-commit hooks
```

## Code Standards

### Formatting

- **Indentation**: Tabs only (4-space width)
- **Line Endings**: LF (Unix-style)
- **Trailing Whitespace**: Remove all trailing whitespace
- **Final Newline**: Always include a final newline

### Go Code

- Follow [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Use `gofmt` and `goimports` for formatting (automatic via pre-commit hooks)
- Write tests for new functionality
- Keep functions small and focused
- Document exported functions and types

### HTML Templates

- Use semantic HTML5 elements
- Prefer Tailwind utility classes over custom CSS
- Keep templates modular and reusable
- Follow the template structure: layout → pages → partials

### CSS (Tailwind)

- Use Tailwind utility classes when possible
- Add custom styles to `apps/client/input.css` only when necessary
- Follow the project's color scheme (primary: `#667eea`, secondary: `#764ba2`)
- Keep custom CSS minimal

## Git Workflow

### Branches

- `main` - Production-ready code
- Feature branches: `feature/description`
- Bug fixes: `fix/description`

### Commits

Write clear, descriptive commit messages:

```
Add user authentication endpoint

- Implement JWT token generation
- Add middleware for protected routes
- Update tests for auth flow
```

### Git Hooks

Git hooks automatically format and validate code:

```bash
# Install hooks (one-time setup, or run make setup)
make install-hooks
```

**Pre-commit Hook:**
- Triggers on `git commit`
- Formats only staged Go files
- Re-stages formatted files automatically
- Fast - only processes changed files

**Pre-push Hook:**
- Triggers on `git push`
- Formats ALL Go code in the repository
- Blocks push if formatting creates changes
- Ensures code on remote is always formatted

#### Hook Behavior

When you commit:
```bash
git commit -m "Add feature"
# → Pre-commit hook formats staged .go files
# → Files are re-staged
# → Commit proceeds
```

When you push:
```bash
git push
# → Pre-push hook formats ALL Go code
# → If changes detected: push is blocked
# → You must commit formatted code first
# → If no changes: push proceeds
```

#### Bypassing Hooks

Not recommended, but possible:
```bash
git commit --no-verify  # Skip pre-commit
git push --no-verify    # Skip pre-push
```

## Pull Request Process

1. **Fork and clone** the repository
2. **Create a feature branch** from `main`
3. **Make your changes** following the code standards
4. **Test thoroughly**:
   ```bash
   make format    # Format code
   make test      # Run tests
   make build     # Ensure builds succeed
   ```
5. **Write clear commit messages**
6. **Push to your fork** and create a pull request
7. **Respond to review feedback**

### PR Checklist

- [ ] Code follows project style and standards
- [ ] All tests pass (`make test`)
- [ ] Code is formatted (`make format`)
- [ ] Documentation updated if needed
- [ ] Commit messages are clear and descriptive
- [ ] No sensitive data (passwords, keys, etc.) committed
- [ ] Changes tested locally

## Testing

### Backend Tests

```bash
cd apps/server
make test
```

### Manual Testing

1. Start the server: `make dev-server`
2. Open http://localhost:8080
3. Test all functionality in the browser
4. Check browser console for errors
5. Test on different browsers if UI changes

## Documentation

- Update README.md for user-facing changes
- Update CONTRIBUTING.md for contributor workflow changes
- Add comments to complex code
- Update API documentation for new endpoints

## Getting Help

- **Issues**: Check existing issues or create a new one
- **Discussions**: For questions and ideas
- **Documentation**: See README.md and app-specific CONTRIBUTING.md files

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

## Recognition

Contributors will be recognized in the project documentation. Thank you for helping make FFlames better!
