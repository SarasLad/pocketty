package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/game"
	"github.com/SarasLad/pocketty/internal/game2048"
	"github.com/SarasLad/pocketty/internal/menu"
	"github.com/SarasLad/pocketty/internal/snake"
	"github.com/SarasLad/pocketty/internal/minesweeper"
	"github.com/SarasLad/pocketty/internal/breach"
)

// games maps menu entries to constructors. Adding a game = adding a line.
var games = map[string]func() tea.Model{
	"2048": func() tea.Model { return game2048.New() },
	"Snake": func() tea.Model { return snake.New() },
	"Minesweeper": func() tea.Model { return minesweeper.New() },
	"Breach": func() tea.Model { return breach.New() },
}

type Model struct {
	menu   tea.Model
	active tea.Model // nil while the menu is showing
	size   tea.WindowSizeMsg
}

func New() Model {
	return Model{menu: menu.New()}
}

func (m Model) Init() tea.Cmd { return m.menu.Init() }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = msg
		m.menu, _ = m.menu.Update(msg)
		if m.active != nil {
			var cmd tea.Cmd
			m.active, cmd = m.active.Update(msg)
			return m, cmd
		}
		return m, nil

	case menu.SelectMsg:
		start, ok := games[msg.Name]
		if !ok {
			return m, nil
		}
		m.active = start()
		m.active, _ = m.active.Update(m.size)
		return m, m.active.Init()

	case menu.TickMsg:
		// Frame ticks always go to the menu, even while a game is open,
		// so the animation never stops or doubles up when you come back.
		var cmd tea.Cmd
		m.menu, cmd = m.menu.Update(msg)
		return m, cmd

	case game.BackMsg:
		m.active = nil
		return m, nil
	}

	var cmd tea.Cmd
	if m.active != nil {
		m.active, cmd = m.active.Update(msg)
	} else {
		m.menu, cmd = m.menu.Update(msg)
	}
	return m, cmd
}

func (m Model) View() tea.View {
	if m.active != nil {
		return m.active.View()
	}
	return m.menu.View()
}