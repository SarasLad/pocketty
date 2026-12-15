package snake

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Each cell is two terminal columns wide, so it looks roughly square.
var (
	cellEven = lipgloss.NewStyle().Background(lipgloss.Color("#2b2a28")).Render("  ")
	cellOdd  = lipgloss.NewStyle().Background(lipgloss.Color("#302f2c")).Render("  ")
	cellBody = lipgloss.NewStyle().Background(lipgloss.Color("#4fae7b")).Render("  ")
	cellHead = lipgloss.NewStyle().Background(lipgloss.Color("#8de3b0")).Render("  ")
	cellFood = lipgloss.NewStyle().Background(lipgloss.Color("#e5533d")).Render("  ")

	frame = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#5c6370"))
)

func renderBoard(g *Game) string {
	grid := make([]string, g.W*g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			if (x+y)%2 == 0 {
				grid[y*g.W+x] = cellEven
			} else {
				grid[y*g.W+x] = cellOdd
			}
		}
	}

	grid[g.Food.Y*g.W+g.Food.X] = cellFood
	for i, p := range g.Body {
		if i == 0 {
			grid[p.Y*g.W+p.X] = cellHead
		} else {
			grid[p.Y*g.W+p.X] = cellBody
		}
	}

	var b strings.Builder
	for y := 0; y < g.H; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		for x := 0; x < g.W; x++ {
			b.WriteString(grid[y*g.W+x])
		}
	}
	return frame.Render(b.String())
}
