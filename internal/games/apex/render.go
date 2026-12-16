package apex

import "math"

const (
	camHeight = 900.0
	fovDeg    = 100.0
)

var camDepth = 1 / math.Tan(fovDeg/2*math.Pi/180)

// Camera sits Z units along the lap and X across the road
// (-1 = left edge, +1 = right edge). Sky scrolls the backdrop.
type Camera struct {
	Z, X, Sky, Bob float64
}

// Palette for the scene. Everything is fogged toward Haze with distance.
var (
	skyTop       = Color{28, 44, 108}
	skyHorizon   = Color{150, 186, 226}
	Haze         = Color{92, 128, 168}
	mountainFar  = Color{86, 112, 156}
	mountainNear = Color{52, 76, 116}

	grassA, grassB     = Color{44, 126, 58}, Color{36, 112, 50}
	roadA, roadB       = Color{92, 94, 102}, Color{84, 86, 94}
	rumbleA, rumbleB   = Color{206, 34, 44}, Color{236, 236, 240}
	laneMark           = Color{226, 226, 230}
	sectorLine         = Color{255, 206, 0}
	chequerA, chequerB = Color{240, 240, 244}, Color{24, 24, 28}
)

// ProjSeg is what the renderer learned about one visible segment, indexed by
// distance from the camera. Cars and scenery use it to place sprites:
// SX/SY/SW is the near edge, ClipY is the lowest row not yet covered by
// nearer road (draw sprites only above it).
type ProjSeg struct {
	Seg               *Segment
	SX, SY, SW, Scale float64
	ClipY             int
	Valid             bool
}

type Renderer struct {
	Track    *Track
	DrawDist int
	Proj     []ProjSeg
}

func NewRenderer(t *Track, drawDist int) *Renderer {
	return &Renderer{Track: t, DrawDist: drawDist, Proj: make([]ProjSeg, drawDist)}
}

type point struct {
	wy, wz        float64
	cz            float64
	sx, sy, sw, k float64
}

func (p *point) project(camX, camY, camZ float64, w, h int) {
	tx := 0 - camX
	ty := p.wy - camY
	p.cz = p.wz - camZ
	if p.cz <= 0 {
		p.cz = 1e-6
	}
	p.k = camDepth / p.cz
	p.sx = float64(w)/2 + p.k*tx*float64(w)/2
	p.sy = float64(h)/2 - p.k*ty*float64(h)/2
	p.sw = p.k * RoadWidth * float64(w) / 2
}

func (r *Renderer) Render(c *Canvas, cam Camera) {
	t := r.Track
	w, h := c.W, c.H
	drawBackdrop(c, cam.Sky)

	pos := wrap(cam.Z, t.Length)
	base := t.SegmentAt(pos)
	basePct := (pos - base.Z1) / SegLen
	camY := camHeight + lerpF(base.Y1, base.Y2, basePct) + cam.Bob

	x := 0.0
	dx := -(base.Curve * basePct)
	maxY := h

	for n := 0; n < r.DrawDist; n++ {
		seg := &t.Segs[(base.Index+n)%len(t.Segs)]
		camZ := pos
		if seg.Index < base.Index {
			camZ -= t.Length // we've wrapped past the end of the lap
		}
		p1 := point{wy: seg.Y1, wz: seg.Z1}
		p2 := point{wy: seg.Y2, wz: seg.Z2}
		p1.project(cam.X*RoadWidth-x, camY, camZ, w, h)
		p2.project(cam.X*RoadWidth-x-dx, camY, camZ, w, h)

		pr := &r.Proj[n]
		*pr = ProjSeg{Seg: seg, SX: p1.sx, SY: p1.sy, SW: p1.sw, Scale: p1.k, ClipY: maxY}

		x += dx
		dx += seg.Curve

		if p1.cz <= camDepth || p2.sy >= p1.sy || p2.sy >= float64(maxY) {
			continue
		}
		pr.Valid = true

		fog := fogAt(n, r.DrawDist)
		yTop := int(math.Round(p2.sy))
		yBot := int(math.Round(p1.sy))
		if yBot > maxY {
			yBot = maxY
		}
		r.drawBand(c, seg, &p1, &p2, yTop, yBot, fog)
		maxY = yBot
	}
}

func (r *Renderer) drawBand(c *Canvas, seg *Segment, p1, p2 *point, yTop, yBot int, fog float64) {
	grass, road, rumble := grassA, roadA, rumbleA
	if seg.Band == 1 {
		grass, road, rumble = grassB, roadB, rumbleB
	}
	grass = grass.Mix(Haze, fog)
	road = road.Mix(Haze, fog)
	rumble = rumble.Mix(Haze, fog)
	lane := laneMark.Mix(Haze, fog)
	marker := sectorLine.Mix(Haze, fog)
	ca, cb := chequerA.Mix(Haze, fog), chequerB.Mix(Haze, fog)

	span := p1.sy - p2.sy
	for y := yTop; y < yBot; y++ {
		if y < 0 {
			continue
		}
		t := (float64(y) + 0.5 - p2.sy) / span
		cx := lerpF(p2.sx, p1.sx, t)
		hw := lerpF(p2.sw, p1.sw, t)

		x0 := int(math.Round(cx - hw))
		x1 := int(math.Round(cx + hw))
		if x1 <= x0 {
			x1 = x0 + 1
		}
		rw := int(math.Round(hw / 6))
		if rw < 1 {
			rw = 1
		}

		c.HLine(0, c.W-1, y, grass)
		c.HLine(x0-rw, x0-1, y, rumble)
		c.HLine(x1, x1+rw-1, y, rumble)

		switch seg.Marker {
		case MarkStart:
			for x := x0; x < x1; x++ {
				if ((x-x0)/(2*c.XS)+y)&1 == 0 {
					c.Set(x, y, ca)
				} else {
					c.Set(x, y, cb)
				}
			}
		case MarkSector:
			c.HLine(x0, x1-1, y, marker)
		default:
			c.HLine(x0, x1-1, y, road)
			if seg.Band == 0 {
				lw := int(math.Round(hw * 0.02))
				if lw < 1 {
					lw = 1
				}
				mid := int(math.Round(cx))
				c.HLine(mid-lw/2, mid-lw/2+lw-1, y, lane)
			}
		}
	}
}

func drawBackdrop(c *Canvas, sky float64) {
	horizon := c.H / 2
	for y := 0; y < horizon; y++ {
		t := float64(y) / float64(horizon)
		c.HLine(0, c.W-1, y, skyTop.Mix(skyHorizon, t*t))
	}
	for y := horizon; y < c.H; y++ {
		c.HLine(0, c.W-1, y, Haze)
	}
	s := float64(c.H) / 28
	layer := func(par, base, amp float64, col Color) {
		for x := 0; x < c.W; x++ {
			fx := float64(x)/float64(c.XS) + sky*par
			hh := (base + amp*(math.Sin(fx*0.11)+0.7*math.Sin(fx*0.27+1.3)+0.5*math.Sin(fx*0.05+4))) * s
			for y := horizon - int(hh+0.5); y < horizon; y++ {
				c.Set(x, y, col)
			}
		}
	}
	layer(0.5, 3.5, 1.4, mountainFar)
	layer(1.0, 2.2, 1.1, mountainNear)
}

// fogAt is how far toward Haze things n segments away are blended. It is
// capped so far road stays readable instead of washing out to white.
func fogAt(n, drawDist int) float64 {
	f := float64(n) / float64(drawDist)
	return 0.6 * (1 - math.Exp(-3.5*f*f))
}
