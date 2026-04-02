#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FRONTEND_DIR="$SCRIPT_DIR/src"
SERVER_DIR="$SCRIPT_DIR"

echo "Building frontend..."
cd "$FRONTEND_DIR"
npm install
npm run build

echo "Starting server..."
cd "$SERVER_DIR"
go mod tidy
go run .
