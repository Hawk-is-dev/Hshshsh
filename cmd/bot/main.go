package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"music-bot/internal/bot"
	"music-bot/internal/config"
	"music-bot/internal/telegram"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := bot.New(telegram.New(cfg.BotToken)).Run(ctx); err != nil {
		slog.Error("bot band", "error", err)
		os.Exit(1)
	}
}
