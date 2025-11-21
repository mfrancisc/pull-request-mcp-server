package tools

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListPRTemplates(t *testing.T) {
	// Create context and empty request for the function call
	ctx := context.Background()
	var req *mcp.CallToolRequest
	input := ListPRTemplatesInput{}

	// Call the function
	result, output, err := ListPRTemplates(ctx, req, input)

	// Verify no error occurred
	require.NoError(t, err, "ListPRTemplates should not return an error")

	// Verify result is nil (as expected in the implementation)
	assert.Nil(t, result, "ListPRTemplates should return nil for mcp.CallToolResult")

	// Verify output structure
	assert.NotNil(t, output, "ListPRTemplatesOutput should not be nil")
	assert.NotNil(t, output.Templates, "Templates slice should not be nil")

	// Verify we have more than 0 entries
	assert.Greater(t, len(output.Templates), 0, "Templates should contain at least one entry")

	// Verify the first template object has the expected structure
	firstTemplate := output.Templates[0]

	// Check that filename is not empty
	assert.NotEmpty(t, firstTemplate.Filename, "First template should have a non-empty filename")

	// Check that type is not empty
	assert.NotEmpty(t, firstTemplate.Type, "First template should have a non-empty type")

	// Check that content is not empty
	assert.NotEmpty(t, firstTemplate.Content, "First template should have non-empty content")

	// Additional validation: verify filename ends with .md
	assert.Contains(t, firstTemplate.Filename, ".md", "Template filename should have .md extension")

	// Verify all templates have the required fields populated
	for i, template := range output.Templates {
		assert.NotEmpty(t, template.Filename, "Template %d should have a non-empty filename", i)
		assert.NotEmpty(t, template.Type, "Template %d should have a non-empty type", i)
		assert.NotEmpty(t, template.Content, "Template %d should have non-empty content", i)
		assert.Contains(t, template.Filename, ".md", "Template %d filename should have .md extension", i)
	}

	// Verify we have expected template files (basic smoke test)
	templateNames := make([]string, len(output.Templates))
	for i, template := range output.Templates {
		templateNames[i] = template.Filename
	}

	// Check for some expected templates
	expectedTemplates := []string{"feature.md", "bug.md"}
	for _, expected := range expectedTemplates {
		assert.Contains(t, templateNames, expected, "Should contain %s template", expected)
	}
}
