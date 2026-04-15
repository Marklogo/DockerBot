package app

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"fergalla.com/dockerbot/internal/apperrors"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (appCtx *App) handleDockerAction(ctx context.Context, b *bot.Bot, chatID int64, action string, params []string) {
	if len(params) == 0 {
		appCtx.sendMessage(
			ctx,
			b,
			chatID,
			appCtx.T("e.container.missing_name", map[string]string{
				"example": action,
			}),
			true,
			nil,
		)
		return
	}
	container := params[0]
	err := appCtx.dockerInfo.ContainerAction(container, action)
	if err != nil {
		if errors.Is(err, apperrors.ErrContainerNotFound) {
			appCtx.sendMessage(ctx, b, chatID, appCtx.T("e.container.not_found"), true, nil)
			return
		}
		appCtx.logger.Error(
			"Docker action failed",
			"module", "Docker",
			"operation", "container_action",
			"action", action,
			"container", container,
			"error", err,
		)
		appCtx.sendMessage(ctx, b, chatID, appCtx.T("e.container.action"), true, nil)
		return
	}

	appCtx.containerCache.Invalidate()

	text, keyboard, err := appCtx.renderContainerDetail(ctx, container, 0)
	if err != nil {
		appCtx.handleContainerError(
			ctx, b, chatID, err,
			"Render container detail after action failed",
			[]any{
				"module", "Bot",
				"operation", "post_action_render",
				"container", container,
				"action", action,
			},
			"e.container.info",
		)
		return
	}

	successMsg := appCtx.T("a.container."+action, map[string]string{
		"name": container,
	})
	finalText := successMsg + "\n\n" + text
	appCtx.sendMessage(ctx, b, chatID, finalText, true, keyboard)
}

func (appCtx *App) handleDockerInfo(ctx context.Context, b *bot.Bot, chatID int64, params []string) {
	if len(params) == 0 {
		appCtx.sendMessage(
			ctx,
			b,
			chatID,
			appCtx.T("e.container.missing_name", map[string]string{
				"example": "info",
			}),
			true,
			nil,
		)
		return
	}

	container := params[0]

	text, keyboard, err := appCtx.renderContainerDetail(ctx, container, 0)
	if err != nil {
		appCtx.handleContainerError(
			ctx, b, chatID, err,
			"Render container detail failed",
			[]any{
				"module", "Bot",
				"operation", "container_info",
				"container", container,
			},
			"e.container.info",
		)
		return
	}

	appCtx.sendMessage(ctx, b, chatID, text, true, keyboard)
}

func (appCtx *App) callbackHandlerContainer(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	cb := update.CallbackQuery
	parts := strings.Split(cb.Data, ":")
	if len(parts) < 3 {
		return
	}
	scope := parts[0]
	action := parts[1]
	container := parts[2]
	if scope != "docker_action" {
		return
	}
	pageIndex := 0
	if len(parts) >= 4 {
		if p, err := strconv.Atoi(parts[3]); err == nil {
			pageIndex = p
		}
	}

	var successMsg string
	if action != "refresh" {
		err := appCtx.dockerInfo.ContainerAction(container, action)
		if err != nil {
			appCtx.answerCallbackError(
				ctx, b, cb, err,
				"e.container.action",
				"Docker action failed (callback)",
				"module", "Docker",
				"operation", "container_action",
				"action", action,
				"container", container,
			)
			return
		}

		successMsg = appCtx.T("a.container."+action, map[string]string{
			"name": container,
		})
	}
	appCtx.containerCache.Invalidate()
	text, keyboard, err := appCtx.renderContainerDetail(ctx, container, pageIndex)
	if err != nil {
		appCtx.answerCallbackError(
			ctx, b, cb, err,
			"e.container.info",
			"Render container detail failed (callback)",
			"module", "Bot",
			"operation", "container_detail",
			"container", container,
		)
		return
	}
	appCtx.answerCallback(ctx, b, cb, successMsg, false)

	_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ChatID:             cb.Message.Message.Chat.ID,
		MessageID:          cb.Message.Message.ID,
		Text:               text,
		ParseMode:          "html",
		ReplyMarkup:        keyboard,
	})

	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return
		}
		appCtx.logger.Warn(
			"Edit message failed after container action",
			"module", "Bot",
			"operation", "edit_message",
			"container", container,
			"action", action,
			"error", err,
		)
	}
}

func (appCtx *App) callbackDockerInfo(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	cb := update.CallbackQuery
	parts := strings.Split(cb.Data, ":")

	if len(parts) < 2 {
		return
	}

	container := parts[1]

	pageIndex := 0
	if len(parts) >= 3 {
		if p, err := strconv.Atoi(parts[2]); err == nil {
			pageIndex = p
		}
	}

	text, keyboard, err := appCtx.renderContainerDetail(ctx, container, pageIndex)
	if err != nil {
		appCtx.answerCallbackError(
			ctx, b, cb, err,
			"e.container.info",
			"Render container detail failed (callback)",
			"module", "Bot",
			"operation", "container_detail",
			"container", container,
		)
		return
	}

	// ✅ ack callback (sin alert)
	appCtx.answerCallback(ctx, b, cb, "", false)

	// 🔄 actualizar mensaje
	_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ChatID:             cb.Message.Message.Chat.ID,
		MessageID:          cb.Message.Message.ID,
		Text:               text,
		ParseMode:          "html",
		ReplyMarkup:        keyboard,
	})

	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return
		}
		appCtx.logger.Warn(
			"Edit message failed (container info)",
			"module", "Bot",
			"operation", "edit_message",
			"container", container,
			"error", err,
		)
	}
}

