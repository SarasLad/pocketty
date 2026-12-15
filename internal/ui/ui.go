package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	Title  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#edc22e"))
	Accent = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#f59563"))
	Muted  = lipgloss.NewStyle().Foreground(lipgloss.Color("#8a8a8a"))
)

// Center places content in the middle of a w x h screen.
// Before the first size message arrives (w or h is 0) it returns content as is.
func Center(w, h int, content string) string {
	if w <= 0 || h <= 0 {
		return content
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, content)
}

var body = lipgloss.NewStyle().Foreground(lipgloss.Color("#cfd8e3"))

// HowTo renders a "how to play" block: a heading, then the given lines.
func HowTo(lines ...string) string {
	return Accent.Render("HOW TO PLAY") + "\n" + body.Render(strings.Join(lines, "\n"))
}
