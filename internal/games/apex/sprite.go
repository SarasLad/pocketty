package apex

import "math"

var (
	carBody  = Color{214, 30, 40}
	carDark  = Color{26, 26, 30}
	carHelm  = Color{250, 214, 40}
	carLight = Color{240, 240, 244}
)

// spriteUnit is the size in pixels of one sprite "unit" for the player's car
// (the sprite is 9 units wide). It grows with canvas width.
func spriteUnit(c *Canvas) float64 {
	u := c.W / 40
	if u < 1 {
		u = 1
	}
	return float64(u)
}

// drawSprite paints a rear-view car. cx is the centre column, by the bottom
// edge (exclusive), f the pixel size of one unit. Rows at or below clip are
// not drawn (they are hidden behind nearer road). Tiny sprites collapse to a
// single pixel so distant cars still show as a dot.
func drawSprite(c *Canvas, cx, by, f float64, steer int, body, helmet Color, flame int, clip int) {
	if f < 0.45 {
		y := int(math.Round(by)) - 1
		if y < clip {
			c.Set(int(math.Round(cx)), y, body)
		}
		return
	}
	fy := f / float64(c.XS)
	rect := func(x0, y0, x1, y1 int, col Color) { // unit coords, centre-relative, y up
		px0 := int(math.Round(cx + float64(x0)*f))
		px1 := int(math.Round(cx + float64(x1)*f))
		py0 := int(math.Round(by - float64(y1)*fy))
		py1 := int(math.Round(by - float64(y0)*fy))
		if px1 <= px0 {
			px1 = px0 + 1
		}
		if py1 <= py0 {
			py0 = py1 - 1
		}
		for y := py0; y < py1 && y < clip; y++ {
			c.HLine(px0, px1-1, y, col)
		}
	}
	rect(-4, 0, -2, 3, carDark) // left rear tyre
	rect(2, 0, 4, 3, carDark)   // right rear tyre
	rect(-2, 0, 2, 1, carDark)  // diffuser
	rect(-2, 1, 2, 3, body)     // body
	rect(-1, 3, 1, 4, body)     // engine cover
	if flame > 0 {
		fc := Color{255, 150, 30}
		if flame == 2 {
			fc = Color{255, 232, 90}
		}
		rect(-2, 3, -1, 5, fc)
		rect(1, 3, 2, 5, fc)
	}
	rect(-1+steer, 3, 1+steer, 4, helmet)    // helmet leans into the turn
	rect(-3+steer, 4, 3+steer, 5, body)      // rear wing
	rect(-3+steer, 5, -2+steer, 6, carLight) // wing end plates
	rect(2+steer, 5, 3+steer, 6, carLight)
}

// DrawCar paints the player's car bottom-centre of the canvas.
func DrawCar(c *Canvas, steer int, boost bool, phase float64) {
	flame := 0
	if boost {
		flame = 1 + int(phase/120)%2
	}
	drawSprite(c, float64(c.W/2), float64(c.H), spriteUnit(c), steer, carBody, carHelm, flame, c.H)
}

// drawLights paints the five start lights across the top; lit of them are on.
func drawLights(c *Canvas, lit int) {
	lw := c.W / 20
	if lw < 2 {
		lw = 2
	}
	gap := 1
	if lw >= 4 {
		gap = 2
	}
	gx := gap * c.XS
	lh := max(2, lw/c.XS)
	total := 5*lw + 6*gx
	x0 := c.W/2 - total/2
	y0 := 1
	housing := Color{18, 18, 22}
	for y := y0; y < y0+lh+2*gap; y++ {
		c.HLine(x0, x0+total-1, y, housing)
	}
	for i := 0; i < 5; i++ {
		col := Color{70, 12, 12}
		if i < lit {
			col = Color{255, 36, 36}
		}
		lx := x0 + gx + i*(lw+gx)
		for y := y0 + gap; y < y0+gap+lh; y++ {
			c.HLine(lx, lx+lw-1, y, col)
		}
	}
}

// drawProp paints one roadside object whose base sits at (sx, sy) and whose
// size comes from the projection scale k (world size x k = pixels).
func drawProp(c *Canvas, kind int, sx, sy, k, fog float64, clip int) {
	W, H := float64(c.W), float64(c.H)
	wpx := func(w float64) float64 { return k * w * W / 2 }
	hpx := func(h float64) float64 { return k * h * H / 2 }
	box := func(xc, base, w, h float64, col Color) {
		x0 := int(math.Round(xc - w/2))
		x1 := int(math.Round(xc + w/2))
		top := int(math.Round(base - h))
		bot := int(math.Round(base))
		if x1 <= x0 {
			x1 = x0 + 1
		}
		if bot <= top {
			top = bot - 1
		}
		col = col.Mix(Haze, fog)
		for y := top; y < bot && y < clip; y++ {
			c.HLine(x0, x1-1, y, col)
		}
	}
	switch kind {
	case PropTree:
		box(sx, sy, wpx(110), hpx(380), Color{92, 62, 38})
		top := sy - hpx(1500)
		bot := sy - hpx(380)
		rows := int(math.Round(bot - top))
		if rows < 1 {
			rows = 1
		}
		for i := 0; i < rows; i++ {
			t := float64(i) / float64(rows) // 0 at the tip, 1 at the base
			hw := wpx(720) / 2 * (0.15 + 0.85*t)
			col := Color{26, 98, 48}
			if i%3 == 0 {
				col = Color{34, 116, 56}
			}
			box(sx, top+float64(i+1), hw*2, 1, col)
		}
	case PropSign:
		box(sx, sy, wpx(50), hpx(330), Color{150, 150, 156})
		bh := hpx(400) / 3
		by := sy - hpx(330)
		box(sx, by, wpx(540), bh, Color{214, 34, 44})
		box(sx, by-bh, wpx(540), bh, Color{240, 240, 244})
		box(sx, by-2*bh, wpx(540), bh, Color{214, 34, 44})
	case PropStand:
		box(sx, sy, wpx(1500), hpx(800), Color{108, 110, 120})
		crowd := []Color{{220, 60, 60}, {240, 200, 60}, {70, 130, 220}, {235, 235, 240}}
		step := wpx(150)
		if step < 1 {
			step = 1
		}
		left := sx - wpx(1500)/2
		for i := 0; left+float64(i)*step < sx+wpx(1500)/2; i++ {
			box(left+float64(i)*step+step/2, sy-hpx(520), step, hpx(280), crowd[i%len(crowd)])
		}
	}
}

// drawSpeedLines streaks light pixels outward from the vanishing point.
// phase should grow with distance driven; intensity is 0..1.
func drawSpeedLines(c *Canvas, phase, intensity float64) {
	n := c.W/6 + 6
	cx, cy := float64(c.W)/2, float64(c.H)/2
	for i := 0; i < n; i++ {
		ang := math.Mod(float64(i)*2.399963, 2*math.Pi) // golden-angle spread
		t := math.Mod(phase*0.0004+float64(i)*0.37, 1)
		if t < 0.35 {
			continue
		}
		dx, dy := math.Cos(ang), math.Sin(ang)
		for s := 0; s < 3; s++ {
			tt := t + float64(s)*0.025
			x := int(cx + dx*tt*float64(c.W)*0.75)
			y := int(cy + dy*tt*float64(c.H)*0.6)
			if x < 0 || y < 0 || x >= c.W || y >= c.H {
				break
			}
			p := &c.Pix[y*c.W+x]
			*p = p.Mix(Color{255, 255, 255}, 0.45*intensity)
		}
	}
}
