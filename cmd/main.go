package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/GuiCezaF/study-bot/internal/config"
	"github.com/GuiCezaF/study-bot/internal/pipeline"
	"github.com/GuiCezaF/study-bot/internal/provider"
	"github.com/GuiCezaF/study-bot/internal/telegram"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	prov := provider.NewFakeProvider()
	pipe := pipeline.NewPipeline(prov, "./notes")

	bot, err := telegram.NewBot(cfg.TelegramBotToken, cfg.AllowedUserID, pipe)
	if err != nil {
		log.Fatalf("Failed to create telegram bot: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		log.Println("Received termination signal, shutting down...")
		cancel()
	}()

	log.Println("Starting Telegram bot...")
	bot.Run(ctx)
	log.Println("Bot gracefully stopped.")
}
