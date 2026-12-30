// Package config settings ko environment variables se padhta hai.
package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct{ BotToken string }

func Load() (Config, error) {
	c := Config{BotToken: strings.TrimSpace(os.Getenv("BOT_TOKEN"))}
	if c.BotToken == "" {
		return c, errors.New("BOT_TOKEN set nahi hai")
	}
	return c, nil
}
