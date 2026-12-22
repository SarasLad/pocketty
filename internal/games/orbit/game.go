package orbit

import "math"

const (
	surfaceGravity = 150.0 // dots/s² at a planet's surface
	speedPerPower  = 1.0   // dots/s per point of power
	maxFlight      = 15.0  // seconds before a probe is lost
	substeps       = 8
)

type Vec struct{ X, Y float64 }

type Body struct {
	Pos Vec
	R   float64
}

type State int

const (
	Aiming State = iota
	Flying
	Hit
	Cleared // all levels done
)

// level positions are fractions of the board; radii are fractions of its height.
type level struct {
	start, target Vec
	planets       []Body
	par           int
}

var levels = []level{
	{Vec{.08, .50}, Vec{.90, .50}, []Body{{Vec{.50, .72}, .10}}, 2},
	{Vec{.08, .50}, Vec{.90, .50}, []Body{{Vec{.50, .50}, .14}}, 3},
	{Vec{.08, .80}, Vec{.90, .20}, []Body{{Vec{.35, .45}, .11}, {Vec{.68, .60}, .11}}, 3},
	{Vec{.08, .20}, Vec{.88, .80}, []Body{{Vec{.40, .35}, .13}, {Vec{.62, .75}, .13}}, 4},
	{Vec{.08, .50}, Vec{.92, .50}, []Body{{Vec{.35, .50}, .10}, {Vec{.62, .25}, .11}, {Vec{.62, .75}, .11}}, 5},
}

type Game struct {
	W, H    float64 // board size in braille dots
	Level   int
	Angle   float64 // degrees, 0 is right, positive is up
	Power   float64 // 10..100
	Shots   int     // shots on this level
	State   State
	Start   Vec
	Target  Body
	Planets []Body
	Probe   Vec
	Trail   []Vec
	Last    []Vec // previous shot's trail

	vel  Vec
	time float64
}

// NewGame takes the board size in terminal cells.
func NewGame(cols, rows int) *Game {
	g := &Game{W: float64(cols * 2), H: float64(rows * 4)}
	g.load(0)
	return g
}

// Par is the target number of shots for the current level.
func (g *Game) Par() int { return levels[g.Level].par }

func (g *Game) load(n int) {
	l := levels[n]
	at := func(v Vec) Vec { return Vec{v.X * g.W, v.Y * g.H} }
	g.Level, g.Shots, g.State = n, 0, Aiming
	g.Angle, g.Power = 0, 50
	g.Start = at(l.start)
	g.Target = Body{at(l.target), .07 * g.H}
	g.Planets = nil
	for _, p := range l.planets {
		g.Planets = append(g.Planets, Body{at(p.Pos), p.R * g.H})
	}
	g.Probe, g.Trail, g.Last = g.Start, nil, nil
}

// Aim changes angle and power while the probe is waiting.
func (g *Game) Aim(dAngle, dPower float64) {
	if g.State != Aiming {
		return
	}
	g.Angle = math.Max(-90, math.Min(90, g.Angle+dAngle))
	g.Power = math.Max(10, math.Min(100, g.Power+dPower))
}

func (g *Game) Launch() {
	if g.State != Aiming {
		return
	}
	rad := g.Angle * math.Pi / 180
	s := g.Power * speedPerPower
	g.vel = Vec{s * math.Cos(rad), -s * math.Sin(rad)}
	g.Probe, g.Trail, g.time = g.Start, nil, 0
	g.Shots++
	g.State = Flying
}

// Next moves on after a hit.
func (g *Game) Next() {
	if g.State != Hit {
		return
	}
	if g.Level == len(levels)-1 {
		g.State = Cleared
		return
	}
	g.load(g.Level + 1)
}

// Step advances the flight by dt seconds.
func (g *Game) Step(dt float64) {
	h := dt / substeps
	for i := 0; i < substeps && g.State == Flying; i++ {
		for _, p := range g.Planets {
			dx, dy := p.Pos.X-g.Probe.X, p.Pos.Y-g.Probe.Y
			d := math.Hypot(dx, dy)
			if d <= p.R {
				g.miss()
				return
			}
			a := surfaceGravity * p.R * p.R / (d * d)
			g.vel.X += a * dx / d * h
			g.vel.Y += a * dy / d * h
		}
		g.Probe.X += g.vel.X * h
		g.Probe.Y += g.vel.Y * h
		g.time += h

		if math.Hypot(g.Target.Pos.X-g.Probe.X, g.Target.Pos.Y-g.Probe.Y) <= g.Target.R {
			g.State = Hit
		} else if g.time > maxFlight ||
			g.Probe.X < -g.W/2 || g.Probe.X > g.W*1.5 ||
			g.Probe.Y < -g.H/2 || g.Probe.Y > g.H*1.5 {
			g.miss()
		}
	}
	g.Trail = append(g.Trail, g.Probe)
}

func (g *Game) miss() {
	g.Last, g.Trail = g.Trail, nil
	g.Probe = g.Start
	g.State = Aiming
}
