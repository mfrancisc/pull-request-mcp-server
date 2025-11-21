package tools

import (
	"context"
	"fmt"
	"pull-request-mcp-server/pkg/templates"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SuggestTemplateOutput represents a template suggestion response
type SuggestTemplateOutput struct {
	RecommendedTemplate templates.Template `json:"recommended_template" jsonschema:"the recommended template based on the change summary and change type"`
	Reasoning           string             `json:"reasoning" jsonschema:"the reasoning text"`
	UsageHint           string             `json:"usage_hint" jsonschema:"the usage hint"`
}

type SuggestTemplateInput struct {
	ChangesSummary string `json:"changes_summary" jsonschema:"Your analysis of what the changes do"`
	ChangeType     string `json:"change_type" jsonschema:"The type of change you've identified (bug, feature, docs, refactor, test, etc.)"`
}

func SuggestTemplate(_ context.Context, _ *mcp.CallToolRequest, input SuggestTemplateInput) (
	*mcp.CallToolResult,
	SuggestTemplateOutput,
	error,
) {
	// Find matching template info based on change type
	templateInfo, exists := templates.TypeMapping[strings.ToLower(input.ChangeType)]
	if !exists {
		templateInfo = templates.TypeMapping["feature"] // Default to feature template
	}

	// Find the selected template from available templates
	var selectedTemplate templates.Template

	templateContent, err := templates.GetTemplate(templateInfo.Filename)
	if err != nil {
		return nil, SuggestTemplateOutput{}, fmt.Errorf("failed to read template %s: %w", templateInfo.Filename, err)
	}
	selectedTemplate = templates.Template{
		Filename: templateInfo.Filename,
		Type:     templateInfo.Description,
		Content:  templateContent,
	}

	result := SuggestTemplateOutput{
		RecommendedTemplate: selectedTemplate,
		Reasoning:           fmt.Sprintf("Based on your analysis: '%s', this appears to be a %s change.", input.ChangesSummary, input.ChangeType),
		UsageHint:           "fill out this template based on the specific changes in the PR.",
	}

	return nil, result, nil
}
