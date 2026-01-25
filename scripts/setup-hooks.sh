#!/bin/bash
# Setup Git hooks for pre-commit checks

set -e

HOOKS_DIR=".git/hooks"
PRE_COMMIT_HOOK="$HOOKS_DIR/pre-commit"

echo "Setting up Git hooks..."

# Create pre-commit hook
cat > "$PRE_COMMIT_HOOK" << 'EOF'
#!/bin/bash
# Pre-commit hook: Format code and run basic checks

set -e

echo "Running pre-commit checks..."

# Format code
echo "→ Formatting code with gofmt..."
gofmt -s -w .

# Stage formatted files
git add -u

# Run linter (only on changed files for speed)
echo "→ Running linter..."
if command -v golangci-lint &> /dev/null; then
    golangci-lint run --new-from-rev=HEAD --timeout=2m
else
    echo "⚠️  golangci-lint not installed. Run 'make install-tools' to install."
fi

# Run quick tests
echo "→ Running quick tests..."
go test -short ./...

echo "✅ Pre-commit checks passed!"
EOF

# Make hook executable
chmod +x "$PRE_COMMIT_HOOK"

echo "✅ Git hooks installed successfully!"
echo ""
echo "Pre-commit hook will now:"
echo "  1. Format code with gofmt -s"
echo "  2. Run linter on changed files"
echo "  3. Run quick tests"
echo ""
echo "To skip hooks (not recommended): git commit --no-verify"
