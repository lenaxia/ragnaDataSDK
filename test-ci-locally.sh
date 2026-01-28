#!/bin/bash
# Test script to simulate CI behavior locally
set -e

echo "================================"
echo "Running CI Tests Locally"
echo "================================"
echo ""

echo "1. Running go vet..."
go vet ./...
echo "✓ go vet passed"
echo ""

echo "2. Running tests (without race detector for speed)..."
echo "   This simulates CI but runs faster locally"
timeout 180 go test -short -run='Test' ./...
echo "✓ Tests passed"
echo ""

echo "3. Checking test count..."
TEST_COUNT=$(go test -list='Test' ./pkg/ragnarokSDK 2>&1 | grep -c "^Test")
EXAMPLE_COUNT=$(go test -list='Example' ./pkg/ragnarokSDK 2>&1 | grep -c "^Example")
echo "   Test functions: $TEST_COUNT"
echo "   Example functions (excluded): $EXAMPLE_COUNT"
echo ""

echo "================================"
echo "✓ All CI checks passed locally!"
echo "================================"
echo ""
echo "Note: CI also runs with -race flag which adds 5-10x overhead"
echo "Expected CI time: 10-15 minutes with race detector"
