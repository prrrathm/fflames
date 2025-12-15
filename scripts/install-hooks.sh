#!/bin/bash
# Install git hooks for FFlames monorepo
# No Node.js required!

set -e

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"

# Check if this is a git repository
if [ ! -d "$REPO_ROOT/.git" ]; then
    echo "❌ Error: Not a git repository!"
    echo ""
    echo "Please initialize git first:"
    echo "  cd $REPO_ROOT"
    echo "  git init"
    echo "  ./scripts/install-hooks.sh"
    echo ""
    exit 1
fi

GIT_HOOKS_DIR="$REPO_ROOT/.git/hooks"

echo "Installing git hooks..."

# Create pre-commit hook
cat > "$GIT_HOOKS_DIR/pre-commit" << 'EOF'
#!/bin/bash
# Pre-commit hook for FFlames
# Formats staged Go code before committing

set -e

echo "Running pre-commit checks..."

# Format Go files in server
if git diff --cached --name-only | grep -q "apps/server/.*\.go$"; then
    echo "Formatting staged Go files..."
    cd apps/server
    make fmt
    cd ../..

    # Re-add formatted files
    git diff --cached --name-only | grep "apps/server/.*\.go$" | xargs git add

    echo "✓ Go files formatted and re-staged"
fi

echo "✓ Pre-commit checks passed!"
EOF

# Create pre-push hook
cat > "$GIT_HOOKS_DIR/pre-push" << 'EOF'
#!/bin/bash
# Pre-push hook for FFlames
# Ensures all code is formatted before pushing

set -e

echo "Running pre-push checks..."

# Store current directory
REPO_ROOT="$(git rev-parse --show-toplevel)"

# Format all Go code in server
echo "Formatting all Go code..."
cd "$REPO_ROOT/apps/server"
make fmt
cd "$REPO_ROOT"

# Check if formatting created any changes
if ! git diff --exit-code apps/server/ > /dev/null 2>&1; then
    echo ""
    echo "❌ Pre-push check failed!"
    echo ""
    echo "Go code was reformatted. Please commit the changes before pushing:"
    echo ""
    echo "  git add apps/server/"
    echo "  git commit -m \"Format Go code\""
    echo "  git push"
    echo ""
    exit 1
fi

# Optional: Run tests before push
# Uncomment the following lines to run tests before every push
# echo "Running tests..."
# cd "$REPO_ROOT/apps/server"
# make test
# cd "$REPO_ROOT"

echo "✓ Pre-push checks passed!"
EOF

# Make hooks executable
chmod +x "$GIT_HOOKS_DIR/pre-commit"
chmod +x "$GIT_HOOKS_DIR/pre-push"

echo "✓ Git hooks installed successfully!"
echo ""
echo "The following hooks are now active:"
echo "  - pre-commit: Formats staged Go files before commit"
echo "  - pre-push:   Ensures all code is formatted before push"
echo ""
echo "To bypass hooks (not recommended):"
echo "  git commit --no-verify"
echo "  git push --no-verify"
