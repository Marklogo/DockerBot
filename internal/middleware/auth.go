package middleware

import (
	"context"

	"fergalla.com/dockerbot/internal/auth"
	"fergalla.com/dockerbot/internal/i18n"
	"fergalla.com/dockerbot/internal/logger"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func AuthMiddleware(store *auth.Store, logger *logger.Logger, i18n *i18n.I18n) bot.Middleware {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {

			var user *models.User
			var chatID int64

			if update.Message != nil && update.Message.From != nil {
				user = update.Message.From
				chatID = update.Message.Chat.ID

			} else if update.CallbackQuery != nil {

				if update.CallbackQuery.Message.Message == nil {
					return
				}

				user = &update.CallbackQuery.From
				chatID = update.CallbackQuery.Message.Message.Chat.ID

			} else {
				return
			}

			// Bootstrap primer usuario
			if store.IsEmpty() {
				if err := store.FirstUser(user.ID); err != nil {
					logger.Error("Failed to save first user", "error", err)
				} else {
					logger.Info("First user registered", "user_id", user.ID)
				}
				next(ctx, b, update)
				return
			}

			// Autorización
			if !store.IsAllowed(user.ID) {
				logger.Warn("Unauthorized access", "user_id", user.ID, "chat_id", chatID)
				if update.CallbackQuery != nil {
					b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
						CallbackQueryID: update.CallbackQuery.ID,
						Text:            i18n.T("i.auth.unauthorized", nil),
						ShowAlert:       true,
					})
					return
				}
				b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chatID, Text: i18n.T("i.auth.unauthorized", nil)})
				return
			}

			next(ctx, b, update)
		}
	}
}
