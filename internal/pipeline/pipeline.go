package pipeline

import (
	"context"
	"errors"
	"sync"

	"github.com/GuiCezaF/study-bot/internal/note"
	"github.com/GuiCezaF/study-bot/internal/provider"
)

var ErrBusy = errors.New("still generating")

type Pipeline struct {
	provider provider.Provider
	notesDir string
	mu       sync.Mutex
	busy     bool
}

func NewPipeline(prov provider.Provider, dir string) *Pipeline {
	return &Pipeline{
		provider: prov,
		notesDir: dir,
	}
}

// IsBusy returns whether the pipeline is currently processing a note.
func (p *Pipeline) IsBusy() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.busy
}

// Process generates a note from text and saves it. It returns ErrBusy if already processing.
func (p *Pipeline) Process(ctx context.Context, text string) (string, error) {
	p.mu.Lock()
	if p.busy {
		p.mu.Unlock()
		return "", ErrBusy
	}
	p.busy = true
	p.mu.Unlock()

	defer func() {
		p.mu.Lock()
		p.busy = false
		p.mu.Unlock()
	}()

	studyNote, err := p.provider.Generate(ctx, text)
	if err != nil {
		return "", err
	}

	return note.Write(p.notesDir, studyNote)
}
