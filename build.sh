#!/bin/bash

# Build script for pull-request-analyzer MCP server
# Sets version to current timestamp

# Generate timestamp version
VERSION=$(date +%Y%m%d.%H%M%S)

echo "Building pull-request-analyzer version: $VERSION"

# Build with version injected via ldflags
go build -ldflags "-X main.version=$VERSION" -o pull-request-analyzer

echo "Build complete: pull-request-analyzer (version: $VERSION)"