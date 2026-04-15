package app

import (
	"context"
	"errors"

	"fergalla.com/dockerbot/internal/apperrors"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (a *App) T(key string, vars ...map[string]string) string {
	var values map[string]string
	if len(vars) > 0 {
		values = vars[0]
	} else {
		values = nil
	}
	return a.i18n.T(key, values)
}

func (appCtx *App) sendMessage(ctx context.Context, b *bot.Bot, chatID int64, text string, parseHTML bool, keyboard *models.InlineKeyboardMarkup) {
	params := &bot.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	}

	if parseHTML {
		params.ParseMode = "html"
		params.LinkPreviewOptions = &models.LinkPreviewOptions{IsDisabled: bot.True()}
	} else {
		params.ParseMode = "markdown"
	}
	if keyboard != nil {
		params.ReplyMarkup = keyboard
	}

	_, err := b.SendMessage(ctx, params)
	if err != nil {
		appCtx.logger.Error(
			"Failed to send message",
			"module", "Bot",
			"chat_id", chatID,
			"error", err,
		)
		return
	}
}

func (appCtx *App) handleContainerError(ctx context.Context, b *bot.Bot, chatID int64, err error, logMsg string, logFields []any, fallbackKey string) {
	if errors.Is(err, apperrors.ErrContainerNotFound) {
		appCtx.sendMessage(ctx, b, chatID, appCtx.T("e.container.not_found"), true, nil)
		return
	}
	fields := append(logFields, "error", err)
	appCtx.logger.Error(logMsg, fields...)
	appCtx.sendMessage(ctx, b, chatID, appCtx.T(fallbackKey), true, nil)
}

func (appCtx *App) answerCallback(ctx context.Context, b *bot.Bot, cb *models.CallbackQuery, text string, showAlert bool) {
	_, err := b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: cb.ID,
		Text:            text,
		ShowAlert:       showAlert,
	})

	if err != nil {
		appCtx.logger.Warn(
			"Failed to answer callback",
			"module", "Bot",
			"operation", "callback_answer",
			"error", err,
		)
	}
}

func (appCtx *App) answerCallbackError(ctx context.Context, b *bot.Bot, cb *models.CallbackQuery, err error, fallbackKey string, logMsg string, logFields ...any) {
	if errors.Is(err, apperrors.ErrContainerNotFound) {
		appCtx.answerCallback(ctx, b, cb, appCtx.T("e.container.not_found"), true)
		return
	}
	fields := append(logFields, "error", err)
	appCtx.logger.Error(logMsg, fields...)
	appCtx.answerCallback(ctx, b, cb, appCtx.T(fallbackKey), true)
}
