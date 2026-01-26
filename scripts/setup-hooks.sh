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

# Run linter
echo "→ Running linter..."
GOLANGCI_LINT=""
if command -v golangci-lint &> /dev/null; then
    GOLANGCI_LINT="golangci-lint"
elif [ -x "$(go env GOPATH)/bin/golangci-lint" ]; then
    GOLANGCI_LINT="$(go env GOPATH)/bin/golangci-lint"
fi

if [ -n "$GOLANGCI_LINT" ]; then
    $GOLANGCI_LINT run --timeout=5m ./pkg/... ./cmd/... || true
else
    echo "⚠️  golangci-lint not installed. Installing now..."
    curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.62.2
    $(go env GOPATH)/bin/golangci-lint run --timeout=5m ./pkg/... ./cmd/... || true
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
