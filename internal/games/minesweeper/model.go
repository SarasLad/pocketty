package minesweeper

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/SarasLad/pocketty/internal/game"
	"github.com/SarasLad/pocketty/internal/ui"
)

type Model struct {
	g      *Game
	cx, cy int // cursor
	w, h   int // terminal size
}

func New() Model { return Model{} }

func (m Model) Init() tea.Cmd { return nil }

func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }

// fit picks a board size (in cells) and mine count for the terminal.
func fit(w, h int) (cols, rows, mines int) {
	if w <= 0 || h <= 0 {
		return 9, 9, 10
	}
	cols = clamp((w-2)/2, 6, 12)
	rows = clamp(h-7, 6, 10)
	return cols, rows, max(5, cols*rows/8)
}

// fresh returns the model with a new game sized to the terminal.
func (m Model) fresh() Model {
	cols, rows, mines := fit(m.w, m.h)
	m.g = NewGame(cols, rows, mines)
	m.cx, m.cy = cols/2, rows/2
	return m
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		// Until the first move, the board can still adapt to the terminal.
		if m.g == nil || !m.g.Started() {
			m = m.fresh()
		}
		return m, nil
	case tea.KeyPressMsg:
		return m.onKey(msg)
	}
	return m, nil
}

func (m Model) onKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.g == nil {
		m = m.fresh()
	}
	k := key.String()

	switch k {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		return m, func() tea.Msg { return game.BackMsg{} }
	case "r":
		return m.fresh(), nil
	}

	if m.g.Over {
		return m, nil
	}

	switch k {
	case "left", "h", "a":
		m.cx = max(m.cx-1, 0)
	case "right", "l", "d":
		m.cx = min(m.cx+1, m.g.W-1)
	case "up", "k", "w":
		m.cy = max(m.cy-1, 0)
	case "down", "j", "s":
		m.cy = min(m.cy+1, m.g.H-1)
	case "space", " ", "enter":
		m.g.Open(m.cx, m.cy)
	case "f":
		m.g.ToggleFlag(m.cx, m.cy)
	}
	return m, nil
}

func (m Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	if m.g == nil {
		return v
	}

	header := ui.Title.Render("MINESWEEPER") + "  " +
		ui.Muted.Render(fmt.Sprintf("mines left %d", m.g.Mines-m.g.Flags()))

	var status string
	switch {
	case m.g.Won:
		status = ui.Accent.Render("Cleared!") + ui.Muted.Render(" · r restart")
	case m.g.Over:
		status = ui.Accent.Render("Boom!") + ui.Muted.Render(" · r restart")
	default:
		status = ui.Muted.Render("space open · f flag")
	}

	parts := []string{header, renderBoard(m.g, m.cx, m.cy), status}
	// On very short screens, drop the help text to keep the board visible.
	if m.h <= 0 || m.h >= m.g.H+6 {
		parts = append(parts, ui.Muted.Render("move: arrows/hjkl/wasd\nr restart · q back"))
	}

	v = tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, parts...)))
	v.AltScreen = true
	return v
}
