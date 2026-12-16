package apex

import "math"

// Driving model tuning. Speeds are world units per second; one lap of the
// Calder Ring is roughly Track.Length units.
const (
	maxSpeed    = 5200.0
	accel       = maxSpeed / 4
	brakeDecel  = maxSpeed * 0.9
	offDecel    = maxSpeed / 2
	offLimit    = maxSpeed / 4
	steerRate   = 1.8 // road half-widths per second at full speed
	centrifugal = 0.2 // how hard corners push you wide
	brakePulse  = 0.3 // seconds one brake press keeps the brakes on
	maxKMH      = 320.0
)

// Car is the player's car. The throttle is automatic. Steering is "sticky":
// Steer stays -1, 0 or +1 until you press the other way, because terminals
// only report key presses, never releases.
type Car struct {
	Track *Track

	Dist  float64 // total distance driven (unwrapped)
	Z     float64 // position along the lap
	X     float64 // -1 = left kerb, +1 = right kerb
	Speed float64
	Sky   float64
	Steer int

	Laps    int // completed laps
	LapTime float64
	LastLap float64
	BestLap float64

	Draft  bool    // set by the race while tucked behind a rival
	Charge float64 // boost charge 0..1
	Bob    float64 // camera bounce (world units)

	cap      float64 // current speed ceiling; jumps up with boost/draft, bleeds back down
	boosting bool
	crashT   float64
	brake    float64
}

func NewCar(t *Track) *Car { return &Car{Track: t} }

func (c *Car) Left() {
	if c.Steer > -1 {
		c.Steer--
	}
}
func (c *Car) Right() {
	if c.Steer < 1 {
		c.Steer++
	}
}
func (c *Car) Brake() { c.brake = brakePulse }

func (c *Car) KMH() int { return int(c.Speed / maxSpeed * maxKMH) }

// OffRoad reports whether the car is outside the kerbs.
func (c *Car) OffRoad() bool { return math.Abs(c.X) > 1 }

func (c *Car) Camera() Camera { return Camera{Z: c.Z, X: c.X, Sky: c.Sky, Bob: c.Bob} }

// Boost fires the overtake boost if there is enough charge.
func (c *Car) Boost() bool {
	if c.boosting || c.Charge < 0.15 {
		return false
	}
	c.boosting = true
	return true
}

func (c *Car) Boosting() bool { return c.boosting }

// Crash is a hard hit on scenery: lose most of your speed.
func (c *Car) Crash() {
	if c.crashT > 0 {
		return
	}
	c.Speed *= 0.35
	c.boosting = false
	c.crashT = 0.6
}

func (c *Car) Step(dt float64) {
	seg := c.Track.SegmentAt(c.Z)
	sp := c.Speed / maxSpeed

	top, acc := maxSpeed, accel
	if c.Draft {
		top, acc = top*1.08, acc*1.6
	}
	if c.boosting {
		top, acc = top*1.2, acc*3
	}
	if c.brake > 0 {
		c.Speed -= brakeDecel * dt
		c.brake -= dt
		c.boosting = false
	} else {
		c.Speed += acc * dt
	}
	if c.OffRoad() && c.Speed > offLimit {
		c.Speed -= offDecel * dt
	}
	if top > c.cap {
		c.cap = top
	} else {
		c.cap = math.Max(top, c.cap-accel*0.7*dt) // boost over: ceiling eases back down
	}
	c.Speed = math.Max(0, math.Min(c.cap, c.Speed))

	switch {
	case c.boosting:
		c.Charge -= dt * 0.4
		if c.Charge <= 0 {
			c.Charge, c.boosting = 0, false
		}
	case c.Draft:
		c.Charge += dt * 0.35
	default:
		c.Charge += dt * 0.03
	}
	c.Charge = math.Min(1, c.Charge)
	c.crashT -= dt

	c.X += float64(c.Steer) * steerRate * sp * dt
	c.X -= 2 * dt * sp * sp * seg.Curve * centrifugal
	c.X = math.Max(-2.5, math.Min(2.5, c.X))

	amp := 5 * sp
	if c.OffRoad() {
		amp = 70 * sp
	}
	c.Bob = math.Sin(c.Dist*0.04) * amp

	c.Sky += seg.Curve * sp * dt * 40

	prevLaps := c.Laps
	c.Dist += c.Speed * dt
	c.Z = wrap(c.Dist, c.Track.Length)
	c.LapTime += dt
	if n := int(c.Dist / c.Track.Length); n > prevLaps {
		c.Laps = n
		c.LastLap = c.LapTime
		if c.BestLap == 0 || c.LapTime < c.BestLap {
			c.BestLap = c.LapTime
		}
		c.LapTime = 0
	}
}
