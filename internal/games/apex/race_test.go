package apex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartLightsSequence(t *testing.T) {
	r := NewRace()
	seen := map[int]bool{}
	for i := 0; i < 60*8 && r.Phase == PhaseGrid; i++ {
		r.Step(1.0 / 60)
		seen[r.Lit] = true
	}
	for l := 0; l <= 5; l++ {
		if !seen[l] {
			t.Errorf("never showed %d lights", l)
		}
	}
	if r.Phase != PhaseRacing {
		t.Fatal("lights out should start the race")
	}
	if r.Car.Dist >= 0 || r.Car.Speed != 0 {
		t.Errorf("car must be stationary behind the line until lights out: dist=%v speed=%v", r.Car.Dist, r.Car.Speed)
	}
	if p := r.Position(); p != 5 {
		t.Errorf("player should start fifth, got %d", p)
	}
}

func TestBotRaceFinishesAndRenders(t *testing.T) {
	for _, sz := range [][2]int{{40, 28}, {80, 40}} {
		r := NewRace()
		c := NewCanvas(sz[0], sz[1])
		const dt = 1.0 / 30
		rivalSeen := false
		for i := 0; i < 30*200 && r.Phase != PhaseDone; i++ {
			if i%3 == 0 && r.Phase == PhaseRacing {
				botThink(r.Car)
			}
			r.Step(dt)
			r.Draw(c)
			if !rivalSeen {
				for _, p := range c.Pix {
					for _, rv := range r.Rivals {
						if p == rv.Body {
							rivalSeen = true
						}
					}
				}
			}
		}
		if r.Phase != PhaseDone {
			t.Fatalf("%v: race did not finish in 200s", sz)
		}
		t.Logf("%v: place %d/6, race %.1fs, best lap %.1fs, laps %d", sz, r.Place, r.FinishTime, r.Car.BestLap, r.Car.Laps)
		if len(r.Classification) != 6 || r.Place < 1 || r.Place > 6 {
			t.Errorf("bad classification: place=%d len=%d", r.Place, len(r.Classification))
		}
		if !rivalSeen {
			t.Errorf("%v: no rival sprite was ever drawn", sz)
		}
	}
}

func TestPreviewRace(t *testing.T) {
	dir := os.Getenv("APEX_PREVIEW")
	if dir == "" {
		t.Skip("set APEX_PREVIEW")
	}
	r := NewRace()
	grid := NewCanvas(80, 40)
	for i := 0; i < 30*4; i++ {
		r.Step(1.0 / 30)
	}
	r.Draw(grid)
	savePNG(t, filepath.Join(dir, "race_grid.png"), grid, 6)
	run := NewCanvas(80, 40)
	for i := 0; i < 30*12; i++ {
		if i%3 == 0 && r.Phase == PhaseRacing {
			botThink(r.Car)
		}
		r.Step(1.0 / 30)
	}
	r.Draw(run)
	savePNG(t, filepath.Join(dir, "race_run.png"), run, 6)
}

func TestDraftBoostAndCrash(t *testing.T) {
	r := NewRace()
	r.Phase = PhaseRacing
	// park the car right behind a rival, on its line
	rv := r.Rivals[0]
	r.Car.Dist, r.Car.X = rv.Dist-SegLen*4, rv.X
	r.Car.Charge = 0.2
	if !r.drafting() {
		t.Fatal("should be drafting 4 segments behind a rival")
	}
	r.Car.Draft = true
	c0 := r.Car.Charge
	for i := 0; i < 30; i++ {
		r.Car.Step(1.0 / 60)
	}
	if r.Car.Charge <= c0 {
		t.Error("drafting should charge the boost")
	}

	r.Car.Draft, r.Car.Charge, r.Car.X = false, 1, 0
	r.Car.Speed = maxSpeed
	r.Boost()
	if !r.Car.Boosting() {
		t.Fatal("boost should engage with a full charge")
	}
	for i := 0; i < 60; i++ {
		r.Car.Step(1.0 / 60)
		r.Car.X = 0
	}
	if r.Car.Speed <= maxSpeed*1.05 {
		t.Errorf("boost should push past top speed, got %.0f", r.Car.Speed)
	}
	for i := 0; i < 60*4; i++ {
		r.Car.Step(1.0 / 60)
		r.Car.X = 0
	}
	if r.Car.Boosting() || r.Car.Speed > maxSpeed*1.02 {
		t.Errorf("boost should run out and bleed off: boosting=%v speed=%.0f", r.Car.Boosting(), r.Car.Speed)
	}

	// crash into a tree: park beside the first solid prop
	for i := range r.Track.Segs {
		for _, p := range r.Track.Segs[i].Props {
			if p.Solid {
				r.Car.Dist = r.Track.Segs[i].Z1 - playerZ + 10
				r.Car.Z = wrap(r.Car.Dist, r.Track.Length)
				r.Car.X, r.Car.Speed, r.Car.crashT = p.X, maxSpeed, 0
				r.hitScenery()
				if r.Car.Speed > maxSpeed*0.4 || r.Msg != "CRASH!" {
					t.Errorf("hitting scenery should crash: speed=%.0f msg=%q", r.Car.Speed, r.Msg)
				}
				return
			}
		}
	}
	t.Fatal("track has no solid props")
}

func TestSceneryExists(t *testing.T) {
	tr := NewCalderRing()
	kinds := map[int]int{}
	for _, s := range tr.Segs {
		for _, p := range s.Props {
			kinds[p.Kind]++
		}
	}
	for _, k := range []int{PropTree, PropSign, PropStand} {
		if kinds[k] == 0 {
			t.Errorf("no props of kind %d", k)
		}
	}
}

func TestPreviewCompact(t *testing.T) {
	dir := os.Getenv("APEX_PREVIEW")
	if dir == "" {
		t.Skip("set APEX_PREVIEW")
	}
	r := NewRace()
	c := NewCanvas(40, 26)
	for i := 0; i < 30*30; i++ {
		if i%3 == 0 && r.Phase == PhaseRacing {
			botThink(r.Car)
			if r.Car.Charge > 0.6 && r.Car.Steer == 0 {
				r.Boost()
			}
		}
		r.Step(1.0 / 30)
	}
	r.Draw(c)
	savePNG(t, filepath.Join(dir, "compact_run.png"), c, 12)
}
