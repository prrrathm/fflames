# Contributing to FFlames Server

## Development Setup

### Prerequisites
- Go 1.21 or higher
- Make
- **No Node.js required!**

### Installation

1. Install Go formatting tools:
   ```bash
   make install-tools
   ```

2. Install git hooks (from monorepo root):
   ```bash
   cd ../..
   make install-hooks
   ```

## Code Formatting

### Standards
- **Indentation**: Tabs only (4-space width)
- **Line Endings**: LF (Unix-style)
- **Trailing Whitespace**: Remove all trailing whitespace
- **Final Newline**: Always include a final newline

### Commands

Format all Go files:
```bash
make fmt
```

Check if files are properly formatted:
```bash
make fmt-check
```

From monorepo root:
```bash
make format
```

### Pre-commit Hooks

Git hooks are configured via shell scripts (no Husky/Node.js needed). The pre-commit hook will:
1. Automatically detect changed Go files
2. Run `make fmt` to format them
3. Re-stage the formatted files
4. Continue with the commit

To install hooks:
```bash
cd ../..  # Go to monorepo root
make install-hooks
```

### Editor Configuration

An `.editorconfig` file is included to ensure consistent formatting across editors. Make sure your editor supports EditorConfig or install the appropriate plugin.

## Testing

Run tests:
```bash
make test
```

## Building

Build the binary:
```bash
make build
```

Run the server:
```bash
make run
```

## Pull Request Guidelines

1. Ensure all code is properly formatted (`make fmt-check` passes)
2. All tests pass (`make test`)
3. Update documentation if needed
4. Follow the existing code style
5. Write clear commit messages
