package ui

import (
	"fmt"
	"strings"

	"fergalla.com/dockerbot/internal/docker"
	"fergalla.com/dockerbot/internal/i18n"
	"github.com/go-telegram/bot/models"
)

type ContainerDetailView struct {
	Container *docker.ContainerInspectInfo
	Page      int
}

func (r *Renderer) RenderContainerDetail(v ContainerDetailView) (string, *models.InlineKeyboardMarkup) {
	c := v.Container

	var sb strings.Builder

	// Header
	fmt.Fprintf(&sb, "%s %s\n",
		stateEmoji(c.State),
		r.T("c.header", map[string]string{"name": c.Name}))
	//sb.WriteString("\n")
	sb.WriteString(r.T("c.separator"))
	sb.WriteString("\n")

	// Basic info
	sb.WriteString(r.line("c.id", map[string]string{"id": c.ID}))
	sb.WriteString(r.line("c.image", map[string]string{"image": c.Image}))
	sb.WriteString(r.line("c.path", map[string]string{"path": c.Path}))
	command := c.Command
	if len(command) > 80 {
		command = command[:80] + "..."
	}
	sb.WriteString(r.line("c.command", map[string]string{"command": command}))
	sb.WriteString(r.line("c.created", map[string]string{"created": formatTime(c.Created)}))

	// State & health
	sb.WriteString("\n")
	sb.WriteString(r.line("c.state", map[string]string{
		"emoji": stateEmoji(c.State),
		"state": r.T(i18n.Key("d", "state", c.State)),
	}))
	sb.WriteString(r.line("c.health", map[string]string{
		"emoji":  healthEmoji(c.Health),
		"health": r.T(i18n.Key("d", "health", c.Health)),
	}))

	// Stats
	sb.WriteString("\n")
	sb.WriteString(r.line("c.restart", map[string]string{"count": fmt.Sprintf("%d", c.RestartCount)}))
	sb.WriteString(r.line("c.started", map[string]string{"started": formatTime(c.StartedAt)}))
	sb.WriteString(r.line("c.finished", map[string]string{"finished": formatTime(c.FinishedAt)}))

	// Ports
	if len(c.Ports) > 0 {
		sb.WriteString("\n")
		sb.WriteString("\n" + r.T("c.ports") + "\n")
		for port, mapping := range c.Ports {
			fmt.Fprintf(&sb, "• %s → %s\n", port, mapping)
		}
		sb.WriteString("\n")
	}

	// Mounts
	if len(c.Mounts) > 0 {
		sb.WriteString("\n" + r.T("c.mounts") + "\n")
		for _, m := range c.Mounts {
			fmt.Fprintf(&sb, "   - %s\n", m)
		}
		sb.WriteString("\n")
	}

	// Networks
	if len(c.Networks) > 0 {
		sb.WriteString(r.T("c.networks") + "\n")
		for _, n := range c.Networks {
			fmt.Fprintf(&sb, "   - %s\n", n)
		}
	}

	keyboard := r.buildContainerDetailKeyboard(v)

	return sb.String(), keyboard
}

func (r *Renderer) buildContainerDetailKeyboard(v ContainerDetailView) *models.InlineKeyboardMarkup {
	c := v.Container
	page := v.Page
	var buttons [][]models.InlineKeyboardButton

	switch c.State {

	case "running":
		buttons = [][]models.InlineKeyboardButton{
			{
				{Text: r.T("btn.stop"), CallbackData: fmt.Sprintf("docker_action:stop:%s:%d", c.Name, page)},
				{Text: r.T("btn.restart"), CallbackData: fmt.Sprintf("docker_action:restart:%s:%d", c.Name, page)},
			},
			{
				{Text: r.T("btn.pause"), CallbackData: fmt.Sprintf("docker_action:pause:%s:%d", c.Name, page)},
			},
		}

	case "exited", "created":
		buttons = [][]models.InlineKeyboardButton{
			{
				{Text: r.T("btn.start"), CallbackData: fmt.Sprintf("docker_action:start:%s:%d", c.Name, page)},
			},
		}

	case "paused":
		buttons = [][]models.InlineKeyboardButton{
			{
				{Text: r.T("btn.resume"), CallbackData: fmt.Sprintf("docker_action:unpause:%s:%d", c.Name, page)},
				{Text: r.T("btn.stop"), CallbackData: fmt.Sprintf("docker_action:stop:%s:%d", c.Name, page)},
			},
		}

	default:
		buttons = [][]models.InlineKeyboardButton{
			{
				{Text: r.T("btn.restart"), CallbackData: fmt.Sprintf("docker_action:restart:%s:%d", c.Name, page)},
			},
		}
	}

	buttons = append(buttons, []models.InlineKeyboardButton{
		{Text: r.T("btn.logs"), CallbackData: fmt.Sprintf("logs:%s:%d", c.Name, page)},
		{Text: r.T("btn.refresh"), CallbackData: fmt.Sprintf("docker_action:refresh:%s:%d", c.Name, page)},
	})

	buttons = append(buttons, []models.InlineKeyboardButton{
		{Text: r.T("ui.back"), CallbackData: fmt.Sprintf("docker_back_list:%d", page)},
	})
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: buttons,
	}
}
