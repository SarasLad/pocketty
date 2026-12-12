package menu

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// SelectMsg is sent when the player picks a game.
type SelectMsg struct{ Name string }

type Model struct {
	items  []string
	cursor int
}

func New() Model {
	return Model{items: []string{"2048", "Snake", "Minesweeper"}}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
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
	var b strings.Builder
	b.WriteString("pocketty\n\n")
	for i, item := range m.items {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		fmt.Fprintf(&b, "%s%s\n", cursor, item)
	}
	b.WriteString("\n↑/↓ move • enter play • q quit\n")

	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}