package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	TelegramBotToken string
	AllowedUserID    int64
	DefaultProvider  string
	StatePath        string
}

func Load() (*Config, error) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil, errors.New("TELEGRAM_BOT_TOKEN is required")
	}

	allowedIDStr := os.Getenv("ALLOWED_TELEGRAM_USER_ID")
	if allowedIDStr == "" {
		return nil, errors.New("ALLOWED_TELEGRAM_USER_ID is required")
	}

	allowedID, err := strconv.ParseInt(allowedIDStr, 10, 64)
	if err != nil {
		return nil, errors.New("ALLOWED_TELEGRAM_USER_ID must be an integer")
	}

	provider := os.Getenv("DEFAULT_PROVIDER")
	if provider == "" {
		provider = "gemini"
	}

	statePath := os.Getenv("STATE_PATH")
	if statePath == "" {
		statePath = "./state.json"
	}

	return &Config{
		TelegramBotToken: token,
		AllowedUserID:    allowedID,
		DefaultProvider:  provider,
		StatePath:        statePath,
	}, nil
}
