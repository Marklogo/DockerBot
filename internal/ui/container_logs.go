package ui

import (
	"fmt"
	"html"
	"strings"

	"github.com/go-telegram/bot/models"
)

type ContainerLogsView struct {
	Container string
	Logs      string
	Page      int
	Tail      int
}

func (r *Renderer) RenderContainerLogs(v ContainerLogsView) (string, *models.InlineKeyboardMarkup) {
	const maxLen = 4000
	var sb strings.Builder

	logs := v.Logs
	if len(v.Logs) > maxLen {
		logs = logs[len(logs)-maxLen:]

		sb.WriteString(r.T("logs.truncated", map[string]string{
			"max": fmt.Sprintf("%d", maxLen),
		}))
		sb.WriteString("\n")
	}

	sb.WriteString(r.T("logs.header", map[string]string{
		"name": v.Container,
	}))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("Tail: %d\n\n", v.Tail))

	if logs == "" {
		sb.WriteString(r.T("logs.empty"))
	} else {
		sb.WriteString("<pre>")
		sb.WriteString(html.EscapeString(logs))
		sb.WriteString("</pre>")
	}

	keyboard := r.buildLogsKeyboard(v)

	return sb.String(), keyboard
}

func (r *Renderer) buildLogsKeyboard(v ContainerLogsView) *models.InlineKeyboardMarkup {

	rows := [][]models.InlineKeyboardButton{
		{
			{
				Text:         "10",
				CallbackData: fmt.Sprintf("logs:%s:%d:%d", v.Container, v.Page, 10),
			},
			{
				Text:         "30",
				CallbackData: fmt.Sprintf("logs:%s:%d:%d", v.Container, v.Page, 30),
			},
			{
				Text:         "50",
				CallbackData: fmt.Sprintf("logs:%s:%d:%d", v.Container, v.Page, 50),
			},
			{
				Text:         "Max",
				CallbackData: fmt.Sprintf("logs:%s:%d:%d", v.Container, v.Page, 0),
			},
		},
		{
			{
				Text:         r.T("btn.refresh"),
				CallbackData: fmt.Sprintf("logs_refresh:%s:%d:%d", v.Container, v.Page, v.Tail),
			},
			{
				Text:         r.T("ui.back"),
				CallbackData: fmt.Sprintf("logs_back_detail:%s:%d", v.Container, v.Page),
			},
		},
	}

	return &models.InlineKeyboardMarkup{
		InlineKeyboard: rows,
	}
}
