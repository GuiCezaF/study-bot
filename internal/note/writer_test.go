package note

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	dir := t.TempDir()

	n := &StudyNote{
		Title: "Test Write",
		Date:  time.Date(2023, 10, 1, 12, 0, 0, 0, time.UTC),
	}

	// First write
	path1, err := Write(dir, n)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedBase := "2023-10-01-test-write"
	if filepath.Base(path1) != expectedBase+".md" {
		t.Errorf("expected %s.md, got %s", expectedBase, filepath.Base(path1))
	}

	// Second write (duplicate name)
	path2, err := Write(dir, n)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filepath.Base(path2) != expectedBase+"-2.md" {
		t.Errorf("expected %s-2.md, got %s", expectedBase, filepath.Base(path2))
	}

	// Ensure file contents exist
	if _, err := os.Stat(path1); os.IsNotExist(err) {
		t.Errorf("file %s was not created", path1)
	}
	if _, err := os.Stat(path2); os.IsNotExist(err) {
		t.Errorf("file %s was not created", path2)
	}
}
