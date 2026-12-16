package apex

import (
	"math"
	"sort"
)

const (
	RaceLaps = 3

	gridSpacing = SegLen * 1.6
	lightsOn0   = 0.6 // first light
	lightsStep  = 0.8 // each further light
	lightsHold  = 1.0 // all five lit, then lights out
)

// How much rivals slow per unit of corner curvature (1 = slow a lot).
const rivalCornerK = 0.05

// Where the player's own car sits ahead of the camera.
var playerZ = camHeight * camDepth

type Phase int

const (
	PhaseGrid Phase = iota
	PhaseRacing
	PhaseDone
)

// Rival is a computer-controlled car. Rivals drive on a fixed lane at a pace
// (fraction of top speed) and slow for corners; they hold no racing line.
type Rival struct {
	Code string
	Body Color

	Pace  float64
	Lane  float64
	Dist  float64
	X     float64
	Speed float64
}

type ClassEntry struct {
	Code   string
	Player bool
}

type Race struct {
	Track  *Track
	R      *Renderer
	Car    *Car
	Rivals []*Rival

	Phase Phase
	Clock float64 // seconds in the current phase
	Time  float64 // race time since lights out
	Lit   int

	Msg  string // short event text for the HUD (PASS!, CRASH!, ...)
	MsgT float64

	lastPos int

	Place          int // final position (set when Phase == PhaseDone)
	FinishTime     float64
	Classification []ClassEntry
}

