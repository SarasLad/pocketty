package survivor

import (
	"fmt"
	"math/rand/v2"
	"strings"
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
	stateChoosing
	stateOver
)

const tickEvery = 100 * time.Millisecond // 10 frames per second

// gens hands out a fresh id each time ticking (re)starts, so stale ticks
// from a paused, restarted or abandoned game are ignored.
var gens atomic.Int64

type tickMsg struct{ gen int64 }

func tick(gen int64) tea.Cmd {
	return tea.Tick(tickEvery, func(time.Time) tea.Msg { return tickMsg{gen} })
}

var howTo = []string{
	"Survive 3:00 and you win.",
	"You auto-shoot nearby foes.",
	"Steer: arrows, wasd or hjkl.",
	"You keep running until you",
	"tap another way or space.",
	"Walk over gems for XP and",
	"pick an upgrade each level.",
	"p pause · r restart · q back",
}

type Model struct {
	g      *Game
	state  state
	gen    int64
	cursor int // selected upgrade while choosing
	intro  bool
	tile   int      // pixels per tile
	fx     []effect // spark bursts
	w, h   int
}

func New() Model { return Model{intro: true} }

func (m Model) Init() tea.Cmd { return nil }

// fit picks the arena size (in tiles) and the tile size (in pixels).
func fit(w, h int) (cols, rows, tile int) {
	if w <= 0 || h <= 0 {
		return 20, 10, 3
	}
	px := max(h-3, 8) * 2 // pixel rows left for the picture after the HUD and status
	tile = 3
	if w >= 56 && px >= 32 {
		tile = 4
	}
	return clamp(w/tile, 12, 32), clamp(px/tile, 7, 16), tile
}

func (m Model) fresh() Model {
	cols, rows, tile := fit(m.w, m.h)
	m.g = NewGame(cols, rows, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	m.tile = tile
	m.fx = nil
	m.state = stateReady
	m.cursor = 0
	m.gen = gens.Add(1)
	return m
}

func keyDir(k string) (dx, dy int, ok bool) {
	switch k {
	case "up", "k", "w":
		return 0, -1, true
	case "down", "j", "s":
		return 0, 1, true
	case "left", "h", "a":
		return -1, 0, true
	case "right", "l", "d":
		return 1, 0, true
	}
	return 0, 0, false
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		// Until the run starts, the arena can still adapt to the terminal.
		if m.g == nil || m.state == stateReady {
			m = m.fresh()
		}
		return m, nil

	case tickMsg:
		if msg.gen != m.gen || m.state != statePlaying {
			return m, nil
		}
		m.g.Step()
		m.fx = stepEffects(m.fx, m.g.Hits)
		switch {
		case m.g.Over:
			m.state = stateOver
			return m, nil
		case m.g.Choosing():
			m.state = stateChoosing
			m.cursor = 0
			return m, nil
		}
		return m, tick(m.gen)

	case tea.KeyPressMsg:
		return m.onKey(msg)
	}
	return m, nil
}

func (m Model) onKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.g == nil {
		m = m.fresh()
	}
	k := key.String()

	switch k {
	case "ctrl+c":
		return m, tea.Quit
	case "q", "esc":
		return m, func() tea.Msg { return game.BackMsg{} }
	}

	// Any other key dismisses the how-to screen.
	if m.intro {
		m.intro = false
		return m, nil
	}

	if k == "r" {
		return m.fresh(), nil
	}
	if k == "?" && m.state != statePlaying && m.state != stateChoosing {
		m.intro = true
		return m, nil
	}

	switch m.state {
	case stateChoosing:
		return m.onChoose(k)
	case stateOver:
		return m, nil
	}

	if dx, dy, ok := keyDir(k); ok {
		m.g.Steer(dx, dy)
		if m.state != statePlaying { // starting, or resuming from pause
			m.state = statePlaying
			m.gen = gens.Add(1)
			return m, tick(m.gen)
		}
		return m, nil
	}

	switch k {
	case "space", " ", "x":
		m.g.Stop()
	case "p":
		switch m.state {
		case statePlaying:
			m.state = statePaused
			m.gen = gens.Add(1)
		case statePaused:
			m.state = statePlaying
			m.gen = gens.Add(1)
			return m, tick(m.gen)
		}
	}
	return m, nil
}

func (m Model) onChoose(k string) (tea.Model, tea.Cmd) {
	n := len(m.g.Choices)
	pick := -1

	switch k {
	case "1", "2", "3":
		pick = int(k[0] - '1')
	case "up", "k", "w", "left", "h", "a":
		m.cursor = max(m.cursor-1, 0)
	case "down", "j", "s", "right", "l", "d":
		m.cursor = min(m.cursor+1, n-1)
	case "enter", "space", " ":
		pick = m.cursor
	}
	if pick < 0 || pick >= n {
		return m, nil
	}

	m.g.Choose(pick)
	if m.g.Choosing() { // enough XP was left for another level
		m.cursor = 0
		return m, nil
	}
	m.state = statePlaying
	m.gen = gens.Add(1)
	return m, tick(m.gen)
}

func (m Model) statusLine() string {
	switch m.state {
	case stateReady:
		return ui.Muted.Render("press a direction · ? help")
	case statePaused:
		return ui.Accent.Render("paused") + ui.Muted.Render(" · move to resume")
	case stateOver:
		text := "Overrun!"
		if m.g.Won {
			text = "You survived!"
		}
		return ui.Accent.Render(text) + ui.Muted.Render(fmt.Sprintf(" · %d kills · r", m.g.Kills))
	default:
		return ui.Muted.Render(fmt.Sprintf("kills %d · space stop", m.g.Kills))
	}
}

func (m Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	if m.g == nil {
		return v
	}
	if m.intro {
		return m.introView()
	}
	if m.state == stateChoosing {
		return m.chooseView()
	}

	parts := []string{hud(m.g), renderScene(m.g, m.fx, m.tile), m.statusLine()}
	v = tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, parts...)))
	v.AltScreen = true
	return v
}

func (m Model) chooseView() tea.View {
	rows := make([]string, 0, len(m.g.Choices))
	for i, u := range m.g.Choices {
		line := fmt.Sprintf("%d  %-11s %s", i+1, u.Name, u.Desc)
		if i == m.cursor {
			rows = append(rows, ui.Accent.Render("▸ "+line))
		} else {
			rows = append(rows, "  "+line)
		}
	}

	parts := []string{
		ui.Title.Render(fmt.Sprintf("LEVEL UP!  Lv %d", m.g.Level)),
		"",
		strings.Join(rows, "\n"),
		"",
		ui.Muted.Render("1-3, or ↑/↓ and enter"),
	}
	v := tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, parts...)))
	v.AltScreen = true
	return v
}

func (m Model) introView() tea.View {
	compact := m.h > 0 && m.h < 18
	var blank []string
	if !compact {
		blank = []string{""}
	}

	parts := []string{ui.Title.Render("SURVIVOR")}
	parts = append(parts, blank...)
	parts = append(parts, ui.HowTo(howTo...))
	parts = append(parts, blank...)
	parts = append(parts, ui.Muted.Render("press any key"))

	v := tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, parts...)))
	v.AltScreen = true
	return v
}
