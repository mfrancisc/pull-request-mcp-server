package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Version can be set at build time using ldflags
// Example: go build -ldflags "-X main.version=$(date +%Y%m%d.%H%M%S)"
var version = "dev"

type AnalyzeFileChangesInput struct {
	BaseBranch       string `json:"baseBranch" jsonschema:"the name of the base branch to compare against ( default: main )"`
	IncludeDiff      bool   `json:"includeDiff" jsonschema:"include the full diff content ( default: true )"`
	MaxDiffLines     int    `json:"maxDiffLines" jsonschema:"the maximum number of diff lines to show ( default: 500 )"`
	WorkingDirectory string `json:"workingDirectory,omitempty" jsonschema:"directory to run the git commands in ( default: current dir )"`
}

type AnalyzeFileChangesOutput struct {
	BaseBranch     string `json:"baseBranch" jsonschema:"the name of the base branch to compare against"`
	FilesChanged   string `json:"filesChanged" jsonschema:"the list of files that were changed"`
	Statistics     string `json:"statistics" jsonschema:"output of git diff --stat"`
	Commits        string `json:"commits" jsonschema:"list of commits from the git log command"`
	Diff           string `json:"diff" jsonschema:"output from git diff command"`
	Truncated      bool   `json:"truncated" jsonschema:"flag specifying if the output was truncated because too long"`
	TotalDiffLines int    `json:"totalDiffLines" jsonschema:"total number of diff lines found"`
}

func AnalyzeFileChanges(ctx context.Context, req *mcp.CallToolRequest, input AnalyzeFileChangesInput) (
	*mcp.CallToolResult,
	AnalyzeFileChangesOutput,
	error,
) {
	// Set default values
	baseBranch := input.BaseBranch
	if baseBranch == "" {
		baseBranch = "main"
	}

	maxDiffLines := input.MaxDiffLines
	if maxDiffLines == 0 {
		maxDiffLines = 500
	}

	// Determine working directory
	workingDir := input.WorkingDirectory
	if workingDir == "" {
		// Try to get working directory from MCP context first
		if rootsResult, err := req.Session.ListRoots(ctx, &mcp.ListRootsParams{}); err == nil && len(rootsResult.Roots) > 0 {
			// Get the first root - Claude Code sets this to the CWD
			root := rootsResult.Roots[0]
			if root.URI != "" {
				// Parse the URI to get the path
				if strings.HasPrefix(root.URI, "file://") {
					workingDir = strings.TrimPrefix(root.URI, "file://")
				} else {
					workingDir = root.URI
				}
			}
		}

		// If we still don't have a working directory, fall back to current directory
		if workingDir == "" {
			var err error
			workingDir, err = os.Getwd()
			if err != nil {
				return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get current directory: %w", err)
			}
		}
	}

	// Helper function to run git commands
	runGitCommand := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = workingDir
		output, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(output)), err
	}

	// Get list of changed files
	filesChanged, err := runGitCommand("diff", "--name-status", baseBranch)
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get changed files: %w", err)
	}

	// Get diff statistics
	statistics, err := runGitCommand("diff", "--stat", baseBranch)
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get diff statistics: %w", err)
	}

	// Get commit messages
	commits, err := runGitCommand("log", "--oneline", baseBranch)
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get commits: %w", err)
	}

	// Get the actual diff if requested
	var diffContent string
	var truncated bool
	var totalDiffLines int

	if input.IncludeDiff {
		diffOutput, err := runGitCommand("diff", baseBranch)
		if err != nil {
			return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get diff: %w", err)
		}

		diffLines := strings.Split(diffOutput, "\n")
		totalDiffLines = len(diffLines)

		if totalDiffLines > maxDiffLines {
			diffContent = strings.Join(diffLines[:maxDiffLines], "\n")
			diffContent += fmt.Sprintf("\n\n... Output truncated. Showing %d of %d lines ...", maxDiffLines, totalDiffLines)
			diffContent += "\n... Use maxDiffLines parameter to see more ..."
			truncated = true
		} else {
			diffContent = diffOutput
		}
	} else {
		diffContent = "Diff not included (set includeDiff=true to see full diff)"
	}

	result := AnalyzeFileChangesOutput{
		BaseBranch:     baseBranch,
		FilesChanged:   filesChanged,
		Statistics:     statistics,
		Commits:        commits,
		Diff:           diffContent,
		Truncated:      truncated,
		TotalDiffLines: totalDiffLines,
	}

	return nil, result, nil
}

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

	mcp.AddTool(server, &mcp.Tool{
		Name:        "analyze-file-changes",
		Description: "Analyze file changes in a git repository by comparing against a base branch",
	}, AnalyzeFileChanges)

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
