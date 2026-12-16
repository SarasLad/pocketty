package apex

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/game"
)

const (
	fps     = 30
	maxCols = 160
	maxRows = 50
)

type tickMsg struct {
	gen int
	at  time.Time
}

type screen int

const (
	screenHowTo screen = iota
	screenRace
)

// Model is the Bubble Tea model for Apex.
type Model struct {
	w, h   int
	race   *Race
	scr    screen
	gen    int // bumped on pause/restart so stale ticks are ignored
	last   time.Time
	canvas *Canvas
	quad   bool
}

func New() *Model {
	return &Model{w: 80, h: 24, race: NewRace(), scr: screenHowTo, quad: true}
}

// back returns to the pocketty menu.
func back() tea.Cmd {
	return func() tea.Msg { return game.BackMsg{} }
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) tick() tea.Cmd {
	gen := m.gen
	return tea.Tick(time.Second/fps, func(t time.Time) tea.Msg { return tickMsg{gen: gen, at: t} })
}

func (m *Model) startRunning() tea.Cmd {
	m.scr = screenRace
	m.gen++
	m.last = time.Time{}
	return m.tick()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tickMsg:
		if msg.gen != m.gen || m.scr != screenRace {
			return m, nil
		}
		dt := 1.0 / fps
		if !m.last.IsZero() {
			dt = msg.at.Sub(m.last).Seconds()
		}
		m.last = msg.at
		if dt < 0.001 {
			dt = 0.001
		}
		if dt > 0.1 {
			dt = 0.1
		}
		m.race.Step(dt)
		if m.race.Phase == PhaseDone {
			return m, nil
		}
		return m, m.tick()
	case tea.KeyPressMsg:
		return m.onKey(msg.String())
	case tea.MouseClickMsg:
		mo := tea.Mouse(msg)
		if mo.Button != tea.MouseLeft {
			return m, nil
		}
		return m.onTap(mo.X, mo.Y)
	}
	return m, nil
}

func (m *Model) onKey(k string) (tea.Model, tea.Cmd) {
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	if k == "q" || k == "esc" {
		return m, back()
	}
	if m.scr == screenHowTo {
		return m, m.startRunning()
	}
	if m.race.Phase == PhaseDone {
		if k == "enter" || k == "r" {
			m.race = NewRace()
			return m, m.startRunning()
		}
		return m, nil
	}
	switch k {
	case "?":
		m.scr = screenHowTo
		m.gen++ // pause: outstanding ticks are now stale
	case "left", "a", "h":
		m.race.Car.Left()
	case "right", "d", "l":
		m.race.Car.Right()
	case "down", "s", "j", " ", "space":
		m.race.Car.Brake()
	case "up", "w", "k", "b":
		m.race.Boost()
	case "v":
		m.quad = !m.quad
	}
	return m, nil
}

// onTap maps phone taps: the top third boosts; below that the left side
// steers left, the right side steers right and the middle fifth brakes.
func (m *Model) onTap(x, y int) (tea.Model, tea.Cmd) {
	switch {
	case m.scr == screenHowTo:
		return m, m.startRunning()
	case m.race.Phase == PhaseDone:
		m.race = NewRace()
		return m, m.startRunning()
	case y < m.h/3:
		m.race.Boost()
	case x < m.w*2/5:
		m.race.Car.Left()
	case x >= m.w*3/5:
		m.race.Car.Right()
	default:
		m.race.Car.Brake()
	}
	return m, nil
}

func (m *Model) View() tea.View {
	var s string
	switch {
	case m.scr == screenHowTo:
		s = m.howTo()
	case m.race.Phase == PhaseDone:
		s = m.results()
	default:
		s = m.raceView()
	}
	v := tea.NewView(s)
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m *Model) raceView() string {
	hudRows := 1
	if m.h >= 20 {
		hudRows = 2
	}
	xs := 1
	if m.quad {
		xs = 2
	}
	cw := max(8, min(m.w, maxCols)) * xs
	ch := max(8, min((m.h-hudRows)*2, maxRows*2))
	if m.canvas == nil || m.canvas.W != cw || m.canvas.H != ch {
		m.canvas = NewCanvas(cw, ch)
	}
	m.canvas.XS = xs
	m.race.Draw(m.canvas)
	pic := m.canvas.ANSI()
	if m.quad {
		pic = m.canvas.ANSIQuad()
	}
	lines := []string{strings.TrimRight(pic, "\n")}
	lines = append(lines, m.hud(hudRows)...)
	return strings.Join(lines, "\n")
}

// hud returns the text lines under the picture (1 line on small screens).
func (m *Model) hud(rows int) []string {
	r := m.race
	total := len(r.Rivals) + 1
	status := ""
	switch {
	case r.Phase == PhaseGrid:
		status = "get ready"
	case r.MsgT > 0:
		status = r.Msg
	case r.Car.Boosting():
		status = "BOOST"
	case r.Car.Draft:
		status = "DRAFT"
	case r.Clock < 1:
		status = "GO!"
	}
	fill := int(r.Car.Charge*5 + 0.5)
	bar := strings.Repeat("#", fill) + strings.Repeat("-", 5-fill)
	line1 := fmt.Sprintf("P%d/%d L%d/%d %3dkm/h [%s] %s", r.Position(), total, r.Lap(), RaceLaps, r.Car.KMH(), bar, status)
	if rows == 1 {
		return []string{line1}
	}
	line2 := fmt.Sprintf("TIME %s  LAST %s  BEST %s", fmtTime(r.Time), fmtTime(r.Car.LastLap), fmtTime(r.Car.BestLap))
	return []string{line1, line2}
}

func fmtTime(s float64) string {
	if s <= 0 {
		return "--"
	}
	m := int(s) / 60
	return fmt.Sprintf("%d:%04.1f", m, s-float64(m*60))
}

func (m *Model) howTo() string {
	return center([]string{
		"APEX  -  3 laps vs 5 rivals",
		"Throttle is automatic.",
		"",
		"<-/-> a/d h/l   steer",
		"press again to centre the wheel",
		"down s space    brake (tap)",
		"up w b   BOOST (charge by drafting)",
		"tap: sides steer, middle brakes,",
		"top third boosts",
		"hit trees/signs = crash!",
		"?  this screen     q  menu",
		"",
		"press any key to start",
	}, m.w, m.h)
}

func (m *Model) results() string {
	r := m.race
	lines := []string{
		"CHEQUERED FLAG",
		"",
		fmt.Sprintf("Finished P%d of %d  -  %s", r.Place, len(r.Classification), fmtTime(r.FinishTime)),
		fmt.Sprintf("Best lap %s", fmtTime(r.Car.BestLap)),
	}
	if m.h >= 14 {
		lines = append(lines, "")
		for i, e := range r.Classification {
			who := e.Code
			if e.Player {
				who += "  <"
			}
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, who))
		}
	}
	lines = append(lines, "", "enter: race again   q: menu")
	return center(lines, m.w, m.h)
}

// center pads plain-text lines into the middle of a w x h screen.
func center(lines []string, w, h int) string {
	var b strings.Builder
	top := (h - len(lines)) / 2
	if top < 0 {
		top = 0
	}
	b.WriteString(strings.Repeat("\n", top))
	for i, l := range lines {
		pad := (w - len([]rune(l))) / 2
		if pad < 0 {
			pad = 0
		}
		b.WriteString(strings.Repeat(" ", pad) + l)
		if i < len(lines)-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}
