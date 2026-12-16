package apex

import (
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

func key(s string) tea.KeyPressMsg { return tea.KeyPressMsg{Text: s} }

func send(m *Model, msg tea.Msg) { m.Update(msg) }

func TestViewFitsSmallScreens(t *testing.T) {
	for _, sz := range [][2]int{{40, 14}, {60, 20}, {100, 30}, {200, 60}} {
		m := New()
		send(m, tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		for _, phase := range []string{"howto", "grid", "racing", "done"} {
			switch phase {
			case "grid":
				send(m, key("x")) // any key starts
			case "racing":
				for i := 0; i < 40*60 && m.race.Phase != PhaseRacing; i++ {
					m.race.Step(1.0 / 60)
				}
			case "done":
				m.race.Car.Dist = float64(RaceLaps) * m.race.Track.Length
				m.race.Step(1.0 / 60)
			}
			out := ansiRe.ReplaceAllString(m.View().Content, "")
			lines := strings.Split(out, "\n")
			if len(lines) > sz[1] {
				t.Errorf("%v %s: %d lines > height", sz, phase, len(lines))
			}
			for _, l := range lines {
				if n := len([]rune(l)); n > sz[0] {
					t.Errorf("%v %s: line of %d cols > width: %q", sz, phase, n, l)
				}
			}
		}
	}
}

func TestStartPauseAndStaleTicks(t *testing.T) {
	m := New()
	if m.scr != screenHowTo {
		t.Fatal("should open on the how-to screen")
	}
	_, cmd := m.Update(key("x"))
	if m.scr != screenRace || cmd == nil {
		t.Fatal("a key should start the race and schedule a tick")
	}
	gen := m.gen
	now := time.Now()
	send(m, tickMsg{gen: gen, at: now})
	send(m, tickMsg{gen: gen, at: now.Add(33 * time.Millisecond)})
	if m.race.Clock <= 0 {
		t.Error("a live tick should advance the race")
	}
	send(m, key("?")) // pause
	clock := m.race.Clock
	send(m, tickMsg{gen: gen, at: now.Add(100 * time.Millisecond)}) // stale
	if m.race.Clock != clock {
		t.Error("stale tick after pause must be ignored")
	}
}

func TestInputMapping(t *testing.T) {
	m := New()
	send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	send(m, key("x"))
	send(m, key("a"))
	if m.race.Car.Steer != -1 {
		t.Errorf("a should steer left, steer=%d", m.race.Car.Steer)
	}
	send(m, key("d"))
	if m.race.Car.Steer != 0 {
		t.Errorf("d should re-centre, steer=%d", m.race.Car.Steer)
	}
	send(m, tea.MouseClickMsg{X: 75, Y: 20, Button: tea.MouseLeft})
	if m.race.Car.Steer != 1 {
		t.Errorf("tap on right side should steer right, steer=%d", m.race.Car.Steer)
	}
	send(m, tea.MouseClickMsg{X: 40, Y: 20, Button: tea.MouseLeft})
	if m.race.Car.brake <= 0 {
		t.Error("tap in the middle should brake")
	}
	m.race.Phase, m.race.Car.Charge = PhaseRacing, 1
	send(m, tea.MouseClickMsg{X: 40, Y: 2, Button: tea.MouseLeft})
	if !m.race.Car.Boosting() {
		t.Error("tap in the top third should boost")
	}
}

func TestRestartAfterFinish(t *testing.T) {
	m := New()
	send(m, key("x"))
	m.race.Phase = PhaseRacing
	m.race.Car.Dist = float64(RaceLaps) * m.race.Track.Length
	m.race.Step(1.0 / 60)
	if m.race.Phase != PhaseDone {
		t.Fatal("should finish")
	}
	send(m, key("r"))
	if m.race.Phase != PhaseGrid || m.race.Car.Dist >= 0 {
		t.Error("r should start a fresh race on the grid")
	}
}
