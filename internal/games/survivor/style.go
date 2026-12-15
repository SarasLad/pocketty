package survivor

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/SarasLad/pocketty/internal/ui"
)

// Each cell is two terminal columns wide, so it looks roughly square.
var (
	floorA = lipgloss.NewStyle().Background(lipgloss.Color("#2b2a28")).Render("  ")
	floorB = lipgloss.NewStyle().Background(lipgloss.Color("#302f2c")).Render("  ")

	frame = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#5c6370"))
)

func glyph(text, fg, bg string) string {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(fg)).
		Background(lipgloss.Color(bg)).
		Render(text)
}

func enemyCell(k Kind) string {
	switch k {
	case Runner:
		return glyph("//", "#1f1e1c", "#e0902f")
	case Tank:
		return glyph("##", "#f9f6f2", "#8a5fb0")
	default:
		return glyph("><", "#f9f6f2", "#c94a3a")
	}
}

func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }

func renderBoard(g *Game) string {
	cells := make([]string, g.W*g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			if (x+y)%2 == 0 {
				cells[y*g.W+x] = floorA
			} else {
				cells[y*g.W+x] = floorB
			}
		}
	}

	gem := glyph("<>", "#4fd1c5", "#2b2a28")
	for _, gm := range g.Gems {
		cells[gm.Y*g.W+gm.X] = gem
	}
	for _, e := range g.Enemies {
		cells[e.Y*g.W+e.X] = enemyCell(e.Kind)
	}
	flash := glyph("**", "#1f1e1c", "#f9f6f2")
	for _, p := range g.Hits {
		cells[p.Y*g.W+p.X] = flash
	}

	player := glyph("()", "#1f1e1c", "#8de3b0")
	if g.Hurt() && g.Tick%2 == 0 {
		player = glyph("()", "#f9f6f2", "#f65e3b")
	}
	cells[g.Player.Y*g.W+g.Player.X] = player

	var b strings.Builder
	for y := 0; y < g.H; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		for x := 0; x < g.W; x++ {
			b.WriteString(cells[y*g.W+x])
		}
	}
	return frame.Render(b.String())
}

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
