package telegram

import (
	"context"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/GuiCezaF/study-bot/internal/auth"
)

func (b *Bot) handleUpdate(ctx context.Context, update tgbotapi.Update) {
	if !auth.IsOwner(update.Message.From.ID, b.ownerID) {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Bot de uso pessoal.")
		b.api.Send(msg)
		return
	}

	if update.Message.Text == "/start" {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Bot ativo! Envie texto para gerar uma Nota de Estudo.")
		b.api.Send(msg)
		return
	}

	text := update.Message.Text
	if text == "" {
		return
	}

	if b.pipeline.IsBusy() {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ainda estou gerando a nota anterior. Aguarde.")
		b.api.Send(msg)
		return
	}

	// Send ACK
	ackMsg := tgbotapi.NewMessage(update.Message.Chat.ID, "Recebido! Gerando Nota de Estudo…")
	b.api.Send(ackMsg)

	// Process in background
	go func() {
		// Create a background context for the generation, so it doesn't cancel if main context cancels immediately,
		// or pass the context. We'll just pass a background context to ensure it finishes.
		notePath, err := b.pipeline.Process(context.Background(), text)
		if err != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Erro ao gerar nota: %v", err))
			b.api.Send(msg)
			return
		}

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("✅ Nota de Estudo gerada: %s", notePath))
		b.api.Send(msg)
		log.Printf("Note generated at: %s", notePath)
	}()
}
