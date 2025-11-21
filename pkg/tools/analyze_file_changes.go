package tools

import (
	"context"
	"fmt"
	"os"
	"pull-request-mcp-server/pkg/git"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type AnalyzeFileChangesInput struct {
	BaseBranch       string `json:"baseBranch" jsonschema:"the name of the base branch to compare against ( default: main )"`
	IncludeDiff      bool   `json:"includeDiff" jsonschema:"include the full diff content ( default: false )"`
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

func AnalyzeFileChanges(ctx context.Context, req *mcp.CallToolRequest, input AnalyzeFileChangesInput, gitRunner git.GitCommand) (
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
	if workingDir == "" && req != nil && req.Session != nil {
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

	// Get list of changed files
	filesChanged, err := gitRunner.RunCommand(ctx, workingDir, "diff", "--name-status", baseBranch)
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get changed files: %w", err)
	}

	// Get diff statistics
	statistics, err := gitRunner.RunCommand(ctx, workingDir, "diff", "--stat", baseBranch)
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get diff statistics: %w", err)
	}

	// Get commit messages
	commits, err := gitRunner.RunCommand(ctx, workingDir, "log", "--oneline", baseBranch)
	if err != nil {
		return nil, AnalyzeFileChangesOutput{}, fmt.Errorf("failed to get commits: %w", err)
	}

	// Get the actual diff if requested
	var diffContent string
	var truncated bool
	var totalDiffLines int

	if input.IncludeDiff {
		diffOutput, err := gitRunner.RunCommand(ctx, workingDir, "diff", baseBranch)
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
