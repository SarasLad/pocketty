package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/game"
	"github.com/SarasLad/pocketty/internal/menu"
	"github.com/SarasLad/pocketty/internal/registry"
)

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

	case menu.TickMsg:
		// Frame ticks always go to the menu, even while a game is open,
		// so the animation never stops or doubles up when you come back.
		var cmd tea.Cmd
		m.menu, cmd = m.menu.Update(msg)
		return m, cmd

	case menu.SelectMsg:
		info, ok := registry.Lookup(msg.Name)
		if !ok {
			return m, nil
		}
		m.active = info.New()
		m.active, _ = m.active.Update(m.size)
		return m, m.active.Init()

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
	var v tea.View
	if m.active != nil {
		v = m.active.View()
	} else {
		v = m.menu.View()
	}
	v.AltScreen = true
	return v
}
