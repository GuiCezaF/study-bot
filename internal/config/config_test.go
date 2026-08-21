package config

import (
	"os"
	"testing"
)

func TestLoad_Success(t *testing.T) {
	os.Setenv("TELEGRAM_BOT_TOKEN", "fake-token")
	os.Setenv("ALLOWED_TELEGRAM_USER_ID", "12345")
	defer os.Unsetenv("TELEGRAM_BOT_TOKEN")
	defer os.Unsetenv("ALLOWED_TELEGRAM_USER_ID")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.TelegramBotToken != "fake-token" {
		t.Errorf("expected token fake-token, got %s", cfg.TelegramBotToken)
	}
	if cfg.AllowedUserID != 12345 {
		t.Errorf("expected id 12345, got %d", cfg.AllowedUserID)
	}
	if cfg.DefaultProvider != "gemini" {
		t.Errorf("expected default provider gemini, got %s", cfg.DefaultProvider)
	}
}

func TestLoad_MissingToken(t *testing.T) {
	os.Unsetenv("TELEGRAM_BOT_TOKEN")
	os.Setenv("ALLOWED_TELEGRAM_USER_ID", "12345")
	defer os.Unsetenv("ALLOWED_TELEGRAM_USER_ID")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoad_InvalidUserID(t *testing.T) {
	os.Setenv("TELEGRAM_BOT_TOKEN", "fake-token")
	os.Setenv("ALLOWED_TELEGRAM_USER_ID", "abc")
	defer os.Unsetenv("TELEGRAM_BOT_TOKEN")
	defer os.Unsetenv("ALLOWED_TELEGRAM_USER_ID")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
