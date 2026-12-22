package menu

import (
	"fmt"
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
const visibleRows = 6                     // games shown before the list scrolls

func tick() tea.Cmd {
	return tea.Tick(frameDelay, func(time.Time) tea.Msg { return TickMsg{} })
}

type Model struct {
	items  []string
	cursor int
	w, h   int
	frame  int
	offset int // index of the first visible game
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
				m.scroll()
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
				m.scroll()
			}
		case "enter":
			name := m.items[m.cursor]
			return m, func() tea.Msg { return SelectMsg{Name: name} }
		}
	}
	return m, nil
}

// scroll moves the window so the cursor stays visible.
func (m *Model) scroll() {
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visibleRows {
		m.offset = m.cursor - visibleRows + 1
	}
}

// list renders the visible games, with hints for any that are hidden.
func (m Model) list() string {
	n := len(m.items)
	shown := min(n, visibleRows)

	width := 0
	for _, item := range m.items {
		width = max(width, lipgloss.Width(item))
	}

	rows := make([]string, shown)
	for row := range rows {
		i := m.offset + row
		name := fmt.Sprintf("%-*s", width, m.items[i])
		if i == m.cursor {
			rows[row] = ui.Accent.Render("▸ " + name)
		} else {
			rows[row] = "  " + name
		}
	}

	if n > visibleRows {
		// Both lines are always there, so the menu doesn't jump while scrolling.
		above, below := " ", " "
		if m.offset > 0 {
			above = ui.Muted.Render("▲")
		}
		if hidden := n - m.offset - shown; hidden > 0 {
			below = ui.Muted.Render("▼")
		}
		rows = append([]string{above, ""}, append(rows, "", below)...)
	}
	return strings.Join(rows, "\n")
}

func (m Model) View() tea.View {
	shown := len(m.items)
	if shown > visibleRows {
		shown = visibleRows + 4
	}
	title := ui.Title.Render("pocketty")
	switch {
	case m.w >= lipgloss.Width(bigBanner) && m.h >= lipgloss.Height(bigBanner)+shown+3:
		title = bigBanner
	case m.w >= ui.BannerWidth && m.h >= 7+shown:
		title = ui.Banner()
	}
	parts := []string{title, ""}

	if m.w >= 22 && m.h >= lipgloss.Height(title)+shown+9 {
		parts = append(parts, renderScene(m.frame, min(m.w-2, maxScene)), "")
	}

	parts = append(parts, m.list(), "", ui.Muted.Render("↑/↓ move · enter play · q quit"))

	content := lipgloss.JoinVertical(lipgloss.Center, parts...)

	v := tea.NewView(ui.Center(m.w, m.h, content))
	v.AltScreen = true
	return v
}
