package middleware

import (
	"context"

	"fergalla.com/dockerbot/internal/logger"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func RecoveryMiddleware(logger *logger.Logger) bot.Middleware {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error(
						"Recovered from panic",
						"module", "Bot",
						"panic", r,
					)
				}
			}()
			next(ctx, b, update)
		}
	}
}
