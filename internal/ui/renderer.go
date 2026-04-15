package ui

import (
	"html"
	"time"
)

// Renderer encapsula toda la lógica de renderizado UI

type Renderer struct {
	T func(string, ...map[string]string) string
}

func stateEmoji(state string) string {
	switch state {
	case "running":
		return "🟢"
	case "exited":
		return "🔴"
	case "dead":
		return "🪦"
	case "restarting":
		return "🟡"
	case "paused":
		return "⏸️"
	default:
		return "⚪"
	}
}

func (r *Renderer) line(key string, vars map[string]string) string {
	if vars == nil {
		return r.T(key) + "\n"
	}

	safeVars := make(map[string]string, len(vars))
	for k, v := range vars {
		safeVars[k] = html.EscapeString(v)
	}

	return r.T(key, safeVars) + "\n"
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02 15:04:05")
}

func healthEmoji(h string) string {
	switch h {
	case "healthy":
		return "✅"
	case "unhealthy":
		return "⚠️"
	case "starting":
		return "⏳"
	default:
		return "❓"
	}
}
