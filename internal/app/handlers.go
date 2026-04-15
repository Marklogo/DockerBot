package app

import (
	"context"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (appCtx *App) defaultHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	appCtx.sendMessage(ctx, b, chatID, appCtx.T("e.unknown_command"), false, nil)
}
func (appCtx *App) autoConfHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	err := appCtx.SetConfigBot(ctx, b)
	if err != nil {
		appCtx.logger.Warn(
			"Failed set to settings Bot",
			"module", "Bot",
			"error", err,
		)
		return
	}

}
func (appCtx *App) startHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	appCtx.sendMessage(ctx, b, update.Message.Chat.ID, appCtx.T("app.welcome", map[string]string{"name": update.Message.From.FirstName}), true, nil)
}
func (appCtx *App) helpHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	appCtx.sendMessage(ctx, b, update.Message.Chat.ID, appCtx.T("app.help", nil), true, nil)
}
func (appCtx *App) dockerHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	chatID := update.Message.Chat.ID
	args := strings.Fields(strings.TrimSpace(update.Message.Text[len("/docker"):]))

	if len(args) == 0 || args[0] == "list" {
		appCtx.handleDockerList(ctx, b, chatID)
		return
	}

	subcommand := strings.ToLower(args[0])
	params := args[1:]

	appCtx.handleDockerSubcommand(ctx, b, chatID, subcommand, params)
}
func (appCtx *App) handleDockerSubcommand(ctx context.Context, b *bot.Bot, chatID int64, subcommand string, params []string) {
	switch subcommand {
	case "info":
		appCtx.handleDockerInfo(ctx, b, chatID, params)
	case "start", "stop", "pause", "unpause", "restart":
		appCtx.handleDockerAction(ctx, b, chatID, subcommand, params)
	case "logs":
		appCtx.handleDockerLogs(ctx, b, chatID, params)
	case "help":
		appCtx.sendDockerHelp(ctx, b, chatID)
	default:
		appCtx.sendMessage(ctx, b, chatID, appCtx.T("e.unknown_command"), true, nil)
	}
}
func (appCtx *App) sendDockerHelp(ctx context.Context, b *bot.Bot, chatID int64) {
	appCtx.sendMessage(ctx, b, chatID, appCtx.T("app.help", nil), true, nil)
}
