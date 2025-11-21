package tools

import (
	"context"
	"fmt"
	"pull-request-mcp-server/pkg/templates"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ListPRTemplatesInput struct {
	// No input parameters needed
}

type ListPRTemplatesOutput struct {
	Templates []templates.Template `json:"templates" jsonschema:"JSON array of available PR templates with their content"`
}

func ListPRTemplates(_ context.Context, _ *mcp.CallToolRequest, _ ListPRTemplatesInput) (
	*mcp.CallToolResult,
	ListPRTemplatesOutput,
	error,
) {
	templateList, err := templates.ListTemplates()
	if err != nil {
		return nil, ListPRTemplatesOutput{}, fmt.Errorf("failed to list templates: %w", err)
	}

	output := make([]templates.Template, 0, len(templateList))
	for _, templateName := range templateList {
		templateContent, err := templates.GetTemplate(templateName)
		if err != nil {
			return nil, ListPRTemplatesOutput{}, fmt.Errorf("failed to get template %s: %w", templateName, err)
		}

		output = append(output, templates.Template{
			Content:  templateContent,
			Filename: templateName,
			Type:     templates.GetTemplateType(templateName),
		})
	}
	return nil, ListPRTemplatesOutput{Templates: output}, nil
}
