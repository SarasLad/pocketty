package apex

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestCarAcceleratesAndBrakes(t *testing.T) {
	c := NewCar(NewCalderRing())
	for i := 0; i < 60*10; i++ {
		c.Step(1.0 / 60)
		c.X = 0 // keep it on the road; this test is about speed only
	}
	if c.Speed < maxSpeed*0.95 {
		t.Fatalf("should reach near top speed on the start straight area, got %v", c.Speed)
	}
	c.Speed = maxSpeed
	c.Brake()
	for i := 0; i < 30; i++ {
		c.Step(1.0 / 60)
	}
	if c.Speed > maxSpeed*0.85 {
		t.Errorf("brake pulse should shed speed, got %v", c.Speed)
	}
}

func TestStickySteer(t *testing.T) {
	c := NewCar(NewCalderRing())
	c.Left()
	c.Left() // clamps
	if c.Steer != -1 {
		t.Fatalf("steer should clamp at -1, got %d", c.Steer)
	}
	c.Right()
	if c.Steer != 0 {
		t.Fatalf("one right press should centre, got %d", c.Steer)
	}
}

func TestOffRoadSlows(t *testing.T) {
	c := NewCar(NewCalderRing())
	c.Speed, c.X = maxSpeed, 1.8
	for i := 0; i < 60*4; i++ {
		c.Step(1.0 / 60)
		c.X = 1.8 // keep it on the grass
	}
	if c.Speed > offLimit*1.15 {
		t.Errorf("off-road should cap speed near %v, got %v", offLimit, c.Speed)
	}
}

// A simple bot that taps steer to stay near the middle and brakes for hard
// corners must be able to finish laps; otherwise the tuning is unplayable.
// botThink taps steer to stay near the middle and brakes for hard corners.
func botThink(c *Car) {
	ahead := c.Track.SegmentAt(c.Z + SegLen*14)
	now := c.Track.SegmentAt(c.Z)
	switch {
	case c.X > 0.3 && c.Steer > -1:
		c.Left()
	case c.X < -0.3 && c.Steer < 1:
		c.Right()
	case math.Abs(c.X) < 0.1 && c.Steer != 0:
		if c.Steer < 0 {
			c.Right()
		} else {
			c.Left()
		}
	}
	if (math.Abs(ahead.Curve) >= 5 || math.Abs(now.Curve) >= 5) && c.Speed > maxSpeed*0.55 {
		c.Brake()
	}
}

func driveBot(c *Car, seconds float64) (offFrac float64) {
	const dt = 1.0 / 60
	var off, n float64
	tick := 0
	for t := 0.0; t < seconds; t += dt {
		tick++
		if tick%6 == 0 { // the "player" reacts ~10 times a second
			botThink(c)
		}
		c.Step(dt)
		n++
		if c.OffRoad() {
			off++
		}
	}
	return off / n
}

func TestBotCanLap(t *testing.T) {
	c := NewCar(NewCalderRing())
	off := driveBot(c, 150)
	t.Logf("laps=%d best=%.1fs last=%.1fs off-road=%.0f%% length=%.0f", c.Laps, c.BestLap, c.LastLap, off*100, c.Track.Length)
	if c.Laps < 2 {
		t.Fatalf("bot should complete 2+ laps in 150s, did %d", c.Laps)
	}
	if off > 0.25 {
		t.Errorf("bot spent %.0f%% of the time off-road; corners too punishing", off*100)
	}
	if c.BestLap < 20 || c.BestLap > 90 {
		t.Errorf("lap time %.1fs outside sane 20-90s window", c.BestLap)
	}
}

func TestPreviewCar(t *testing.T) {
	dir := os.Getenv("APEX_PREVIEW")
	if dir == "" {
		t.Skip("set APEX_PREVIEW")
	}
	tr := NewCalderRing()
	r := NewRenderer(tr, 40)
	c := NewCar(tr)
	driveBot(c, 6)
	for _, sz := range [][2]int{{40, 28}, {80, 40}} {
		cv := NewCanvas(sz[0], sz[1])
		r.Render(cv, c.Camera())
		DrawCar(cv, c.Steer, false, 0)
		savePNG(t, filepath.Join(dir, "car_"+itoa(sz[0])+".png"), cv, 8)
	}
}
