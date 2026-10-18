package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	BotToken   string
	NewsAPIKey string
}

func Load() (Config, error) {
	cfg := Config{
		BotToken:   strings.TrimSpace(os.Getenv("BOT_TOKEN")),
		NewsAPIKey: strings.TrimSpace(os.Getenv("NEWS_API_KEY")),
	}

	var missing []string

	if cfg.BotToken == "" {
		missing = append(missing, "BOT_TOKEN")
	}

	if cfg.NewsAPIKey == "" {
		missing = append(missing, "NEWS_API_KEY")
	}

	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing config: %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}
