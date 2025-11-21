# Pull Request Analyzer MCP Server

A Model Context Protocol (MCP) server that analyzes git repository changes by comparing against a base branch.

## Features

- **File Change Analysis**: List all modified, added, and deleted files
- **Diff Statistics**: Show summary statistics of changes
- **Commit History**: Display commits between base and current branch
- **Full Diff Output**: Optional detailed diff with smart truncation
- **Configurable Base Branch**: Compare against any branch (default: main)
- **Working Directory Support**: Analyze repositories in any directory

## Building

### Quick Build
```bash
# Simple build (version: "dev")
go build -o pull-request-analyzer

# Build with timestamp version
go build -ldflags "-X main.version=$(date +%Y%m%d.%H%M%S)" -o pull-request-analyzer
```

### Using Build Script
```bash
# Use the provided build script for timestamp versioning
./build.sh
```

### Build Options
The version can be set at build time using Go's ldflags:

```bash
# Timestamp version (YYYYMMDD.HHMMSS)
go build -ldflags "-X main.version=$(date +%Y%m%d.%H%M%S)" -o pull-request-analyzer

# Git commit hash
go build -ldflags "-X main.version=$(git rev-parse --short HEAD)" -o pull-request-analyzer

# Custom version
go build -ldflags "-X main.version=v1.2.3" -o pull-request-analyzer
```

## Usage

### Transport Modes

The server supports multiple transport modes:

```bash
# HTTP mode (default) - Best for web applications and API access
./pull-request-analyzer -transport http -addr :8080

# SSE mode - Server-Sent Events for real-time updates
./pull-request-analyzer -transport sse -addr :8080

# stdio mode - For MCP client integration (Claude Desktop, etc.)
./pull-request-analyzer -transport stdio
```

### Command Line Options

```bash
./pull-request-analyzer [options]

Options:
  -transport string
        Transport mode: stdio, http, or sse (default "http")
  -addr string
        Address to listen on for HTTP/SSE transports (default ":8080")
  -help
        Show help message
```

### MCP Tool Parameters

The server provides the `analyze-file-changes` tool with these parameters:

- `baseBranch` (string, default: "main"): Base branch to compare against
- `includeDiff` (bool, default: true): Include full diff content
- `maxDiffLines` (int, default: 500): Maximum number of diff lines
- `workingDirectory` (string, optional): Directory to run git commands in

### Usage Examples

#### HTTP Mode (Default)
```bash
# Start HTTP server
./pull-request-analyzer -transport http -addr :8080

# The server will be accessible at http://localhost:8080
# Use with MCP clients that support HTTP transport
```

#### SSE Mode
```bash
# Start SSE server
./pull-request-analyzer -transport sse -addr :8080

# Connect with SSE clients at http://localhost:8080
# Provides real-time streaming updates
```

#### Stdio Mode
```bash
# Start stdio server (for MCP clients like Claude Desktop)
./pull-request-analyzer -transport stdio

# Add to your MCP client configuration:
# {
#   "mcpServers": {
#     "pull-request-analyzer": {
#       "command": "/path/to/pull-request-analyzer",
#       "args": ["-transport", "stdio"]
#     }
#   }
# }
```

## Tool Output

The tool returns structured JSON with:

- `baseBranch`: The base branch used for comparison
- `filesChanged`: List of changed files with status (git diff --name-status)
- `statistics`: Summary statistics (git diff --stat)
- `commits`: One-line commit messages between branches
- `diff`: Full diff content (if requested)
- `truncated`: Whether diff output was truncated
- `totalDiffLines`: Total number of diff lines

## Requirements

- Go 1.21 or later
- Git installed and available in PATH
- Repository must be a valid git repository
- Base branch must exist in the repository