package apex

import (
	"fmt"
	"math"
	"strings"
)

// Color is a plain RGB pixel.
type Color struct{ R, G, B uint8 }

func lerpF(a, b, t float64) float64 { return a + (b-a)*t }

// Mix blends c toward o by t (0..1).
func (c Color) Mix(o Color, t float64) Color {
	if t <= 0 {
		return c
	}
	if t >= 1 {
		return o
	}
	return Color{
		uint8(lerpF(float64(c.R), float64(o.R), t) + 0.5),
		uint8(lerpF(float64(c.G), float64(o.G), t) + 0.5),
		uint8(lerpF(float64(c.B), float64(o.B), t) + 0.5),
	}
}

// Canvas is a W x H pixel buffer. The renderer only needs Set and HLine,
// so swapping this for internal/gfx later means implementing those two
// calls on top of its canvas (see the note in the README of this package).
type Canvas struct {
	W, H int
	XS   int // pixels per cell across: 1 = half blocks, 2 = quadrants
	Pix  []Color
}

func NewCanvas(w, h int) *Canvas {
	return &Canvas{W: w, H: h, XS: 1, Pix: make([]Color, w*h)}
}

func (c *Canvas) Set(x, y int, col Color) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	c.Pix[y*c.W+x] = col
}

// HLine fills x0..x1 inclusive on row y, clipped to the canvas.
func (c *Canvas) HLine(x0, x1, y int, col Color) {
	if y < 0 || y >= c.H {
		return
	}
	if x0 < 0 {
		x0 = 0
	}
	if x1 >= c.W {
		x1 = c.W - 1
	}
	row := c.Pix[y*c.W : (y+1)*c.W]
	for x := x0; x <= x1; x++ {
		row[x] = col
	}
}

// ANSI renders the canvas as half-block text: two pixels per terminal cell
// (top pixel = foreground of "▀", bottom pixel = background).
func (c *Canvas) ANSI() string {
	var b strings.Builder
	for y := 0; y < c.H; y += 2 {
		for x := 0; x < c.W; x++ {
			t := c.Pix[y*c.W+x]
			bt := t
			if y+1 < c.H {
				bt = c.Pix[(y+1)*c.W+x]
			}
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm▀", t.R, t.G, t.B, bt.R, bt.G, bt.B)
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String()
}

func wrap(z, length float64) float64 {
	z = math.Mod(z, length)
	if z < 0 {
		z += length
	}
	return z
}

var quadGlyphs = [16]string{" ", "▘", "▝", "▀", "▖", "▌", "▞", "▛", "▗", "▚", "▐", "▜", "▄", "▙", "▟", "█"}

func dist(a, b Color) int {
	r, g, bl := int(a.R)-int(b.R), int(a.G)-int(b.G), int(a.B)-int(b.B)
	return r*r + g*g + bl*bl
}

// ANSIQuad renders 2x2 pixels per cell, reduced to two colours.
func (c *Canvas) ANSIQuad() string {
	var out strings.Builder
	for y := 0; y < c.H; y += 2 {
		for x := 0; x < c.W; x += 2 {
			var p [4]Color // top-left, top-right, bottom-left, bottom-right
			for i := range p {
				p[i] = c.Pix[min(y+i/2, c.H-1)*c.W+min(x+i%2, c.W-1)]
			}

			// The two most different pixels seed the two colour groups.
			a, b, best := 0, 0, -1
			for i := 0; i < 4; i++ {
				for j := i + 1; j < 4; j++ {
					if d := dist(p[i], p[j]); d > best {
						a, b, best = i, j, d
					}
				}
			}

			mask := 0
			var sum [2][3]int
			var n [2]int
			for i, col := range p {
				g := 1
				if dist(col, p[a]) <= dist(col, p[b]) {
					g = 0
					mask |= 1 << i
				}
				sum[g][0] += int(col.R)
				sum[g][1] += int(col.G)
				sum[g][2] += int(col.B)
				n[g]++
			}
			if n[1] == 0 { // all four pixels are one colour
				sum[1], n[1] = sum[0], n[0]
			}
			fmt.Fprintf(&out, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm%s",
				sum[0][0]/n[0], sum[0][1]/n[0], sum[0][2]/n[0],
				sum[1][0]/n[1], sum[1][1]/n[1], sum[1][2]/n[1],
				quadGlyphs[mask])
		}
		out.WriteString("\x1b[0m\n")
	}
	return out.String()
}
