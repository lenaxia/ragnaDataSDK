#!/bin/bash
# Local CI/CD Test Script
# Simulates the GitHub Actions workflow locally

set -e

echo "======================================"
echo "goKoreCalcSDK CI/CD Test"
echo "======================================"
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
GO_VERSION="1.21"
RATHENA_REPO="https://github.com/rathena/rathena.git"
RATHENA_BRANCH="master"
BUILD_DIR="$(pwd)/ci-test-build"
DB_DIR="$BUILD_DIR/databases"
RELEASE_DIR="$BUILD_DIR/releases"

echo -e "${YELLOW}Configuration:${NC}"
echo "  Go Version: $GO_VERSION"
echo "  rAthena Repo: $RATHENA_REPO"
echo "  rAthena Branch: $RATHENA_BRANCH"
echo "  Build Directory: $BUILD_DIR"
echo ""

# Clean previous build
if [ -d "$BUILD_DIR" ]; then
    echo -e "${YELLOW}Cleaning previous build...${NC}"
    rm -rf "$BUILD_DIR"
fi

mkdir -p "$DB_DIR"
mkdir -p "$RELEASE_DIR"

# Step 1: Run Tests
echo -e "${YELLOW}Step 1: Running Tests${NC}"
echo "======================================"
if go test -v -race -coverprofile="$BUILD_DIR/coverage.out" ./... 2>&1 | tee "$BUILD_DIR/test.log"; then
    echo -e "${GREEN}✓ Tests passed${NC}"
    
    # Show coverage summary
    go tool cover -func="$BUILD_DIR/coverage.out" | tail -5
else
    echo -e "${RED}✗ Tests failed${NC}"
    exit 1
fi
echo ""

# Step 2: Lint
echo -e "${YELLOW}Step 2: Running Linter${NC}"
echo "======================================"
if command -v golangci-lint &> /dev/null; then
    if golangci-lint run --timeout=5m 2>&1 | tee "$BUILD_DIR/lint.log"; then
        echo -e "${GREEN}✓ Linting passed${NC}"
    else
        echo -e "${YELLOW}⚠ Linting issues found (non-fatal)${NC}"
    fi
else
    echo -e "${YELLOW}⚠ golangci-lint not installed, skipping${NC}"
fi
echo ""

# Step 3: Checkout rAthena Database
echo -e "${YELLOW}Step 3: Checking out rAthena Database${NC}"
echo "======================================"
cd "$DB_DIR"
if git clone --depth 1 --branch "$RATHENA_BRANCH" "$RATHENA_REPO" rathena; then
    echo -e "${GREEN}✓ rAthena cloned${NC}"
    
    # Create database archive
    cd rathena
    tar -czf "$DB_DIR/rathena-db-official.tar.gz" db/
    cd "$DB_DIR"
    sha256sum rathena-db-official.tar.gz > rathena-db-official.tar.gz.sha256
    
    echo -e "${GREEN}✓ Database archived${NC}"
    echo "  Archive: rathena-db-official.tar.gz"
    echo "  Size: $(du -h rathena-db-official.tar.gz | cut -f1)"
    echo "  Checksum: $(cat rathena-db-official.tar.gz.sha256 | cut -d' ' -f1 | cut -c1-16)..."
else
    echo -e "${RED}✗ Failed to clone rAthena${NC}"
    exit 1
fi
echo ""

# Step 4: Build Binaries
echo -e "${YELLOW}Step 4: Building Binaries${NC}"
echo "======================================"

# Get version
VERSION="1.0.0-test"
BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
DB_VARIANT="official"

# Build for current platform
cd "$(dirname "$BUILD_DIR")"
echo "Building for current platform..."

BINARY_NAME="gokorecalc"
if [ "$(uname -s)" = "MINGW"* ] || [ "$(uname -s)" = "MSYS"* ]; then
    BINARY_NAME="${BINARY_NAME}.exe"
fi

if CGO_ENABLED=0 go build \
    -ldflags="-s -w -X 'main.Version=$VERSION' -X 'main.BuildDate=$BUILD_DATE' -X 'main.DBVariant=$DB_VARIANT'" \
    -o "$BUILD_DIR/$BINARY_NAME" \
    ./cmd/gokorecalc; then
    echo -e "${GREEN}✓ Binary built${NC}"
    echo "  Binary: $BINARY_NAME"
    echo "  Size: $(du -h $BUILD_DIR/$BINARY_NAME | cut -f1)"
else
    echo -e "${RED}✗ Build failed${NC}"
    exit 1
