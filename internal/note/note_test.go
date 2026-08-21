package note

import (
	"strings"
	"testing"
	"time"
)

func TestStudyNote_Render(t *testing.T) {
	n := &StudyNote{
		Title:       "Test Note",
		Date:        time.Date(2023, 10, 1, 12, 0, 0, 0, time.UTC),
		Tags:        []string{"t1", "t2"},
		Source:      "test-source",
		Provider:    "test-provider",
		Summary:     "Test summary",
		KeyConcepts: "- Concept 1",
		Exercises:   "1. Ex 1",
		Solutions:   "1. Sol 1",
	}

	out := n.Render()
	if !strings.Contains(out, `title: "Test Note"`) {
		t.Errorf("missing title in output: %s", out)
	}
	if !strings.Contains(out, `tags:
  - t1
  - t2`) {
		t.Errorf("missing/invalid tags in output: %s", out)
	}
	if !strings.Contains(out, `## Resumo

Test summary`) {
		t.Errorf("missing summary in output: %s", out)
	}
}

func TestSlug(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello World", "hello-world"},
		{"Hello@World!", "hello-world"},
		{"This is a very long title that should probably be truncated right here or maybe a bit later", "this-is-a-very-long-title-that-should-probably-be"},
	}

	for _, test := range tests {
		result := Slug(test.input)
		if result != test.expected {
			t.Errorf("expected %s, got %s for input %s", test.expected, result, test.input)
		}
	}
}