func (appCtx *App) handleDockerList(ctx context.Context, b *bot.Bot, chatID int64) {

	text, keyboard, err := appCtx.renderContainerPage(ctx, 0, true)
	if err != nil {
		appCtx.logger.Error(
			"Render container list failed",
			"module", "Bot",
			"operation", "container_list",
			"error", err,
		)
		appCtx.sendMessage(ctx, b, chatID, appCtx.T("e.container.list"), true, nil)
		return
	}

	appCtx.sendMessage(ctx, b, chatID, text, true, keyboard)
}

func (appCtx *App) callbackDockerPagination(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	cb := update.CallbackQuery
	parts := strings.Split(cb.Data, ":")

	if len(parts) != 2 {
		return
	}

	pageIndex, err := strconv.Atoi(parts[1])
	if err != nil {
		pageIndex = 0
	}

	text, keyboard, err := appCtx.renderContainerPage(ctx, pageIndex, false)
	if err != nil {
		appCtx.logger.Error(
			"Render container list failed (pagination)",
			"module", "Bot",
			"operation", "container_list_pagination",
			"page", pageIndex,
			"error", err,
		)
		appCtx.answerCallback(ctx, b, cb, appCtx.T("e.container.list"), true)
		return
	}

	appCtx.answerCallback(ctx, b, cb, "", false)

	_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ChatID:             cb.Message.Message.Chat.ID,
		MessageID:          cb.Message.Message.ID,
		Text:               text,
		ParseMode:          "html",
		ReplyMarkup:        keyboard,
	})

	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return
		}
		appCtx.logger.Warn(
			"Edit message failed (pagination)",
			"module", "Bot",
			"operation", "edit_message",
			"page", pageIndex,
			"error", err,
		)
	}
}

func (appCtx *App) callbackDockerListRefresh(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	cb := update.CallbackQuery
	parts := strings.Split(cb.Data, ":")

	if len(parts) != 2 {
		return
	}

	pageIndex, err := strconv.Atoi(parts[1])
	if err != nil {
		pageIndex = 0
	}

	text, keyboard, err := appCtx.renderContainerPage(ctx, pageIndex, true)
	if err != nil {
		appCtx.logger.Error(
			"Render container refresh failed",
			"module", "Bot",
			"operation", "container_list_refresh",
			"page", pageIndex,
			"error", err,
		)
		appCtx.answerCallback(ctx, b, cb, appCtx.T("e.container.list"), true)
		return
	}
	appCtx.answerCallback(ctx, b, cb, appCtx.T("ui.updated", map[string]string{"name": ""}), false)

	_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ChatID:             cb.Message.Message.Chat.ID,
		MessageID:          cb.Message.Message.ID,
		Text:               text,
		ParseMode:          "html",
		ReplyMarkup:        keyboard,
	})

	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return
		}
		appCtx.logger.Warn(
			"Edit message list containers refresh",
			"module", "Bot",
			"operation", "edit_message",
			"page", pageIndex,
			"error", err,
		)
		return
	}
}

func (appCtx *App) callbackDockerBack(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	cb := update.CallbackQuery
	parts := strings.Split(cb.Data, ":")

	if len(parts) != 2 {
		return
	}

	pageIndex, err := strconv.Atoi(parts[1])
	if err != nil {
		pageIndex = 0
	}

	text, keyboard, err := appCtx.renderContainerPage(ctx, pageIndex, false)
	if err != nil {
		appCtx.logger.Error(
			"Render container Info failed",
			"module", "Bot",
			"operation", "container_list_back",
			"page", pageIndex,
			"error", err,
		)
		appCtx.answerCallback(ctx, b, cb, appCtx.T("e.container.list"), true)
		return
	}

	appCtx.answerCallback(ctx, b, cb, "", false)

	_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ChatID:             cb.Message.Message.Chat.ID,
		MessageID:          cb.Message.Message.ID,
		Text:               text,
		ParseMode:          "html",
		ReplyMarkup:        keyboard,
	})

	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return
		}
		appCtx.logger.Warn(
			"Edit message back container view",
			"module", "Bot",
			"operation", "edit_message",
			"page", pageIndex,
			"error", err,
		)
		return
	}
}

