package telegram

import (
	"context"
	"errors"
	"fmt"
	"time"

	"telegram-news/internal/service"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
)

func Run(
	ctx context.Context,
	token string,
	news *service.NewsService,
) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	bot, err := telego.NewBot(token)
	if err != nil {
		return fmt.Errorf("create bot: %w", err)
	}

	updates, err := bot.UpdatesViaLongPolling(ctx, nil)
	if err != nil {
		return fmt.Errorf("start polling: %w", err)
	}

	handler, err := th.NewBotHandler(bot, updates)
	if err != nil {
		return fmt.Errorf("create bot handler: %w", err)
	}

	RegisterHandlers(handler, news)

	startErr := handler.Start()

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	stopErr := handler.StopWithContext(shutdownCtx)

	return errors.Join(startErr, stopErr)
}
