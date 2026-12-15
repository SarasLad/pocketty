package breach

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/SarasLad/pocketty/internal/ui"
)

var codeColors = map[string]string{
	"1C": "#6fa8ff",
	"55": "#6fcf9f",
	"BD": "#e0b050",
	"E9": "#b896dc",
	"7A": "#4fd1c5",
	"FF": "#f65e3b",
}

const (
	dimFg    = "#4a4f5a"
	emptyFg  = "#5c6370"
	lineBg   = "#2f3b4a"
	matchBg  = "#3a3f4b"
	cursorBg = "#edc22e"
	cursorFg = "#1f1e1c"
)

var frame = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("#5c6370"))

func codeFg(code string) string {
	if c, ok := codeColors[code]; ok {
		return c
	}
	return "#cfd8e3"
}

func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }

// renderCell draws one grid cell, four columns wide.
func renderCell(code string, used, onLine, cursor bool) string {
	st := lipgloss.NewStyle().Width(4).AlignHorizontal(lipgloss.Center).Bold(true)
	switch {
	case cursor:
		st = st.Foreground(lipgloss.Color(cursorFg)).Background(lipgloss.Color(cursorBg))
	case used:
		st = st.Foreground(lipgloss.Color(dimFg)).Bold(false)
	case onLine:
		st = st.Foreground(lipgloss.Color(codeFg(code))).Background(lipgloss.Color(lineBg))
	default:
		st = st.Foreground(lipgloss.Color(codeFg(code))).Bold(false).Faint(true)
	}
	return st.Render(code)
}

func renderGrid(g *Game, cur int, compact bool) string {
	curPos := g.LineCell(cur)

	var b strings.Builder
	for r := 0; r < g.N; r++ {
		if r > 0 {
			b.WriteByte('\n')
		}
		for c := 0; c < g.N; c++ {
			onLine := !g.Over && ((!g.Vertical() && r == g.Line()) || (g.Vertical() && c == g.Line()))
			isCursor := !g.Over && r == curPos.R && c == curPos.C
			b.WriteString(renderCell(g.Grid[r][c], g.Used(r, c), onLine, isCursor))
		}
	}
	if compact {
		return b.String()
	}
	return frame.Render(b.String())
}

func renderTarget(g *Game, i int) string {
	t := g.Targets[i]
	prog := g.Progress(i)

	var b strings.Builder
	for j, c := range t.Seq {
		st := lipgloss.NewStyle().Foreground(lipgloss.Color(codeFg(c))).Bold(true)
		switch {
		case t.Done:
			st = st.Foreground(lipgloss.Color(dimFg)).Bold(false)
		case j < prog:
			st = st.Background(lipgloss.Color(matchBg))
		}
		b.WriteString(st.Render(" " + c + " "))
	}

	if t.Done {
		b.WriteString(ui.Accent.Render(" ✓"))
	} else {
		b.WriteString(ui.Muted.Render(fmt.Sprintf(" +%d", t.Reward)))
	}
	return b.String()
}

func renderTargets(g *Game) string {
	lines := make([]string, len(g.Targets))
	for i := range g.Targets {
		lines[i] = renderTarget(g, i)
	}
	return strings.Join(lines, "\n")
}

func renderBuffer(g *Game) string {
	var b strings.Builder
	for i := 0; i < g.BufSize; i++ {
		if i < len(g.Buffer) {
			p := g.Buffer[i]
			code := g.Grid[p.R][p.C]
			b.WriteString(lipgloss.NewStyle().
				Foreground(lipgloss.Color(codeFg(code))).
				Bold(true).
				Render(" " + code + " "))
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(emptyFg)).Render(" ·· "))
		}
	}
	return b.String()
}

func timeBar(left, limit time.Duration) string {
	const width = 10
	filled := 0
	if limit > 0 {
		filled = int((left*width + limit - 1) / limit)
	}
	filled = clamp(filled, 0, width)

	color := "#6fcf9f"
	if filled <= 3 {
		color = "#f65e3b"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(strings.Repeat("█", filled)) +
		ui.Muted.Render(strings.Repeat("░", width-filled))
}
