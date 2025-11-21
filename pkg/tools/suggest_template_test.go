package tools

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSuggestTemplate(t *testing.T) {
	tests := []struct {
		name                     string
		changesSummary           string
		changeType               string
		expectedTemplateType     string
		expectedFilename         string
		shouldContainInReasoning string
	}{
		{
			name:                     "Existing change type - bug",
			changesSummary:           "Fixed a null pointer exception in user authentication",
			changeType:               "bug",
			expectedTemplateType:     "Bug Report",
			expectedFilename:         "bug.md",
			shouldContainInReasoning: "bug change",
		},
		{
			name:                     "Non-existing change type should default to feature",
			changesSummary:           "Made some general improvements",
			changeType:               "enhancement",
			expectedTemplateType:     "Feature Request",
			expectedFilename:         "feature.md",
			shouldContainInReasoning: "enhancement change",
		},
		{
			name:                     "Empty change type should default to feature",
			changesSummary:           "Made some changes",
			changeType:               "",
			expectedTemplateType:     "Feature Request",
			expectedFilename:         "feature.md",
			shouldContainInReasoning: " change", // Will have empty string before "change"
		},
		{
			name:                     "Case insensitive - uppercase BUG",
			changesSummary:           "Fixed critical security vulnerability",
			changeType:               "BUG",
			expectedTemplateType:     "Bug Report",
			expectedFilename:         "bug.md",
			shouldContainInReasoning: "BUG change",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			ctx := context.Background()
			var req *mcp.CallToolRequest
			input := SuggestTemplateInput{
				ChangesSummary: tt.changesSummary,
				ChangeType:     tt.changeType,
			}

			// Execute
			result, output, err := SuggestTemplate(ctx, req, input)

			// Verify no error
			require.NoError(t, err, "SuggestTemplate should not return an error")

			// Verify result is nil (as expected in implementation)
			assert.Nil(t, result, "SuggestTemplate should return nil for mcp.CallToolResult")

			// Verify output structure is not empty
			assert.NotEmpty(t, output, "SuggestTemplateOutput should not be empty")

			// Verify recommended template
			assert.Equal(t, tt.expectedFilename, output.RecommendedTemplate.Filename, "Recommended template filename should match expected")
			assert.Equal(t, tt.expectedTemplateType, output.RecommendedTemplate.Type, "Recommended template type should match expected")
			assert.NotEmpty(t, output.RecommendedTemplate.Content, "Recommended template content should not be empty")

			// Verify reasoning contains expected text
			assert.Contains(t, output.Reasoning, tt.shouldContainInReasoning, "Reasoning should contain expected change type")
			assert.Contains(t, output.Reasoning, tt.changesSummary, "Reasoning should contain the changes summary")

			// Verify usage hint is provided
			assert.NotEmpty(t, output.UsageHint, "UsageHint should not be empty")
			assert.Contains(t, output.UsageHint, "template", "UsageHint should mention template")
		})
	}
}
