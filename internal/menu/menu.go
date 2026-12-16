package menu

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/SarasLad/pocketty/internal/registry"
	"github.com/SarasLad/pocketty/internal/ui"
)

// SelectMsg is sent when the player picks a game.
type SelectMsg struct{ Name string }

// TickMsg advances the menu animation by one frame.
type TickMsg struct{}

const frameDelay = 125 * time.Millisecond // ~8 frames per second

func tick() tea.Cmd {
	return tea.Tick(frameDelay, func(time.Time) tea.Msg { return TickMsg{} })
}

type Model struct {
	items  []string
	cursor int
	w, h   int
	frame  int
}

func New() Model {
	games := registry.All()
	items := make([]string, len(games))
	for i, g := range games {
		items[i] = g.Name
	}
	return Model{items: items}
}

func (m Model) Init() tea.Cmd { return tick() }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case TickMsg:
		m.frame = (m.frame + 1) % trackLen
		return m, tick()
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
	title := ui.Title.Render("pocketty")
	switch {
	case m.w >= lipgloss.Width(bigBanner) && m.h >= lipgloss.Height(bigBanner)+len(m.items)+3:
		title = bigBanner
	case m.w >= ui.BannerWidth && m.h >= 7+len(m.items):
		title = ui.Banner()
	}
	parts := []string{title, ""}

	if m.w >= 22 && m.h >= lipgloss.Height(title)+len(m.items)+9 {
		parts = append(parts, renderScene(m.frame, min(m.w-2, maxScene)), "")
	}

	rows := make([]string, len(m.items))
	for i, item := range m.items {
		if i == m.cursor {
			rows[i] = ui.Accent.Render("▸ " + item)
		} else {
			rows[i] = "  " + item
		}
	}
	parts = append(parts, strings.Join(rows, "\n"), "", ui.Muted.Render("↑/↓ move · enter play · q quit"))

	content := lipgloss.JoinVertical(lipgloss.Center, parts...)

	v := tea.NewView(ui.Center(m.w, m.h, content))
	v.AltScreen = true
	return v
}
