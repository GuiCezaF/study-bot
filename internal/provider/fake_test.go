package provider

import (
	"context"
	"testing"
)

func TestFakeProvider(t *testing.T) {
	p := NewFakeProvider()

	if p.Name() != "fake" {
		t.Errorf("expected name fake, got %s", p.Name())
	}

	ctx := context.Background()
	note, err := p.Generate(ctx, "hello world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if note.Title != "Nota de Estudo Fake" {
		t.Errorf("expected note title 'Nota de Estudo Fake', got '%s'", note.Title)
	}
}
