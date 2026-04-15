package app

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (appCtx *App) SetConfigBot(ctx context.Context, b *bot.Bot) error {
	var errs []error

	commands := []models.BotCommand{
		{
			Command:     "start",
			Description: appCtx.T("i.cmd.start"),
		},
		{
			Command:     "docker",
			Description: appCtx.T("i.cmd.docker.detailed"),
		},
		{
			Command:     "help",
			Description: appCtx.T("i.cmd.help"),
		},
	}

	if _, err := b.SetMyCommands(ctx, &bot.SetMyCommandsParams{
		Commands: commands,
	}); err != nil {
		errs = append(errs, fmt.Errorf("set commands: %w", err))
	}

	if _, err := b.SetMyName(ctx, &bot.SetMyNameParams{
		Name: "DockerBot 🤖",
	}); err != nil {
		errs = append(errs, fmt.Errorf("set name: %w", err))
	}

	if _, err := b.SetMyShortDescription(ctx, &bot.SetMyShortDescriptionParams{
		ShortDescription: appCtx.T("app.short"),
	}); err != nil {
		errs = append(errs, fmt.Errorf("set short description: %w", err))
	}

	if _, err := b.SetMyDescription(ctx, &bot.SetMyDescriptionParams{
		Description: appCtx.T("app.about"),
	}); err != nil {
		errs = append(errs, fmt.Errorf("set description: %w", err))
	}

	if err := setProfileImage(ctx, b); err != nil {
		errs = append(errs, fmt.Errorf("set profile image: %w", err))
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}

func setProfileImage(ctx context.Context, b *bot.Bot) error {
	file, err := os.Open("./conf/DockerBot.jpg")
	if err != nil {
		return err
	}
	defer file.Close()
	attachName := "profile_photo"
	photo := &models.InputProfilePhotoStatic{
		Photo:           "attach://" + attachName,
		MediaAttachment: file,
	}
	_, err = b.SetMyProfilePhoto(ctx, &bot.SetMyProfilePhotoParams{
		Photo: photo})
	if err != nil {
		return err
	}
	return nil
}
