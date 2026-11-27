package builder

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"md2web/internal/templates"
)

type PageData struct {
	Title          string
	Content        template.HTML
	CSS            template.CSS
	UserProtection bool
}

func WritePage(
	outputPath string,
	markdownHTML string,
	userProtection bool,
) error {
	// Read embedded CSS.
	css, err := templates.Assets.ReadFile("style.css")
	if err != nil {
		return fmt.Errorf("failed to read CSS: %w", err)
	}

	// Read embedded HTML layout.
	layout, err := templates.Assets.ReadFile("layout.html")
	if err != nil {
		return fmt.Errorf("failed to read HTML layout: %w", err)
	}

	// Parse HTML template.
	parsedTemplate, err := template.New("layout").Parse(string(layout))
	if err != nil {
		return fmt.Errorf("failed to parse HTML template: %w", err)
	}

	// Prepare template data.
	data := PageData{
		Title:          filepath.Base(outputPath),
		Content:        template.HTML(markdownHTML),
		CSS:            template.CSS(css),
		UserProtection: userProtection,
	}

	// Create output HTML file.
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	// Generate standalone HTML.
	if err := parsedTemplate.Execute(file, data); err != nil {
		return fmt.Errorf("failed to generate HTML: %w", err)
	}

	return nil
}
