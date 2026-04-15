package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"

	"fergalla.com/dockerbot/internal/app"
	middlewares "fergalla.com/dockerbot/internal/middleware"
	"github.com/go-telegram/bot"
)

func main() {
	appCtx := app.New()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{
		bot.WithMiddlewares(
			middlewares.AuthMiddleware(appCtx.Store(), appCtx.Logger(), appCtx.I18n()),
			middlewares.RecoveryMiddleware(appCtx.Logger()),
			middlewares.LoggingMiddleware(appCtx.Logger()),
		),
		bot.WithDefaultHandler(appCtx.DefaultHandler()),
	}

	b, err := bot.New(appCtx.Config().Token, opts...)
	if err != nil {
		panic(err)
	}

	appCtx.RegisterHandlers(b)

	if appCtx.Config().Webhookurl != "" {
		_, err := b.SetWebhook(ctx, &bot.SetWebhookParams{
			URL:         appCtx.Config().Webhookurl,
			SecretToken: appCtx.Config().Webhooktoken,
		})
		if err != nil {
			appCtx.Logger().Error(
				"Failed to set webhook",
				"module", "Bot",
				"url", appCtx.Config().Webhookurl,
				"error", err,
			)
			os.Exit(1)
		}

		go b.StartWebhook(ctx)
		appCtx.Logger().Info(
			"Starting app",
			"module", "Bot",
			"mode", "webhook",
			"url", appCtx.Config().Webhookurl,
		)
		err = http.ListenAndServe(":8080", b.WebhookHandler())
		if err != nil {
			appCtx.Logger().Error(
				"HTTP server failed",
				"module", "Bot",
				"error", err,
			)
			os.Exit(1)
		}
	} else {
		b.DeleteWebhook(ctx, &bot.DeleteWebhookParams{DropPendingUpdates: true})
		appCtx.Logger().Info(
			"Starting app",
			"module", "Bot",
			"mode", "polling",
		)
		b.Start(ctx)
	}

}
