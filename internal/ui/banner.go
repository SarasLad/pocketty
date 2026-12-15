package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// BannerWidth is the width of the banner in terminal columns.
const BannerWidth = 31

// Eight letters, three columns each, one space between.
var bannerArt = []string{
	"╔═╗ ╔═╗ ╔═╗ ╦╔═ ╔═╗ ╔╦╗ ╔╦╗ ╦ ╦",
	"╠═╝ ║ ║ ║   ╠╩╗ ║╣   ║   ║  ╚╦╝",
	"╩   ╚═╝ ╚═╝ ╩ ╩ ╚═╝  ╩   ╩   ╩ ",
}

var bannerColors = []string{
	"#f2b179", "#f59563", "#f67c5f", "#f65e3b",
	"#edcf72", "#edcc61", "#edc850", "#edc22e",
}

// Banner returns the title art with one colour per letter.
func Banner() string {
	lines := make([]string, len(bannerArt))
	for i, line := range bannerArt {
		runes := []rune(line)
		var b strings.Builder
		for l, col := range bannerColors {
			start := l * 4
			if start+3 > len(runes) {
				break
			}
			style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(col))
			b.WriteString(style.Render(string(runes[start : start+3])))
			if l < len(bannerColors)-1 {
				b.WriteString(" ")
			}
		}
		lines[i] = b.String()
	}
	return strings.Join(lines, "\n")
}
