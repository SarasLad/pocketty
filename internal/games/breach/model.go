package breach

import (
	"fmt"
	"math/rand/v2"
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
	stateOver
)

const tickEvery = 200 * time.Millisecond

// gens hands out a fresh id each time ticking starts, so stale ticks
// from an old puzzle are ignored.
var gens atomic.Int64

type tickMsg struct{ gen int64 }

func tick(gen int64) tea.Cmd {
	return tea.Tick(tickEvery, func(time.Time) tea.Msg { return tickMsg{gen} })
}

type Model struct {
	g        *Game
	state    state
	gen      int64
	deadline time.Time
	limit    time.Duration
	left     time.Duration
	timedOut bool
	cur      int  // index along the active line
	intro    bool // showing the how-to screen
	w, h     int
}

var howTo = []string{
	"Match every target, in order,",
	"side by side in your buffer.",
	"1. First pick: the top row",
	"2. Then that cell's column,",
	"   then its row, and so on",
	"3. Used cells can't be reused",
	"4. Clock starts at first pick",
	"5. Buffer full or time up = fail",
}

func New() Model { return Model{intro: true} }

func (m Model) Init() tea.Cmd { return nil }

// fit picks the grid size, buffer size and time limit for the terminal.
func fit(w, h int) (n, size int, limit time.Duration) {
	if w >= 34 && h >= 24 {
		return 6, 8, 45 * time.Second
	}
	return 5, 7, 35 * time.Second
}

func (m Model) fresh() Model {
	n, size, limit := fit(m.w, m.h)
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	m.g = NewGame(n, size, rng)
	m.state = stateReady
	m.limit, m.left = limit, limit
	m.timedOut = false
	m.cur = 0
	m.gen = gens.Add(1)
	return m
}

func (m Model) score() int {
	s := m.g.Score()
	if m.g.Won {
		s += int(m.left.Seconds()) * 10
	}
	return s
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		// Until the first pick, the puzzle can still adapt to the terminal.
		if m.g == nil || m.state == stateReady {
			m = m.fresh()
		}
		return m, nil

	case tickMsg:
		if msg.gen != m.gen || m.state != statePlaying {
			return m, nil
		}
		m.left = time.Until(m.deadline)
		if m.left <= 0 {
			m.left = 0
			m.state = stateOver
			m.timedOut = true
			m.g.Over = true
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

	switch k {
	case "r":
		return m.fresh(), nil
	case "?":
		if m.state != statePlaying {
			m.intro = true
		}
		return m, nil
	}

	if m.state == stateOver {
		return m, nil
	}

	switch k {
	case "left", "h", "a", "up", "k", "w":
		m.cur = m.g.Move(m.cur, -1)
	case "right", "l", "d", "down", "j", "s":
		m.cur = m.g.Move(m.cur, +1)
	case "space", " ", "enter":
		p := m.g.LineCell(m.cur)
		if !m.g.Pick(p.R, p.C) {
			return m, nil
		}

		var cmd tea.Cmd
		if m.state == stateReady {
			m.state = statePlaying
			m.deadline = time.Now().Add(m.limit)
			m.gen = gens.Add(1)
			cmd = tick(m.gen)
		}
		m.left = max(time.Until(m.deadline), 0)

		if m.g.Over {
			m.state = stateOver
		} else {
			m.cur = m.g.FirstFree()
		}
		return m, cmd
	}
	return m, nil
}

func (m Model) statusLine() string {
	switch {
	case m.state == stateReady:
		return ui.Muted.Render("pick a cell to start · ? help")
	case m.state == stateOver && m.g.Won:
		return ui.Accent.Render("ACCESS GRANTED") + ui.Muted.Render(" · r new")
	case m.state == stateOver && m.timedOut:
		return ui.Accent.Render("TIME OUT") + ui.Muted.Render(" · r new")
	case m.state == stateOver:
		return ui.Accent.Render("BREACH FAILED") + ui.Muted.Render(" · r new")
	case m.g.Vertical():
		return ui.Muted.Render("pick in the highlighted column")
	default:
		return ui.Muted.Render("pick in the highlighted row")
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

	compact := m.h > 0 && m.h < 20
	var blank []string
	if !compact {
		blank = []string{""}
	}

	secs := int((m.left + time.Second - 1) / time.Second)
	header := ui.Title.Render("BREACH") + "  " +
		timeBar(m.left, m.limit) +
		ui.Muted.Render(fmt.Sprintf(" %ds  %d", secs, m.score()))

	var parts []string
	parts = append(parts, header)
	parts = append(parts, blank...)
	parts = append(parts, renderTargets(m.g))
	parts = append(parts, blank...)
	parts = append(parts, renderBuffer(m.g))
	parts = append(parts, blank...)
	parts = append(parts, renderGrid(m.g, m.cur, compact))
	parts = append(parts, blank...)
	parts = append(parts, m.statusLine())
	if !compact {
		parts = append(parts, ui.Muted.Render("arrows move · space picks\n? help · r new · q back"))
	}

	v = tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, parts...)))
	v.AltScreen = true
	return v
}

func (m Model) introView() tea.View {
	compact := m.h > 0 && m.h < 18
	var blank []string
	if !compact {
		blank = []string{""}
	}

	parts := []string{ui.Title.Render("BREACH")}
	parts = append(parts, blank...)
	parts = append(parts, ui.HowTo(howTo...))
	parts = append(parts, blank...)
	parts = append(parts, ui.Muted.Render("press any key"))

	v := tea.NewView(ui.Center(m.w, m.h, lipgloss.JoinVertical(lipgloss.Center, parts...)))
	v.AltScreen = true
	return v
}
