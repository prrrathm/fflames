# Contributing to FFlames Web Client

## Development Setup

### Prerequisites

- Make
- curl (for downloading Tailwind CSS)
- **No Node.js required!**

### Installation

1. Install Tailwind CSS standalone CLI:

    ```bash
    make install-tailwind
    ```

2. Install git hooks (from monorepo root):
    ```bash
    cd ../..
    make install-hooks
    ```

## Code Style

### Standards

- **Indentation**: Tabs only (4-space width)
- **Line Endings**: LF (Unix-style)
- **Trailing Whitespace**: Remove all trailing whitespace
- **Final Newline**: Always include a final newline
- **HTML Templates**: Keep templates clean and semantic
- **Tailwind Classes**: Use utility classes; avoid custom CSS when possible

### Formatting

HTML templates are formatted manually. Consider using `tidy` for advanced formatting:

```bash
brew install tidy-html5  # macOS
```

### Pre-commit Hooks

Git hooks (shell scripts) automatically format Go code before commits. HTML/CSS formatting is manual.

To install hooks:
```bash
cd ../..  # Go to monorepo root
make install-hooks
```

### Editor Configuration

An `.editorconfig` file is included to ensure consistent formatting across editors. Make sure your editor supports EditorConfig or install the appropriate plugin.

## Tailwind CSS

The project uses **standalone Tailwind CSS CLI** (no Node.js required).

### Development

Watch for CSS changes and rebuild automatically:

```bash
make dev
```

Edit `input.css` to add custom styles, and modify templates to use Tailwind utility classes.

### Production

Build minified CSS:

```bash
make build
```

This generates `static/css/styles.css` from `input.css`.

### Configuration

Customize theme in `tailwind.config.js`:

```javascript
module.exports = {
  theme: {
    extend: {
      colors: {
        primary: "#667eea",
        secondary: "#764ba2",
      },
    },
  },
}
```

## Pull Request Guidelines

1. Test the application in a browser
2. Ensure CSS builds without errors (`make build`)
3. Verify templates render correctly
4. Update documentation if needed
5. Follow the existing code style
6. Write clear commit messages
