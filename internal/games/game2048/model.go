package game2048

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/SarasLad/pocketty/internal/game"
	"github.com/SarasLad/pocketty/internal/ui"
)

type Model struct {
	board *Board
	score int
	w, h  int
}

func New() Model { return Model{board: NewBoard()} }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil
	case tea.KeyPressMsg:
		return m.onKey(msg)
	}
	return m, nil
}

func (m Model) onKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		return m, func() tea.Msg { return game.BackMsg{} }
	case "r":
		fresh := New()
		fresh.w, fresh.h = m.w, m.h
		return fresh, nil
	}

	if m.board.Over() {
		return m, nil
	}

	var dir Dir
	switch key.String() {
	case "left", "h", "a":
		dir = Left
	case "right", "l", "d":
		dir = Right
	case "up", "k", "w":
		dir = Up
	case "down", "j", "s":
		dir = Down
	default:
		return m, nil
	}

	if moved, gained := m.board.Move(dir); moved {
		m.score += gained
		m.board.Spawn()
	}
	return m, nil
}

func (m Model) View() tea.View {
	l := pickLayout(m.w, m.h)

	header := ui.Title.Render("2048") + "  " + ui.Muted.Render(fmt.Sprintf("score %d", m.score))
	help := ui.Muted.Render("arrows/hjkl/wasd move\nr restart · q back")

	parts := []string{header, "", renderBoard(m.board, l), ""}
	switch {
	case m.board.Over():
		parts = append(parts, ui.Accent.Render("Game over!")+ui.Muted.Render("  r to restart"))
	case m.board.Max() >= 2048:
		parts = append(parts, ui.Accent.Render("You made 2048! Keep going"))
	}
	parts = append(parts, help)

	content := lipgloss.JoinVertical(lipgloss.Center, parts...)

	v := tea.NewView(ui.Center(m.w, m.h, content))
	v.AltScreen = true
	return v
}
