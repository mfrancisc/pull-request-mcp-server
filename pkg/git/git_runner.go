package git

import (
	"context"
	"os/exec"
	"strings"
)

// GitCommand interface defines the contract for running git commands
type GitCommand interface {
	RunCommand(ctx context.Context, workingDir string, args ...string) (string, error)
}

// GitRunner implements GitCommand using actual git command execution
type GitRunner struct{}

// NewGitRunner creates a new instance of GitCommand
func NewGitRunner() *GitRunner {
	return &GitRunner{}
}

// RunCommand executes a git command with the given arguments in the specified working directory
func (r *GitRunner) RunCommand(ctx context.Context, workingDir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = workingDir
	output, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(output)), err
}
