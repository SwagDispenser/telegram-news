package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"telegram-news/internal/config"
	"telegram-news/internal/repository"
	"telegram-news/internal/service"
	"telegram-news/internal/telegram"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	newsRepository := repository.NewNewsAPIRepository(cfg.NewsAPIKey)
	newsService := service.NewNewsService(newsRepository)

	log.Println("Starting bot. Press Ctrl+C to stop.")

	return telegram.Run(ctx, cfg.BotToken, newsService)
}
