package provider

import (
	"context"

	"github.com/GuiCezaF/study-bot/internal/note"
)

type Provider interface {
	Generate(ctx context.Context, input string) (*note.StudyNote, error)
	Name() string
}