func (appCtx *App) handleDockerLogs(ctx context.Context, b *bot.Bot, chatID int64, params []string) {
	if len(params) == 0 {
		appCtx.sendMessage(
			ctx,
			b,
			chatID,
			appCtx.T("e.container.missing_name", map[string]string{
				"example": "logs",
				"opts":    " --tail 10",
			}),
			true,
			nil,
		)
		return
	}

	container, tail := parseLogsParams(params)

	text, keyboard, err := appCtx.renderContainerLogs(ctx, container, 0, tail)
	if err != nil {
		appCtx.handleContainerError(
			ctx, b, chatID, err,
			"Render container logs failed",
			[]any{
				"module", "Bot",
				"operation", "container_logs",
				"container", container,
				"tail", tail,
			},
			"e.container.logs",
		)
		return
	}

	appCtx.sendMessage(ctx, b, chatID, text, true, keyboard)
}

func parseLogsParams(params []string) (container string, tail int) {
	const defaultTail = 0
	const maxTail = 100

	if len(params) == 0 {
		return "", defaultTail
	}

	container = params[0]
	tail = defaultTail

	for i := 1; i < len(params); i++ {
		if params[i] == "--tail" && i+1 < len(params) {
			if v, err := strconv.Atoi(params[i+1]); err == nil {
				tail = v
			}
			i++ // saltar valor
		}
	}

	// clamp
	if tail <= 0 {
		tail = defaultTail
	}
	if tail > maxTail {
		tail = maxTail
	}

	return
}

func (appCtx *App) callbackDockerLogs(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	cb := update.CallbackQuery
	parts := strings.Split(cb.Data, ":")

	if len(parts) < 2 {
		return
	}

	container := parts[1]

	pageIndex := 0
	if len(parts) >= 3 {
		if p, err := strconv.Atoi(parts[2]); err == nil {
			pageIndex = p
		}
	}
	tail := 0 // default
	if len(parts) >= 4 {
		if t, err := strconv.Atoi(parts[3]); err == nil {
			tail = t
		}
	}

	text, keyboard, err := appCtx.renderContainerLogs(ctx, container, pageIndex, tail)
	if err != nil {
		appCtx.logger.Error(
			"Render container logs failed",
			"module", "Bot",
			"container", container,
			"operation", "container_logs",
			"error", err,
		)
		appCtx.answerCallback(ctx, b, cb, appCtx.T("e.container.logs"), true)

		return
	}

	appCtx.answerCallback(ctx, b, cb, "", false)

	_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ChatID:             cb.Message.Message.Chat.ID,
		MessageID:          cb.Message.Message.ID,
		Text:               text,
		ParseMode:          "html",
		ReplyMarkup:        keyboard,
	})

	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return
		}
		appCtx.logger.Warn(
			"Edit message failed (Logs)",
			"module", "Bot",
			"container", container,
			"operation", "edit_message",
			"error", err,
		)
		return
	}
}

func (appCtx *App) callbackDockerLogsRefresh(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	cb := update.CallbackQuery
	parts := strings.Split(cb.Data, ":")

	if len(parts) < 2 {
		return
	}

	container := parts[1]

	pageIndex := 0
	if len(parts) >= 3 {
		if p, err := strconv.Atoi(parts[2]); err == nil {
			pageIndex = p
		}
	}
	tail := 0 // default
	if len(parts) >= 4 {
		if t, err := strconv.Atoi(parts[3]); err == nil {
			tail = t
		}
	}

	text, keyboard, err := appCtx.renderContainerLogs(ctx, container, pageIndex, tail)
	if err != nil {
		appCtx.answerCallbackError(
			ctx, b, cb, err,
			"e.container.logs",
			"Docker logs refresh (callback)",
			"module", "Docker",
			"operation", "container_logs_refresh",
			"container", container,
		)
		return
	}

	appCtx.answerCallback(ctx, b, cb, appCtx.T("ui.updated"), false)

	_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ChatID:             cb.Message.Message.Chat.ID,
		MessageID:          cb.Message.Message.ID,
		Text:               text,
		ParseMode:          "html",
		ReplyMarkup:        keyboard,
	})

	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return
		}
		appCtx.logger.Warn(
			"Failed to refresh logs",
			"module", "Bot",
			"operation", "container_logs_refresh",
			"container", container,
			"error", err,
		)
		return
	}
}

func (appCtx *App) callbackDockerBackDetail(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}

	cb := update.CallbackQuery
	parts := strings.Split(cb.Data, ":")

	if len(parts) < 2 {
		return
	}

	container := parts[1]

	pageIndex := 0
	if len(parts) >= 3 {
		if p, err := strconv.Atoi(parts[2]); err == nil {
			pageIndex = p
		}
	}

	text, keyboard, err := appCtx.renderContainerDetail(ctx, container, pageIndex)
	if err != nil {
		appCtx.answerCallbackError(
			ctx, b, cb, err,
			"e.container.info",
			"Docker back info (callback)",
			"module", "Docker",
			"operation", "container_detail_back",
			"container", container,
		)
		return
	}

	appCtx.answerCallback(ctx, b, cb, "", false)

	_, err = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ChatID:             cb.Message.Message.Chat.ID,
		MessageID:          cb.Message.Message.ID,
		Text:               text,
		ParseMode:          "html",
		ReplyMarkup:        keyboard,
	})
	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return
		}
		appCtx.logger.Warn(
			"Failed to back container detail",
			"module", "Bot",
			"container", container,
			"error", err,
		)
		return
	}
}
