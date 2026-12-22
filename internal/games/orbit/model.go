package orbit

import (
	"fmt"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/SarasLad/pocketty/internal/game"
	"github.com/SarasLad/pocketty/internal/ui"
)

// The board has a fixed size so every level plays the same everywhere.
const (
	boardCols = 60
	boardRows = 20
	frameTime = time.Second / 30
)

// gens hands out a fresh id per flight, so stale ticks are ignored.
var gens atomic.Int64

type tickMsg struct{ gen int64 }

func tick(gen int64) tea.Cmd {
	return tea.Tick(frameTime, func(time.Time) tea.Msg { return tickMsg{gen} })
}

type Model struct {
	g     *Game
	help  bool
	gen   int64
	total int // shots across all levels
	w, h  int
}

func New() Model { return Model{g: NewGame(boardCols, boardRows), help: true} }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) tooSmall() bool {
	return m.w > 0 && (m.w < boardCols+2 || m.h < boardRows+4)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height

	case tickMsg:
		if msg.gen != m.gen || m.g.State != Flying {
			return m, nil
		}
		m.g.Step(frameTime.Seconds())
		if m.g.State == Flying {
			return m, tick(m.gen)
		}

	case tea.KeyPressMsg:
		return m.onKey(msg.String())
	}
	return m, nil
}

func (m Model) onKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		return m, func() tea.Msg { return game.BackMsg{} }
	}
	if m.tooSmall() {
		return m, nil
	}
	if m.help {
		m.help = false
		// A flight paused by the help screen resumes here.
		if m.g.State == Flying {
			m.gen = gens.Add(1)
			return m, tick(m.gen)
		}
		return m, nil
	}

	switch k {
	case "?":
		m.help = true
		m.gen = gens.Add(1)
	case "r":
		m.g, m.total = NewGame(boardCols, boardRows), 0
		m.gen = gens.Add(1)
	case "left", "h", "a":
		m.g.Aim(2, 0)
	case "right", "l", "d":
		m.g.Aim(-2, 0)
	case "up", "k", "w":
		m.g.Aim(0, 2)
	case "down", "j", "s":
		m.g.Aim(0, -2)
	case "space", "enter":
		switch m.g.State {
		case Aiming:
			m.g.Launch()
			m.total++
			m.gen = gens.Add(1)
			return m, tick(m.gen)
		case Hit:
			m.g.Next()
		}
	}
	return m, nil
}

const howTo = `Sling your probe into the red ring.
Planets pull on it, so bend your shot around them.

left/right   angle
up/down      power
space        launch

The faint trail is your last shot. Use it to correct.
Beat all the levels in as few shots as you can.

press any key to start`

func (m Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true

	title := ui.Title.Render("ORBIT")
	var body string
	switch {
	case m.tooSmall():
		body = ui.Muted.Render(fmt.Sprintf("make the terminal at least %d×%d\nq back", boardCols+2, boardRows+4))
	case m.help:
		body = ui.Muted.Render(howTo)
	default:
		header := title + "  " + ui.Muted.Render(fmt.Sprintf(
			"level %d/%d · shots %d · par %d · total %d",
			m.g.Level+1, len(levels), m.g.Shots, m.g.Par(), m.total))

		var status string
		switch m.g.State {
		case Aiming:
			status = ui.Muted.Render(fmt.Sprintf("angle %+.0f° · power %.0f · space to launch", m.g.Angle, m.g.Power))
		case Flying:
			status = ui.Muted.Render("in flight…")
		case Hit:
			status = ui.Accent.Render("Hit!") + ui.Muted.Render(" · space to continue")
		case Cleared:
			status = ui.Accent.Render(fmt.Sprintf("All clear in %d shots!", m.total)) + ui.Muted.Render(" · r restart")
		}

		parts := []string{header, renderBoard(m.g), status}
		if m.h <= 0 || m.h >= boardRows+6 {
			parts = append(parts, ui.Muted.Render("? how to play · r restart · q back"))
		}
		v = tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, parts...)))
		v.AltScreen = true
		return v
	}

	v = tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, title, "", body)))
	v.AltScreen = true
	return v
}
