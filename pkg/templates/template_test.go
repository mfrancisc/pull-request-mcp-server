package templates

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTemplate(t *testing.T) {
	tests := []struct {
		name         string
		templateName string
		expectError  bool
		contains     []string // Words/phrases that should be in the template content
	}{
		{
			name:         "Valid feature template",
			templateName: "feature.md",
			expectError:  false,
			contains:     []string{"## New Feature", "Description", "Motivation", "Implementation", "Testing"},
		},
		{
			name:         "Non-existent template",
			templateName: "nonexistent.md",
			expectError:  true,
			contains:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, err := GetTemplate(tt.templateName)

			// Check error expectation
			if tt.expectError {
				if err == nil {
					t.Errorf("GetTemplate(%q) expected error, but got none", tt.templateName)
				}
				require.Error(t, err, "GetTemplate(%q) expected error, but got none", tt.templateName)
				return
			}

			// Check no error for valid cases
			require.NoError(t, err, "GetTemplate(%q) expected no error, but got one", tt.templateName)
			assert.NotEmpty(t, content, "GetTemplate(%q) expected non empty string", tt.templateName)

			// Check that all expected strings are present
			for _, expected := range tt.contains {
				if !strings.Contains(content, expected) {
					t.Errorf("GetTemplate(%q) content missing expected string %q", tt.templateName, expected)
				}
			}
		})
	}
}

func TestListTemplates(t *testing.T) {
	templates, err := ListTemplates()
	if err != nil {
		t.Fatalf("ListTemplates() unexpected error: %v", err)
	}

	// Check that we have templates
	if len(templates) == 0 {
		t.Error("ListTemplates() returned no templates")
	}

	// Check that expected templates are present
	expectedTemplates := []string{
		"bug.md",
		"feature.md",
		"docs.md",
		"performance.md",
		"refactor.md",
		"security.md",
		"test.md",
	}

	for _, expected := range expectedTemplates {
		found := false
		for _, template := range templates {
			if template == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("ListTemplates() missing expected template: %s", expected)
		}
	}

	// Check that all returned templates end with .md
	for _, template := range templates {
		if !strings.HasSuffix(template, ".md") {
			t.Errorf("ListTemplates() returned non-markdown file: %s", template)
		}
	}
}

func TestGetTemplateType(t *testing.T) {
	tests := []struct {
		name         string
		filename     string
		expectedType string
	}{
		{
			name:         "Existing template should return expected type",
			filename:     "bug.md",
			expectedType: "Bug Report",
		},
		{
			name:         "Non existing template should return default type",
			filename:     "nonexisting.md",
			expectedType: "Feature Request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetTemplateType(tt.filename)
			if result != tt.expectedType {
				t.Errorf("GetTemplateType(%q) = %q, want %q", tt.filename, result, tt.expectedType)
			}
		})
	}
}
