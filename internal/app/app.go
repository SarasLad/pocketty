package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/game"
	"github.com/SarasLad/pocketty/internal/game2048"
	"github.com/SarasLad/pocketty/internal/menu"
)

// games maps menu entries to constructors. Adding a game = adding a line.
var games = map[string]func() tea.Model{
	"2048": func() tea.Model { return game2048.New() },
}

type Model struct {
	menu    tea.Model
	current tea.Model
}

func New() Model {
	m := menu.New()
	return Model{menu: m, current: m}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case menu.SelectMsg:
		if start, ok := games[msg.Name]; ok {
			m.menu = m.current // remember the menu's cursor
			m.current = start()
			return m, m.current.Init()
		}
		return m, nil
	case game.BackMsg:
		m.current = m.menu
		return m, nil
	}

	var cmd tea.Cmd
	m.current, cmd = m.current.Update(msg)
	return m, cmd
}

func (m Model) View() tea.View { return m.current.View() }