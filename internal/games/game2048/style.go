package game2048

import (
	"strconv"

	"charm.land/lipgloss/v2"
)

type tileStyle struct{ bg, fg string }

var tileStyles = map[int]tileStyle{
	2:    {"#eee4da", "#776e65"},
	4:    {"#ede0c8", "#776e65"},
	8:    {"#f2b179", "#f9f6f2"},
	16:   {"#f59563", "#f9f6f2"},
	32:   {"#f67c5f", "#f9f6f2"},
	64:   {"#f65e3b", "#f9f6f2"},
	128:  {"#edcf72", "#f9f6f2"},
	256:  {"#edcc61", "#f9f6f2"},
	512:  {"#edc850", "#f9f6f2"},
	1024: {"#edc53f", "#f9f6f2"},
	2048: {"#edc22e", "#f9f6f2"},
}

const (
	emptyBg = "#3b3836"
	bigBg   = "#3c3a32" // tiles above 2048
	bigFg   = "#f9f6f2"
)

// layout is the size of one tile and the gap between tiles, in terminal cells.
type layout struct{ cellW, cellH, gap int }

// pickLayout chooses the roomy layout when the terminal is big enough,
// otherwise the compact one (fits a phone, even with the keyboard open).
func pickLayout(w, h int) layout {
	if w >= 34 && h >= 22 {
		return layout{cellW: 7, cellH: 3, gap: 1}
	}
	return layout{cellW: 5, cellH: 1, gap: 1}
}

func renderCell(v int, l layout) string {
	st := lipgloss.NewStyle().
		Width(l.cellW).
		Height(l.cellH).
		AlignHorizontal(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Bold(true)

	if v == 0 {
		return st.Background(lipgloss.Color(emptyBg)).Render("")
	}
	ts, ok := tileStyles[v]
	if !ok {
		ts = tileStyle{bigBg, bigFg}
	}
	return st.
		Foreground(lipgloss.Color(ts.fg)).
		Background(lipgloss.Color(ts.bg)).
		Render(strconv.Itoa(v))
}

func renderBoard(b *Board, l layout) string {
	gap := lipgloss.NewStyle().Width(l.gap).Height(l.cellH).Render("")

	var rows []string
	for r := 0; r < Size; r++ {
		var parts []string
		for c := 0; c < Size; c++ {
			if c > 0 {
				parts = append(parts, gap)
			}
			parts = append(parts, renderCell(b.Cell(r, c), l))
		}
		if r > 0 {
			rows = append(rows, "")
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, parts...))
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}
