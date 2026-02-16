#!/bin/bash

set -e

echo "Building MCP server..."
go build -o bin/mcp-server ./cmd/mcp-server

echo "Checking for running aria2..."
if pgrep -f "aria2c.*--enable-rpc" > /dev/null; then
    echo "aria2 is already running"
else
    echo "Starting aria2 daemon..."
    aria2c --enable-rpc --rpc-listen-port=6800 -d "$HOME/Downloads" &
    ARIA2_PID=$!
    echo "Waiting for aria2 to start..."
    sleep 2
fi

echo ""
echo "Running integration tests..."
echo ""

# Test 1: Check aria2 is running
echo "Test 1: Check aria2 version via RPC"
curl -s http://localhost:6800/jsonrpc \
  -X POST \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":"1","method":"aria2.getVersion","params":[]}' | grep -q "version" && echo "✅ Test 1 passed" || echo "❌ Test 1 failed"

# Test 2: Start a download
echo ""
echo "Test 2: Start a download"
RESPONSE=$(curl -s http://localhost:6800/jsonrpc \
  -X POST \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":"1","method":"aria2.addUri","params":[["https://example.com/file.zip"]]}')

if echo "$RESPONSE" | grep -q "result"; then
    echo "✅ Test 2 passed - download started"
    GID=$(echo "$RESPONSE" | grep -o '"result":"[^"]*"' | cut -d'"' -f4)
    echo "   Download GID: $GID"
else
    echo "❌ Test 2 failed - could not start download"
    echo "   Response: $RESPONSE"
fi

# Test 3: Check global status
echo ""
echo "Test 3: Check global status"
curl -s http://localhost:6800/jsonrpc \
  -X POST \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":"1","method":"aria2.getGlobalStat","params":[]}' | grep -q "numActive" && echo "✅ Test 3 passed" || echo "❌ Test 3 failed"

echo ""
echo "Integration tests complete!"

# Only kill aria2 if we started it
if [ -n "$ARIA2_PID" ]; then
    echo "Cleaning up..."
    kill $ARIA2_PID 2>/dev/null || true
fi
