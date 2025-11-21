package templates

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed assets/*
var templateFS embed.FS

// GetTemplate returns the content of a template by name
func GetTemplate(name string) (string, error) {
	content, err := templateFS.ReadFile("assets/" + name)
	if err != nil {
		return "", fmt.Errorf("template %s not found: %w", name, err)
	}
	return string(content), nil
}

// ListTemplates returns a list of available template names
func ListTemplates() ([]string, error) {
	entries, err := templateFS.ReadDir("assets")
	if err != nil {
		return nil, fmt.Errorf("failed to read templates directory: %w", err)
	}

	var templates []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			templates = append(templates, entry.Name())
		}
	}
	return templates, nil
}

// Template represents a PR template with its content
type Template struct {
	Filename string `json:"filename"`
	Type     string `json:"type"`
	Content  string `json:"content"`
}

// TemplateInfo contains information about a template type
type TemplateInfo struct {
	Filename    string
	Description string
}

// TypeMapping maps type to template information
var TypeMapping = map[string]TemplateInfo{
	"bug":         {Filename: "bug.md", Description: "Bug Report"},
	"feature":     {Filename: "feature.md", Description: "Feature Request"},
	"docs":        {Filename: "docs.md", Description: "Documentation"},
	"refactor":    {Filename: "refactor.md", Description: "Refactoring"},
	"test":        {Filename: "test.md", Description: "Test"},
	"performance": {Filename: "performance.md", Description: "Performance Improvement"},
	"security":    {Filename: "security.md", Description: "Security Fix"},
}

// GetTemplateType determines the type based on filename
func GetTemplateType(filename string) string {
	name := strings.TrimSuffix(filename, ".md")
	if info, exists := TypeMapping[name]; exists {
		return info.Description
	}
	return "Feature Request"
}
