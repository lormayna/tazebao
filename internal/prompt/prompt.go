package prompt

import (
	"fmt"
	"os"
	"strings"
	"text/template"

	"github.com/lormayna/tazebao/internal/config"
	"github.com/lormayna/tazebao/internal/db"
)

const defaultPromptTemplateFile = "promptTemplate.md"

func GenerateMarkdown(userPromptFile string, totalItems int) (string, error) {
	// 1. Read the template file
	content, err := os.ReadFile(defaultPromptTemplateFile)
	if err != nil {
		return "", fmt.Errorf("could not read file: %w", err)
	}

	// 2. Parse the template
	tmpl, err := template.New("markdown").Parse(string(content))
	if err != nil {
		return "", fmt.Errorf("could not parse template: %w", err)
	}
	userContent, err := os.ReadFile(userPromptFile)
	if err != nil {
		return "", fmt.Errorf("could not read user prompt file: %w", err)
	}
	userPrompt := strings.TrimSpace(string(userContent))
	lastLinkscount := config.MaxNewsCount * 2 // Get the links of the last 2 newsletters to avoid duplicates
	lastLinks, err := db.GetLastURLs(lastLinkscount)
	if err != nil {
		return "", fmt.Errorf("could not get last URLs: %w", err)
	}
	// 3. Prepare data (matching the keys in your template)
	data := map[string]interface{}{
		"UserPrompt": userPrompt,
		"TotalItems": totalItems,
		"LastLinks":  lastLinks,
	}

	// 4. Execute template into a strings.Builder
	var out strings.Builder
	err = tmpl.Execute(&out, data)
	if err != nil {
		return "", fmt.Errorf("could not execute template: %w", err)
	}
	return out.String(), nil
}
