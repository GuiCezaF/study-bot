package provider

import (
	"context"
	"time"

	"github.com/GuiCezaF/study-bot/internal/note"
)

type FakeProvider struct{}

func NewFakeProvider() *FakeProvider {
	return &FakeProvider{}
}

func (p *FakeProvider) Generate(ctx context.Context, input string) (*note.StudyNote, error) {
	// Simulate latency and context cancellation check
	select {
	case <-time.After(2 * time.Second):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return &note.StudyNote{
		Title:       "Nota de Estudo Fake",
		Date:        time.Now(),
		Tags:        []string{"fake", "teste"},
		Source:      "telegram-text",
		Provider:    p.Name(),
		Summary:     "Este é um resumo estático gerado pelo FakeProvider. O texto enviado foi recebido com sucesso.",
		KeyConcepts: "- Fake: Algo que não é real.\n- Estático: Que não muda.",
		Exercises:   "1. [Fácil] O que é o FakeProvider?\n2. [Médio] Como ele simula latência?\n3. [Difícil] Qual o propósito disso?\n4. [Muito Difícil] Como a concorrência afeta isso?",
		Solutions:   "1. Um provedor falso.\n2. Usando time.Sleep (ou time.After).\n3. Para testar a aplicação sem custos e testar o lock.\n4. O lock impede duas notas sendo geradas ao mesmo tempo.",
	}, nil
}

func (p *FakeProvider) Name() string {
	return "fake"
}
