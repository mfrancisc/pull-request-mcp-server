package tools

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockGitRunner implements GitCommand for testing
type MockGitRunner struct {
	// Commands maps git command arguments to their expected output
	Commands map[string]string
}

// RunCommand returns mocked output based on the git command arguments
func (m *MockGitRunner) RunCommand(_ context.Context, _ string, args ...string) (string, error) {
	// Create a key from the command arguments
	key := ""
	for i, arg := range args {
		if i > 0 {
			key += " "
		}
		key += arg
	}

	// Return the mocked output for this command
	if output, exists := m.Commands[key]; exists {
		return output, nil
	}

	// Return default mocked output if no specific mock is set
	return "mocked git command output", nil
}

func TestAnalyzeFileChangesWithCustomInputParams(t *testing.T) {
	// Setup mock git runner with expected command outputs
	mockGitRunner := &MockGitRunner{
		Commands: map[string]string{
			"diff --name-status main": "M  test.go",
			"diff --stat main":        " test.go | 1 +\n 1 file changed, 1 insertion(+)",
			"log --oneline main":      "abc1234 Test commit",
			"diff main":               "diff --git",
		},
	}

	// Setup test input
	ctx := context.Background()
	var req *mcp.CallToolRequest
	input := AnalyzeFileChangesInput{
		BaseBranch:       "main",
		IncludeDiff:      true,
		MaxDiffLines:     500,
		WorkingDirectory: "/test/directory",
	}

	// Execute the function
	result, output, err := AnalyzeFileChanges(ctx, req, input, mockGitRunner)

	// Verify no error
	require.NoError(t, err, "AnalyzeFileChanges should not return an error")

	// Verify result is nil (as expected in implementation)
	assert.Nil(t, result, "AnalyzeFileChanges should return nil for mcp.CallToolResult")

	// Verify all expected fields are set
	assert.Equal(t, "main", output.BaseBranch, "BaseBranch should match input")

	assert.NotEmpty(t, output.FilesChanged, "FilesChanged should not be empty")
	assert.Contains(t, output.FilesChanged, "test.go", "FilesChanged should contain expected file")

	assert.NotEmpty(t, output.Statistics, "Statistics should not be empty")
	assert.Contains(t, output.Statistics, "1 file changed", "Statistics should contain expected summary")

	assert.NotEmpty(t, output.Commits, "Commits should not be empty")
	assert.Contains(t, output.Commits, "abc1234", "Commits should contain expected commit")
	assert.Contains(t, output.Commits, "Test commit", "Commits should contain expected commit message")

	assert.NotEmpty(t, output.Diff, "Diff should not be empty")
	assert.Contains(t, output.Diff, "diff --git", "Diff should contain git diff format")

	assert.False(t, output.Truncated, "Truncated should be false when diff is within limits")

	assert.Greater(t, output.TotalDiffLines, 0, "TotalDiffLines should be greater than 0")
}

func TestAnalyzeFileChangesDefaultInputParams(t *testing.T) {
	// Setup mock git runner
	mockGitRunner := &MockGitRunner{
		Commands: map[string]string{
			"diff --name-status main": "M  test.go",
			"diff --stat main":        " test.go | 1 +\n 1 file changed, 1 insertion(+)",
			"log --oneline main":      "abc1234 Test commit",
		},
	}

	// Setup test input with minimal data to test defaults
	ctx := context.Background()
	var req *mcp.CallToolRequest
	input := AnalyzeFileChangesInput{}

	// Execute the function
	_, output, err := AnalyzeFileChanges(ctx, req, input, mockGitRunner)

	// Verify no error
	require.NoError(t, err, "AnalyzeFileChanges should not return an error")

	// Verify defaults
	assert.Equal(t, "main", output.BaseBranch, "BaseBranch should default to 'main'")
	assert.Contains(t, output.Diff, "Diff not included", "Diff should indicate it was not included")
	assert.False(t, output.Truncated, "Truncated should be false when diff is not included")
	assert.Equal(t, 0, output.TotalDiffLines, "TotalDiffLines should be 0 when diff is not included")
}

func TestAnalyzeFileChangesDiffTruncation(t *testing.T) {
	// Setup mock git runner with long diff output
	var longDiff string
	for i := 0; i < 20; i++ {
		longDiff += "line " + strconv.Itoa(i) + " of diff content\n"
	}
	longDiff = strings.TrimSpace(longDiff)

	mockGitRunner := &MockGitRunner{
		Commands: map[string]string{
			"diff --name-status main": "M  test.go",
			"diff --stat main":        " test.go | 20 " + strings.Repeat("+", 20),
			"log --oneline main":      "abc1234 Test commit",
			"diff main":               longDiff,
		},
	}

	// Setup test input with small maxDiffLines to trigger truncation
	ctx := context.Background()
	var req *mcp.CallToolRequest
	input := AnalyzeFileChangesInput{
		BaseBranch:       "main",
		IncludeDiff:      true,
		MaxDiffLines:     10, // Small limit to trigger truncation
		WorkingDirectory: "/test/directory",
	}

	// Execute the function
	_, output, err := AnalyzeFileChanges(ctx, req, input, mockGitRunner)

	// Verify no error
	require.NoError(t, err, "AnalyzeFileChanges should not return an error")

	// Verify truncation occurred
	assert.True(t, output.Truncated, "Truncated should be true when diff exceeds maxDiffLines")
	assert.Equal(t, 20, output.TotalDiffLines, "TotalDiffLines should reflect actual line count")
	assert.Contains(t, output.Diff, "Output truncated", "Diff should contain truncation message")
	assert.Contains(t, output.Diff, "Showing 10 of 20 lines", "Diff should show truncation details")
}
