package telegram

import (
	"fmt"
	"log"

	"telegram-news/internal/service"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

func RegisterHandlers(
	handler *th.BotHandler,
	news *service.NewsService,
) {
	handler.HandleMessage(
		func(ctx *th.Context, message telego.Message) error {
			return sendText(
				ctx,
				message.Chat.ID,
				"Hello! Use /news to get the latest English news.",
			)
		},
		th.CommandEqual("start"),
	)

	handler.HandleMessage(
		func(ctx *th.Context, message telego.Message) error {
			articles, err := news.Latest(ctx)
			if err != nil {
				log.Printf("Failed to fetch news: %v", err)

				return sendText(
					ctx,
					message.Chat.ID,
					"Couldn't load the news. Please try again later.",
				)
			}

			if len(articles) == 0 {
				return sendText(ctx, message.Chat.ID, "No news found.")
			}

			for _, article := range articles {
				text := fmt.Sprintf(
					"%s\nSource: %s\n%s",
					article.Title,
					article.Source,
					article.URL,
				)

				if err := sendText(ctx, message.Chat.ID, text); err != nil {
					return fmt.Errorf("send article: %w", err)
				}
			}

			return nil
		},
		th.CommandEqual("news"),
	)
}

func sendText(ctx *th.Context, chatID int64, text string) error {
	_, err := ctx.Bot().SendMessage(
		ctx,
		tu.Message(tu.ID(chatID), text),
	)

	return err
}
