package note

import (
	"fmt"
	"os"
	"path/filepath"
)

func Write(dir string, n *StudyNote) (string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create notes directory: %w", err)
	}

	dateStr := n.Date.Format("2006-01-02")
	slug := Slug(n.Title)
	if slug == "" {
		slug = "note"
	}

	baseName := fmt.Sprintf("%s-%s", dateStr, slug)
	fileName := baseName + ".md"
	fullPath := filepath.Join(dir, fileName)

	// Check if file exists and deduplicate
	counter := 2
	for {
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			break
		}
		fileName = fmt.Sprintf("%s-%d.md", baseName, counter)
		fullPath = filepath.Join(dir, fileName)
		counter++
	}

	content := n.Render()

	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write note file: %w", err)
	}

	return fullPath, nil
}
