package snake

import (
	"fmt"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/SarasLad/pocketty/internal/game"
	"github.com/SarasLad/pocketty/internal/ui"
)

type state int

const (
	stateReady state = iota
	statePlaying
	statePaused
	stateOver
)

// gens hands out a fresh id whenever ticking (re)starts, so stale ticks
// from a paused, restarted or abandoned game are ignored.
var gens atomic.Int64

type tickMsg struct{ gen int64 }

func tick(gen int64, d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return tickMsg{gen} })
}

type Model struct {
	g     *Game
	state state
	gen   int64
	best  int
	w, h  int
}

func New() Model { return Model{} }

func (m Model) Init() tea.Cmd { return nil }

// interval is the time between steps; it shrinks as the snake grows.
func (m Model) interval() time.Duration {
	d := 160*time.Millisecond - time.Duration(m.g.Eaten())*5*time.Millisecond
	return max(d, 70*time.Millisecond)
}

// fit picks a board size (in cells) that suits the terminal.
func fit(w, h int) (int, int) {
	if w <= 0 || h <= 0 {
		return 16, 10
	}
	return clamp((w-2)/2, 8, 20), clamp(h-6, 5, 14)
}

func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }

func keyDir(k string) (Dir, bool) {
	switch k {
	case "up", "k", "w":
		return Up, true
	case "down", "j", "s":
		return Down, true
	case "left", "h", "a":
		return Left, true
	case "right", "l", "d":
		return Right, true
	}
	return 0, false
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		// Before the game starts we can still adapt the board to the terminal.
		if m.g == nil || m.state == stateReady {
			m.g = NewGame(fit(m.w, m.h))
			m.state = stateReady
		}
		return m, nil

	case tickMsg:
		if msg.gen != m.gen || m.state != statePlaying {
			return m, nil
		}
		m.g.Step()
		if m.g.Over {
			m.state = stateOver
			m.best = max(m.best, m.g.Score)
			return m, nil
		}
		return m, tick(m.gen, m.interval())

	case tea.KeyPressMsg:
		return m.onKey(msg)
	}
	return m, nil
}

func (m Model) onKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.g == nil {
		m.g = NewGame(fit(m.w, m.h))
	}
	k := key.String()

	switch k {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		return m, func() tea.Msg { return game.BackMsg{} }
	case "r":
		m.g = NewGame(fit(m.w, m.h))
		m.state = stateReady
		m.gen = gens.Add(1) // drop any tick still in flight
		return m, nil
	}

	dir, isDir := keyDir(k)

	switch m.state {
	case stateReady:
		if !isDir && k != "enter" {
			return m, nil
		}
		if isDir {
			m.g.Turn(dir)
		}
		m.state = statePlaying
		m.gen = gens.Add(1)
		return m, tick(m.gen, m.interval())

	case statePlaying:
		if isDir {
			m.g.Turn(dir)
		} else if k == "p" {
			m.state = statePaused
			m.gen = gens.Add(1)
		}

	case statePaused:
		if isDir {
			m.g.Turn(dir)
		}
		if isDir || k == "p" || k == "enter" {
			m.state = statePlaying
			m.gen = gens.Add(1)
			return m, tick(m.gen, m.interval())
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	if m.g == nil {
		return v
	}

	header := ui.Title.Render("SNAKE") + "  " +
		ui.Muted.Render(fmt.Sprintf("score %d · best %d", m.g.Score, max(m.best, m.g.Score)))

	var status string
	switch m.state {
	case stateReady:
		status = ui.Muted.Render("press a direction to start")
	case statePaused:
		status = ui.Accent.Render("paused") + ui.Muted.Render(" · p to resume")
	case stateOver:
		if m.g.Won {
			status = ui.Accent.Render("You win!")
		} else {
			status = ui.Accent.Render("Game over")
		}
		status += ui.Muted.Render(" · r restart")
	default:
		status = ui.Muted.Render("p pause")
	}

	parts := []string{header, renderBoard(m.g), status}
	// On very short screens, drop the help text to keep the board visible.
	if m.h <= 0 || m.h >= m.g.H+6 {
		parts = append(parts, ui.Muted.Render("arrows/hjkl/wasd move\nr restart · q back"))
	}

	v = tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, parts...)))
	v.AltScreen = true
	return v
}
