package apex

import "math"

const (
	SegLen    = 200.0 // world length of one road segment
	RoadWidth = 700.0 // half-width of the road in world units
	RumbleLen = 3     // segments per kerb stripe
)

// Markers painted across the road surface.
const (
	MarkNone   = 0
	MarkSector = 1 // sector split line
	MarkStart  = 2 // start/finish chequer
)

// Segment is one slice of road. Y1/Y2 are the heights at its near/far edge.
type Segment struct {
	Index  int
	Z1, Z2 float64
	Y1, Y2 float64
	Curve  float64
	Band   int // alternates every RumbleLen segments
	Sector int // 0-based sector number
	Marker int
	Props  []Prop
}

// Roadside objects. X is across the road (+1 = right kerb).
const (
	PropTree = iota
	PropSign // corner board on the outside of a bend
	PropStand
)

type Prop struct {
	Kind  int
	X     float64
	Solid bool    // hitting it is a crash
	Hit   float64 // half-width of the hit zone, in road widths
}

type Track struct {
	Name    string
	Segs    []Segment
	Length  float64
	Sectors int
}

func (t *Track) SegmentAt(z float64) *Segment {
	i := int(wrap(z, t.Length)/SegLen) % len(t.Segs)
	return &t.Segs[i]
}

// Curve strengths and hill heights (in segment lengths) for the builder.
const (
	curveEasy, curveMed, curveHard = 2.0, 4.0, 6.0
	hillLow, hillMed, hillHigh     = 8.0, 16.0, 26.0
)

type builder struct{ segs []Segment }

func (b *builder) lastY() float64 {
	if len(b.segs) == 0 {
		return 0
	}
	return b.segs[len(b.segs)-1].Y2
}

func (b *builder) seg(curve, y float64) {
	n := len(b.segs)
	b.segs = append(b.segs, Segment{
		Index: n, Z1: float64(n) * SegLen, Z2: float64(n+1) * SegLen,
		Y1: b.lastY(), Y2: y, Curve: curve, Band: (n / RumbleLen) % 2,
	})
}

func easeIn(a, b, p float64) float64    { return a + (b-a)*p*p }
func easeInOut(a, b, p float64) float64 { return a + (b-a)*(-math.Cos(p*math.Pi)/2+0.5) }

// road adds enter+hold+leave segments: curve eases in, holds, eases out,
// while the height moves by hills*SegLen across the whole piece.
func (b *builder) road(enter, hold, leave int, curve, hills float64) {
	startY := b.lastY()
	endY := startY + hills*SegLen
	total := float64(enter + hold + leave)
	for n := 0; n < enter; n++ {
		b.seg(easeIn(0, curve, float64(n)/float64(enter)), easeInOut(startY, endY, float64(n)/total))
	}
	for n := 0; n < hold; n++ {
		b.seg(curve, easeInOut(startY, endY, float64(enter+n)/total))
	}
	for n := 0; n < leave; n++ {
		b.seg(easeInOut(curve, 0, float64(n)/float64(leave)), easeInOut(startY, endY, float64(enter+hold+n)/total))
	}
}

func (b *builder) straight(n int, hills float64) { b.road(0, n, 0, 0, hills) }

// NewCalderRing builds the original circuit used by Apex: a long start
// straight, a tight chequered first corner, a climbing esses section,
// a downhill sweeper and a flat-out run back to the line.
func NewCalderRing() *Track {
	b := &builder{}

	// Sector 1: start straight, T1 right-hander, kink, chicane
	b.straight(50, 0)
	b.road(14, 18, 14, curveHard, 0) // T1
	b.straight(14, 0)
	b.road(10, 8, 10, -curveMed, hillLow) // T2 climbing left
	b.road(6, 4, 6, curveHard, 0)         // chicane in
	b.road(6, 4, 6, -curveHard, 0)        // chicane out

	// Sector 2: the climb and the esses
	b.straight(24, hillMed)
	b.road(12, 14, 12, curveMed, 0)
	b.road(8, 6, 8, -curveMed, hillLow)
	b.road(8, 6, 8, curveMed, -hillLow)
	b.road(10, 12, 10, curveEasy, -hillMed) // crest and fall away
	b.straight(16, -hillLow)

	// Sector 3: downhill sweeper, hairpin, long run home
	b.road(18, 30, 18, -curveMed, -hillLow)
	b.straight(14, 0)
	b.road(10, 16, 10, curveHard, 0) // hairpin
	b.road(14, 10, 14, -curveEasy, hillLow)
	b.straight(30, 0)

	// Close the loop: end at the same height we started (0).
	if y := b.lastY(); y != 0 {
		b.straight(40, -y/SegLen)
	} else {
		b.straight(40, 0)
	}

	b.segs[len(b.segs)-1].Y2 = 0 // snap away float error so the lap closes exactly

	t := &Track{Name: "Calder Ring", Segs: b.segs, Sectors: 3}
	n := len(t.Segs)
	t.Length = float64(n) * SegLen
	for i := range t.Segs {
		s := &t.Segs[i]
		s.Sector = i * t.Sectors / n
		if i > 0 && s.Sector != t.Segs[i-1].Sector {
			s.Marker = MarkSector
		}
	}
	t.Segs[0].Marker, t.Segs[1].Marker = MarkStart, MarkStart
	addScenery(t)
	return t
}

// addScenery lines the circuit with trees, corner boards and grandstands.
// Boards stand on the outside of every bend, so they also show which way
// the road is about to turn.
func addScenery(t *Track) {
	for i := range t.Segs {
		s := &t.Segs[i]
		if i%3 == 0 {
			side := 1.0
			if (i/3)%2 == 0 {
				side = -1
			}
			x := side * (1.65 + float64((i*7)%5)*0.22)
			s.Props = append(s.Props, Prop{Kind: PropTree, X: x, Solid: true, Hit: 0.22})
		}
		if math.Abs(s.Curve) >= 2.5 && i%3 == 1 {
			out := 1.0 // positive curve bends right, so its outside is the left
			if s.Curve > 0 {
				out = -1
			}
			s.Props = append(s.Props, Prop{Kind: PropSign, X: out * 1.45, Solid: true, Hit: 0.18})
		}
		if i < 40 && i%8 == 0 {
			s.Props = append(s.Props, Prop{Kind: PropStand, X: -2.3}, Prop{Kind: PropStand, X: 2.3})
		}
	}
}
