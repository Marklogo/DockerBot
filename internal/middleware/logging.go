package middleware

import (
	"context"
	"strings"

	"fergalla.com/dockerbot/internal/logger"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func LoggingMiddleware(logger *logger.Logger) bot.Middleware {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {

			var chatID int64
			var text string

			if update.Message != nil {
				chatID = update.Message.Chat.ID
				text = update.Message.Text
			} else {
				chatID = 0
				text = "<no message>"
			}

			if update.CallbackQuery != nil {
				cb := update.CallbackQuery
				data := parseCallbackData(cb.Data)
				logger.Debug(
					"Callback received",
					"module", "Bot",
					"user_id", cb.From.ID,
					"chat_id", cb.Message.Message.Chat.ID,
					"message_id", cb.Message.Message.ID,
					"scope", data["scope"],
					"action", data["action"],
					"target", data["target"],
					"extra", data["extra"],
					"raw", data["raw"],
				)
			} else {
				logger.Debug(
					"Update received",
					"module", "Bot",
					"chat_id", chatID,
					"text", text,
				)
			}

			next(ctx, b, update)

			if update.CallbackQuery != nil {
				cb := update.CallbackQuery

				logger.Debug(
					"Callback processed",
					"module", "Bot",
					"user_id", cb.From.ID,
					"data", cb.Data,
				)
			} else {
				logger.Debug(
					"Update processed",
					"module", "Bot",
					"chat_id", chatID,
				)
			}
		}
	}
}

func parseCallbackData(data string) map[string]string {
	parts := strings.Split(data, ":")

	result := map[string]string{
		"raw": data,
	}

	if len(parts) > 0 {
		result["scope"] = parts[0]
	}
	if len(parts) > 1 {
		result["action"] = parts[1]
	}
	if len(parts) > 2 {
		result["target"] = parts[2] // container normalmente
	}
	if len(parts) > 3 {
		result["extra"] = parts[3] // page, tail, etc
	}

	return result
}
