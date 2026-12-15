package minesweeper

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

var numColors = [9]string{"", "#6fa8ff", "#6fcf9f", "#f65e3b", "#b896dc", "#e0b050", "#4fd1c5", "#eeeeee", "#8a8a8a"}

var hiddenBg = [2]string{"#4a4a52", "#44444c"}

const (
	openBg   = "#2b2a28"
	cursorBg = "#edc22e"
	cursorFg = "#1f1e1c"
	redFg    = "#f65e3b"
	hitBg    = "#e5533d"
	lightFg  = "#f9f6f2"
)

var frame = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("#5c6370"))

// renderCell draws one cell, two terminal columns wide.
func renderCell(g *Game, i int, isCursor bool) string {
	c := g.Cells[i]
	x, y := i%g.W, i/g.W

	bg := hiddenBg[(x+y)%2]
	fg := lightFg
	text := "  "

	switch {
	case c.Open && c.Mine:
		bg, fg, text = openBg, redFg, "* "
		if i == g.Hit {
			bg, fg = hitBg, lightFg
		}
	case c.Open:
		bg = openBg
		if c.Adj > 0 {
			text, fg = strconv.Itoa(c.Adj)+" ", numColors[c.Adj]
		}
	case c.Flag && g.Over && !c.Mine:
		fg, text = redFg, "x "
	case c.Flag:
		fg, text = redFg, "F "
	}

	if isCursor {
		bg, fg = cursorBg, cursorFg
	}

	return lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(fg)).
		Background(lipgloss.Color(bg)).
		Render(text)
}

func renderBoard(g *Game, cx, cy int) string {
	var b strings.Builder
	for y := 0; y < g.H; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		for x := 0; x < g.W; x++ {
			b.WriteString(renderCell(g, y*g.W+x, !g.Over && x == cx && y == cy))
		}
	}
	return frame.Render(b.String())
}
