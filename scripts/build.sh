#!/bin/bash

# Build script for Dota 2 GSI Server

echo "🏗️ Building Dota 2 GSI Server..."

# Clean previous builds
echo "🧹 Cleaning previous builds..."
rm -f dota-gsi-server dota-gsi-server.exe

# Build for current platform
echo "🔨 Building for current platform..."
go build -o dota-gsi-server ./cmd/server

# Build for Windows (if not on Windows)
if [[ "$OSTYPE" != "msys" && "$OSTYPE" != "win32" ]]; then
    echo "🪟 Building for Windows..."
    GOOS=windows GOARCH=amd64 go build -o dota-gsi-server.exe ./cmd/server
fi

# Build for Linux (if not on Linux)
if [[ "$OSTYPE" != "linux-gnu"* ]]; then
    echo "🐧 Building for Linux..."
    GOOS=linux GOARCH=amd64 go build -o dota-gsi-server-linux ./cmd/server
fi

echo "✅ Build complete!"
echo "📦 Binaries:"
ls -la dota-gsi-server*
