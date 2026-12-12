package game2048

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/game"
)

type Model struct {
	board *Board
	score int
}

func New() Model { return Model{board: NewBoard()} }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		return m, func() tea.Msg { return game.BackMsg{} }
	case "r":
		return New(), nil
	}

	if m.board.Over() {
		return m, nil
	}

	var dir Dir
	switch key.String() {
	case "left", "h":
		dir = Left
	case "right", "l":
		dir = Right
	case "up", "k":
		dir = Up
	case "down", "j":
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
	var b strings.Builder
	fmt.Fprintf(&b, "2048   score %d\n\n", m.score)
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			if v := m.board.Cell(r, c); v == 0 {
				b.WriteString("     .")
			} else {
				fmt.Fprintf(&b, "%6d", v)
			}
		}
		b.WriteString("\n\n")
	}

	switch {
	case m.board.Over():
		b.WriteString("Game over! r to restart\n")
	case m.board.Max() >= 2048:
		b.WriteString("You made 2048! Keep going\n")
	}
	b.WriteString("arrows or hjkl: move\nr: restart   q: back\n")

	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}