func NewRace() *Race {
	t := NewCalderRing()
	r := &Race{Track: t, R: NewRenderer(t, 50), Car: NewCar(t)}

	type spec struct {
		code string
		body Color
		pace float64
	}
	specs := []spec{
		{"VAN", Color{46, 110, 230}, 1.00},
		{"KES", Color{240, 140, 30}, 0.97},
		{"MOR", Color{40, 170, 90}, 0.94},
		{"QUA", Color{150, 80, 210}, 0.91},
		{"SOL", Color{30, 190, 190}, 0.88},
	}
	const playerSlot = 4 // fifth on the grid; rivals fill the other slots
	slot := 0
	place := func(k int) (dist, x float64) {
		x = -0.4
		if k%2 == 1 {
			x = 0.4
		}
		return -gridSpacing * float64(k+1), x
	}
	for _, sp := range specs {
		if slot == playerSlot {
			slot++
		}
		d, x := place(slot)
		r.Rivals = append(r.Rivals, &Rival{Code: sp.code, Body: sp.body, Pace: sp.pace, Lane: x, Dist: d, X: x})
		slot++
	}
	d, x := place(playerSlot)
	r.Car.Dist, r.Car.X = d, x
	r.Car.Z = wrap(d, t.Length)
	r.lastPos = r.Position()
	return r
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// wrapSigned maps a distance difference onto (-L/2, L/2].
func wrapSigned(d, length float64) float64 {
	d = math.Mod(d+length/2, length)
	if d < 0 {
		d += length
	}
	return d - length/2
}

// Position is the player's current place (1 = leading).
func (r *Race) Position() int {
	p := 1
	for _, rv := range r.Rivals {
		if rv.Dist > r.Car.Dist {
			p++
		}
	}
	return p
}

func (r *Race) Lap() int {
	l := r.Car.Laps + 1
	if l > RaceLaps {
		l = RaceLaps
	}
	return l
}

func (r *Race) Step(dt float64) {
	switch r.Phase {
	case PhaseGrid:
		r.Clock += dt
		r.Lit = int(math.Floor((r.Clock-lightsOn0)/lightsStep)) + 1
		if r.Lit < 0 {
			r.Lit = 0
		}
		if r.Lit > 5 {
			r.Lit = 5
		}
		if r.Clock >= lightsOn0+5*lightsStep+lightsHold {
			r.Phase, r.Clock, r.Lit = PhaseRacing, 0, 0
		}
	case PhaseRacing:
		r.Clock += dt
		r.Time += dt
		r.Car.Draft = r.drafting()
		r.Car.Step(dt)
		for _, rv := range r.Rivals {
			r.stepRival(rv, dt)
		}
		r.collide(dt)
		r.hitScenery()
		r.updateMsgs(dt)
		if r.Car.Dist >= float64(RaceLaps)*r.Track.Length {
			r.finish()
		}
	}
}

func (r *Race) say(m string) { r.Msg, r.MsgT = m, 1.2 }

// Boost fires the overtake boost.
func (r *Race) Boost() {
	if r.Phase == PhaseRacing && r.Car.Boost() {
		r.say("BOOST!")
	}
}

// drafting is true while you are tucked in right behind a rival.
func (r *Race) drafting() bool {
	for _, rv := range r.Rivals {
		d := wrapSigned(rv.Dist-r.Car.Dist, r.Track.Length)
		if d > SegLen*1.2 && d < SegLen*9 && math.Abs(rv.X-r.Car.X) < 0.45 {
			return true
		}
	}
	return false
}

// hitScenery crashes the car if it is on top of a solid roadside object.
func (r *Race) hitScenery() {
	seg := r.Track.SegmentAt(r.Car.Z + playerZ)
	for _, p := range seg.Props {
		if p.Solid && math.Abs(r.Car.X-p.X) < p.Hit && r.Car.crashT <= 0 {
			r.Car.Crash()
			r.say("CRASH!")
		}
	}
}

func (r *Race) updateMsgs(dt float64) {
	r.MsgT -= dt
	pos := r.Position()
	switch {
	case pos < r.lastPos:
		r.say("PASS!")
	case pos > r.lastPos:
		r.say("LOST P")
	}
	r.lastPos = pos
}

func (r *Race) stepRival(rv *Rival, dt float64) {
	t := r.Track
	here := t.SegmentAt(rv.Dist)
	ahead := t.SegmentAt(rv.Dist + SegLen*12)
	corner := math.Max(math.Abs(here.Curve), math.Abs(ahead.Curve))
	limit := 1 - rivalCornerK*corner

	// Gentle rubber band: rivals ease off if the player trails, push if the
	// player leads, so the race stays close without teleporting anyone.
	gap := r.Car.Dist - rv.Dist
	pace := rv.Pace + clamp(gap/(r.Track.Length*0.6)*0.1, -0.05, 0.07)

	target := maxSpeed * math.Min(1, math.Min(pace, limit))
	if rv.Speed < target {
		rv.Speed = math.Min(target, rv.Speed+accel*0.9*dt)
	} else {
		rv.Speed = math.Max(target, rv.Speed-brakeDecel*dt)
	}
	rv.X += clamp(rv.Lane-rv.X, -0.6*dt, 0.6*dt)
	rv.Dist += rv.Speed * dt
}

// collide: touching a rival from behind costs you speed and nudges you
// sideways; a rival that is behind you just lifts off.
func (r *Race) collide(dt float64) {
	for _, rv := range r.Rivals {
		d := wrapSigned(rv.Dist-r.Car.Dist, r.Track.Length)
		dx := rv.X - r.Car.X
		if math.Abs(d) < SegLen*0.9 && math.Abs(dx) < 0.28 {
			if d > 0 {
				r.Car.Speed = math.Min(r.Car.Speed, rv.Speed*0.92)
			} else {
				rv.Speed = math.Min(rv.Speed, r.Car.Speed*0.92)
			}
			side := 1.0
			if dx > 0 {
				side = -1
			}
			r.Car.X += side * 0.8 * dt
		}
	}
}

func (r *Race) finish() {
	r.Phase = PhaseDone
	r.FinishTime = r.Time
	type entry struct {
		e ClassEntry
		d float64
	}
	es := []entry{{ClassEntry{Code: "YOU", Player: true}, r.Car.Dist}}
	for _, rv := range r.Rivals {
		es = append(es, entry{ClassEntry{Code: rv.Code}, rv.Dist})
	}
	sort.SliceStable(es, func(i, j int) bool { return es[i].d > es[j].d })
	r.Classification = r.Classification[:0]
	for i, e := range es {
		r.Classification = append(r.Classification, e.e)
		if e.e.Player {
			r.Place = i + 1
		}
	}
}

// Draw renders the whole scene: road, speed lines, scenery and rivals (far
// to near), your car, lights.
func (r *Race) Draw(c *Canvas) {
	r.R.Render(c, r.Car.Camera())
	inten := clamp((r.Car.Speed/maxSpeed-0.7)/0.3, 0, 1)
	if r.Car.Draft {
		inten = math.Max(inten, 0.6)
	}
	if r.Car.Boosting() {
		inten = 1
	}
	if inten > 0 {
		drawSpeedLines(c, r.Car.Dist, inten)
	}
	r.drawWorld(c)
	DrawCar(c, r.Car.Steer, r.Car.Boosting(), r.Car.Dist)
	if r.Phase == PhaseGrid {
		drawLights(c, r.Lit)
	}
}

func (r *Race) drawWorld(c *Canvas) {
	type item struct {
		key  float64
		draw func()
	}
	var items []item
	W := float64(c.W)
	kp := camDepth / playerZ
	uf := spriteUnit(c)

	for n := 1; n < r.R.DrawDist-1; n++ {
		pr := r.R.Proj[n]
		if pr.Seg == nil || pr.Scale > kp*4 {
			continue
		}
		fog := fogAt(n, r.R.DrawDist)
		for _, p := range pr.Seg.Props {
			p := p
			items = append(items, item{float64(n), func() {
				drawProp(c, p.Kind, pr.SX+pr.Scale*p.X*RoadWidth*W/2, pr.SY, pr.Scale, fog, pr.ClipY)
			}})
		}
	}

	base := r.Track.SegmentAt(r.Car.Z)
	for _, rv := range r.Rivals {
		rv := rv
		rel := wrapSigned(rv.Dist-r.Car.Dist, r.Track.Length) + playerZ
		if rel <= SegLen || rel >= float64(r.R.DrawDist-2)*SegLen {
			continue
		}
		off := (wrap(r.Car.Z, r.Track.Length) - base.Z1) + rel
		n := int(off / SegLen)
		pct := off/SegLen - float64(n)
		if n < 1 || n+1 >= len(r.R.Proj) {
			continue
		}
		a, b := r.R.Proj[n], r.R.Proj[n+1]
		k := lerpF(a.Scale, b.Scale, pct)
		sy := lerpF(a.SY, b.SY, pct)
		sx := lerpF(a.SX, b.SX, pct) + k*rv.X*RoadWidth*W/2
		fog := fogAt(n, r.R.DrawDist)
		items = append(items, item{float64(n) + pct, func() {
			drawSprite(c, sx, sy, uf*k/kp, 0, rv.Body.Mix(Haze, fog), carLight.Mix(Haze, fog), 0, a.ClipY)
		}})
	}

	sort.SliceStable(items, func(i, j int) bool { return items[i].key > items[j].key })
	for _, it := range items {
		it.draw()
	}
}
