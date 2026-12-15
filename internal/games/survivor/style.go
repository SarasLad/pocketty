package survivor

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/SarasLad/pocketty/internal/ui"
)

func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }

// hud renders the two header lines: title and clock, then HP, level and XP.
func hud(g *Game) string {
	hpColor := "#6fcf9f"
	if g.HP <= 2 {
		hpColor = "#f65e3b"
	}
	hp := max(g.HP, 0)
	hpBar := lipgloss.NewStyle().Foreground(lipgloss.Color(hpColor)).Render(strings.Repeat("█", hp)) +
		ui.Muted.Render(strings.Repeat("░", max(g.MaxHP-hp, 0)))

	const xpW = 8
	filled := clamp(g.XP*xpW/g.XPNeed(), 0, xpW)
	xpBar := lipgloss.NewStyle().Foreground(lipgloss.Color("#4fd1c5")).Render(strings.Repeat("█", filled)) +
		ui.Muted.Render(strings.Repeat("░", xpW-filled))

	left := g.SecondsLeft()
	clock := fmt.Sprintf("%d:%02d", left/60, left%60)

	line1 := ui.Title.Render("SURVIVOR") + "  " + ui.Muted.Render(clock)
	line2 := "HP " + hpBar + ui.Muted.Render(fmt.Sprintf("  LV %d ", g.Level)) + xpBar
	return line1 + "\n" + line2
}
