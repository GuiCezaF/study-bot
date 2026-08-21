package telegram

import (
	"context"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/GuiCezaF/study-bot/internal/pipeline"
)

type Bot struct {
	api      *tgbotapi.BotAPI
	ownerID  int64
	pipeline *pipeline.Pipeline
}

func NewBot(token string, ownerID int64, pipe *pipeline.Pipeline) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	return &Bot{
		api:      api,
		ownerID:  ownerID,
		pipeline: pipe,
	}, nil
}

func (b *Bot) Run(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping telegram bot...")
			b.api.StopReceivingUpdates()
			return
		case update := <-updates:
			if update.Message != nil {
				b.handleUpdate(ctx, update)
			}
		}
	}
}
