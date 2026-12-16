package menu

import "charm.land/lipgloss/v2"

func shade(code, line string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(code)).Render(line)
}

// bigBanner is the menu title.
var bigBanner = lipgloss.JoinVertical(lipgloss.Left,
	shade("15", "█▀█ █▀█ █▀▀ █ █ █▀▀ ▀█▀ ▀█▀ █ █"),
	shade("14", "█▀▀ █ █ █   █▀▄ █▀▀  █   █  ▀█▀"),
	shade("12", "▀   ▀▀▀ ▀▀▀ ▀ ▀ ▀▀▀  ▀   ▀   ▀ "),
)
