package ui

import (
	"fmt"
	"strings"

	"fergalla.com/dockerbot/internal/docker"
	"fergalla.com/dockerbot/internal/i18n"
	"github.com/go-telegram/bot/models"
)

type Page struct {
	Items      []docker.ContainerBasicInfo
	Page       int
	PageSize   int
	TotalItems int
}

func (r *Renderer) RenderContainerList(p Page) (string, *models.InlineKeyboardMarkup) {
	var sb strings.Builder

	// Header
	sb.WriteString(r.T("app.headerList"))
	sb.WriteString("\n")
	sb.WriteString(r.T("ui.separator"))
	sb.WriteString("\n")

	// Summary
	sb.WriteString(r.renderStateSummary(p.Items))

	// Slice paginado
	start := p.Page * p.PageSize
	end := start + p.PageSize

	if start > len(p.Items) {
		return r.T("e.container.list.not_found"), nil
	}
	if end > len(p.Items) {
		end = len(p.Items)
	}

	visibleItems := p.Items[start:end]

	// Items (texto informativo)
	for _, c := range visibleItems {
		sb.WriteString(r.renderContainerItem(c))
	}

	// Footer
	totalPages := (p.TotalItems + p.PageSize - 1) / p.PageSize
	sb.WriteString("\n")
	sb.WriteString(r.T("ui.page", map[string]string{
		"current": fmt.Sprintf("%d", p.Page+1),
		"total":   fmt.Sprintf("%d", totalPages),
	}))

	keyboard := r.buildContainerListKeyboard(visibleItems, p.Page, totalPages)

	return sb.String(), keyboard
}

func (r *Renderer) renderContainerItem(c docker.ContainerBasicInfo) string {
	var sb strings.Builder

	sb.WriteString(r.T("list.container.header", map[string]string{
		"name": c.Name,
	}))

	sb.WriteString("\n")

	sb.WriteString(r.T("list.container.image", map[string]string{
		"image": c.Image,
	}))

	sb.WriteString("\n")

	state := r.T(i18n.Key("d", "state", c.State))

	line := r.T("list.container.state", map[string]string{
		"emoji": stateEmoji(c.State),
		"state": state,
	})

	if c.Health != "" {
		health := r.T(i18n.Key("d", "health", c.Health))
		line += r.T("list.container.health_suffix", map[string]string{
			"health": health,
		})
	}

	sb.WriteString(line)
	sb.WriteString("\n\n")

	return sb.String()
}

func (r *Renderer) buildContainerListKeyboard(items []docker.ContainerBasicInfo, page, totalPages int) *models.InlineKeyboardMarkup {
	var rows [][]models.InlineKeyboardButton

	// 🔘 botones de contenedores (2 por fila)
	var row []models.InlineKeyboardButton

	for i, c := range items {
		btn := models.InlineKeyboardButton{
			Text:         stateEmoji(c.State) + " " + c.Name,
			CallbackData: fmt.Sprintf("dockerList_infoDocker:%s:%d", c.Name, page),
		}

		row = append(row, btn)

		if len(row) == 2 {
			rows = append(rows, row)
			row = []models.InlineKeyboardButton{}
		}

		if i == len(items)-1 && len(row) > 0 {
			rows = append(rows, row)
		}
	}

	// ⬅️➡️ navegación
	var navRow []models.InlineKeyboardButton

	if page > 0 {
		navRow = append(navRow, models.InlineKeyboardButton{
			Text:         r.T("ui.prev"),
			CallbackData: fmt.Sprintf("dockerList_page:%d", page-1),
		})
	}

	// 🔄 refresh siempre visible
	navRow = append(navRow, models.InlineKeyboardButton{
		Text:         r.T("btn.refresh"),
		CallbackData: fmt.Sprintf("dockerList_refresh:%d", page),
	})

	if page < totalPages-1 {
		navRow = append(navRow, models.InlineKeyboardButton{
			Text:         r.T("ui.next"),
			CallbackData: fmt.Sprintf("dockerList_page:%d", page+1),
		})
	}

	rows = append(rows, navRow)

	return &models.InlineKeyboardMarkup{
		InlineKeyboard: rows,
	}
}

func (r *Renderer) renderStateSummary(data []docker.ContainerBasicInfo) string {
	running, stopped, restarting, paused, other := 0, 0, 0, 0, 0

	for _, c := range data {
		switch c.State {
		case "running":
			running++
		case "exited", "dead":
			stopped++
		case "restarting":
			restarting++
		case "paused":
			paused++
		default:
			other++
		}
	}

	return r.T("list.summary", map[string]string{
		"running":    fmt.Sprintf("%d", running),
		"stopped":    fmt.Sprintf("%d", stopped),
		"restarting": fmt.Sprintf("%d", restarting),
		"paused":     fmt.Sprintf("%d", paused),
		"other":      fmt.Sprintf("%d", other),
	}) + "\n\n"
}
