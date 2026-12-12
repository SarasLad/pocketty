package menu

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/ui"
)

// SelectMsg is sent when the player picks a game.
type SelectMsg struct{ Name string }

type Model struct {
	items  []string
	cursor int
	w, h   int
}

func New() Model {
	return Model{items: []string{"2048", "Snake", "Minesweeper"}}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter":
			name := m.items[m.cursor]
			return m, func() tea.Msg { return SelectMsg{Name: name} }
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	rows := []string{ui.Title.Render("pocketty"), ""}
	for i, item := range m.items {
		if i == m.cursor {
			rows = append(rows, ui.Accent.Render("▸ "+item))
		} else {
			rows = append(rows, "  "+item)
		}
	}
	rows = append(rows, "", ui.Muted.Render("↑/↓ move · enter play · q quit"))

	v := tea.NewView(ui.Center(m.w, m.h, strings.Join(rows, "\n")))
	v.AltScreen = true
	return v
}