package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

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

func AnalyzeFileChanges(ctx context.Context, _ *mcp.CallToolRequest, input AnalyzeFileChangesInput) (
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
		var err error
		workingDir, err = os.Getwd()
		if err != nil {
			return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get current directory: %w", err)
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
	filesChanged, err := runGitCommand("diff", "--name-status", fmt.Sprintf("%s...HEAD", baseBranch))
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get changed files: %w", err)
	}

	// Get diff statistics
	statistics, err := runGitCommand("diff", "--stat", fmt.Sprintf("%s...HEAD", baseBranch))
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get diff statistics: %w", err)
	}

	// Get commit messages
	commits, err := runGitCommand("log", "--oneline", fmt.Sprintf("%s..HEAD", baseBranch))
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get commits: %w", err)
	}

	// Get the actual diff if requested
	var diffContent string
	var truncated bool
	var totalDiffLines int

	if input.IncludeDiff {
		diffOutput, err := runGitCommand("diff", fmt.Sprintf("%s...HEAD", baseBranch))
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
	// Create a server for analyzing file changes in git repositories.
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "pull-request-analyzer",
		Version: "v1.0.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "analyze-file-changes",
		Description: "Analyze file changes in a git repository by comparing against a base branch",
	}, AnalyzeFileChanges)

	// Run the server over stdin/stdout, until the client disconnects.
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