fi
echo ""

# Step 5: Create Release Package
echo -e "${YELLOW}Step 5: Creating Release Package${NC}"
echo "======================================"

PLATFORM="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
if [ "$ARCH" = "x86_64" ]; then
    ARCH="amd64"
fi

PACKAGE_NAME="gokorecalc-v$VERSION-$PLATFORM-$ARCH-$DB_VARIANT"
PACKAGE_DIR="$RELEASE_DIR/$PACKAGE_NAME"

mkdir -p "$PACKAGE_DIR"

# Copy binary
cp "$BUILD_DIR/$BINARY_NAME" "$PACKAGE_DIR/"
chmod +x "$PACKAGE_DIR/$BINARY_NAME" 2>/dev/null || true

# Extract and copy database
tar -xzf "$DB_DIR/rathena-db-official.tar.gz" -C "$PACKAGE_DIR/"

# Copy documentation
cp README.md "$PACKAGE_DIR/" 2>/dev/null || echo "# goKoreCalcSDK" > "$PACKAGE_DIR/README.md"
echo "MIT License" > "$PACKAGE_DIR/LICENSE"

# Create quickstart guide
cat > "$PACKAGE_DIR/QUICKSTART.txt" << 'EOF'
goKoreCalcSDK Quick Start
=========================

The database is bundled - no additional downloads needed!

Basic Usage:
  ./gokorecalc monster Poring
  ./gokorecalc matchup character.json "Orc Warrior"
  ./gokorecalc find character.json --min-success 80
  ./gokorecalc version

Documentation: https://github.com/lenaxia/goKoreCalcSDK
EOF

# Create database metadata
cat > "$PACKAGE_DIR/database-info.json" << EOF
{
  "variant": "$DB_VARIANT",
  "source_repo": "$RATHENA_REPO",
  "source_branch": "$RATHENA_BRANCH",
  "build_date": "$BUILD_DATE",
  "version": "$VERSION"
}
EOF

# Create archive
cd "$RELEASE_DIR"
tar -czf "${PACKAGE_NAME}.tar.gz" "$PACKAGE_NAME"
sha256sum "${PACKAGE_NAME}.tar.gz" > "${PACKAGE_NAME}.tar.gz.sha256"

echo -e "${GREEN}✓ Release package created${NC}"
echo "  Package: ${PACKAGE_NAME}.tar.gz"
echo "  Size: $(du -h ${PACKAGE_NAME}.tar.gz | cut -f1)"
echo "  Checksum: $(cat ${PACKAGE_NAME}.tar.gz.sha256 | cut -d' ' -f1 | cut -c1-16)..."
echo ""

# Step 6: Verify Package
echo -e "${YELLOW}Step 6: Verifying Package${NC}"
echo "======================================"

# Verify checksum
if sha256sum -c "${PACKAGE_NAME}.tar.gz.sha256"; then
    echo -e "${GREEN}✓ Checksum verified${NC}"
else
    echo -e "${RED}✗ Checksum verification failed${NC}"
    exit 1
fi

# List package contents
echo ""
echo "Package contents:"
tar -tzf "${PACKAGE_NAME}.tar.gz" | head -20
TOTAL_FILES=$(tar -tzf "${PACKAGE_NAME}.tar.gz" | wc -l)
if [ $TOTAL_FILES -gt 20 ]; then
    echo "... and $(($TOTAL_FILES - 20)) more files"
fi
echo ""

# Test binary
echo "Testing binary..."
if "$PACKAGE_DIR/$BINARY_NAME" version; then
    echo -e "${GREEN}✓ Binary runs successfully${NC}"
else
    echo -e "${RED}✗ Binary test failed${NC}"
    exit 1
fi
echo ""

# Summary
echo "======================================"
echo -e "${GREEN}CI/CD Test Complete!${NC}"
echo "======================================"
echo ""
echo "Build artifacts:"
echo "  Build Directory: $BUILD_DIR"
echo "  Database Archive: $DB_DIR/rathena-db-official.tar.gz"
echo "  Binary: $BUILD_DIR/$BINARY_NAME"
echo "  Release Package: $RELEASE_DIR/${PACKAGE_NAME}.tar.gz"
echo ""
echo "To test the package:"
echo "  cd $RELEASE_DIR"
echo "  tar -xzf ${PACKAGE_NAME}.tar.gz"
echo "  cd $PACKAGE_NAME"
echo "  ./$BINARY_NAME monster Poring --db ./db"
echo ""
echo -e "${GREEN}✓ All tests passed!${NC}"
