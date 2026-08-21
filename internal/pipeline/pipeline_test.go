package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/GuiCezaF/study-bot/internal/provider"
)

func TestPipeline_Concurrency(t *testing.T) {
	dir := t.TempDir()
	prov := provider.NewFakeProvider()
	pipe := NewPipeline(prov, dir)

	// Start first process in background
	ctx := context.Background()

	ch := make(chan error)
	go func() {
		_, err := pipe.Process(ctx, "first")
		ch <- err
	}()

	// Small delay to ensure the goroutine acquires the lock
	time.Sleep(100 * time.Millisecond)

	// Attempt second process while first is running
	_, err := pipe.Process(ctx, "second")
	if err != ErrBusy {
		t.Errorf("expected ErrBusy, got %v", err)
	}

	// Wait for first to finish
	errFirst := <-ch
	if errFirst != nil {
		t.Errorf("unexpected error on first process: %v", errFirst)
	}

	// Third process should succeed now
	path, errThird := pipe.Process(ctx, "third")
	if errThird != nil {
		t.Errorf("unexpected error on third process: %v", errThird)
	}
	if !strings.HasSuffix(path, ".md") {
		t.Errorf("expected md file path, got %s", path)
	}
}
