package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"pull-request-mcp-server/pkg/git"
	"pull-request-mcp-server/pkg/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Version can be set at build time using ldflags
// Example: go build -ldflags "-X main.version=$(date +%Y%m%d.%H%M%S)"
var version = "dev"

func main() {
	// Define command-line flags
	var (
		transport = flag.String("transport", "http", "Transport mode: stdio, http, or sse")
		addr      = flag.String("addr", ":8080", "Address to listen on for HTTP/SSE transports (default: localhost:8080)")
		help      = flag.Bool("help", false, "Show help message")
	)
	flag.Parse()

	if *help {
		fmt.Printf("Pull Request Analyzer MCP Server (version: %s)\n\n", version)
		fmt.Println("Usage:")
		flag.PrintDefaults()
		fmt.Println("\nTransport modes:")
		fmt.Println("  stdio - Standard input/output (for MCP client integration)")
		fmt.Println("  http  - HTTP server (default)")
		fmt.Println("  sse   - Server-Sent Events")
		return
	}

	// Create a server for analyzing file changes in git repositories.
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "pull-request-analyzer",
		Version: version,
	}, nil)

	// Create the real GitRunner for production use
	gitRunner := git.NewGitRunner()

	// Create wrapper function that includes the GitRunner
	analyzeFileChangesWrapper := func(ctx context.Context, req *mcp.CallToolRequest, input tools.AnalyzeFileChangesInput) (*mcp.CallToolResult, tools.AnalyzeFileChangesOutput, error) {
		return tools.AnalyzeFileChanges(ctx, req, input, gitRunner)
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "analyze-file-changes",
		Description: "Analyze file changes in a git repository by comparing against a base branch",
	}, analyzeFileChangesWrapper)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list-pr-templates",
		Description: "List available PR templates with their content",
	}, tools.ListPRTemplates)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "suggest-template",
		Description: "Suggest the most appropriate PR template based on changes analysis and change type",
	}, tools.SuggestTemplate)

	// Select transport based on command-line flag
	ctx := context.Background()
	var err error
	serverName := "pull-request-analyzer"

	switch *transport {
	case "stdio":
		log.Printf("Starting MCP server '%s' version:%s on stdio", serverName, version)
		err = server.Run(ctx, &mcp.StdioTransport{})

	case "http":
		log.Printf("Starting MCP server '%s' v%s on %s in HTTP mode", serverName, version, *addr)
		handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
			return server
		}, nil)
		err = http.ListenAndServe(*addr, handler)

	case "sse":
		log.Printf("Starting MCP server '%s' v%s on %s in SSE mode", serverName, version, *addr)
		handler := mcp.NewSSEHandler(func(req *http.Request) *mcp.Server {
			return server
		}, nil)
		err = http.ListenAndServe(*addr, handler)

	default:
		log.Fatalf("Unknown transport mode: %s. Valid options: stdio, http, sse", *transport)
	}

	if err != nil {
		log.Fatal(err)
	}
}
