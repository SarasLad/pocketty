// Package gfx is a tiny pixel canvas for terminals. Every terminal cell shows
// two vertically stacked pixels using the "upper half block" character, so a
// terminal that is 80 columns by 24 rows becomes an 80x48 pixel screen.
package gfx

import (
	"strconv"
	"strings"
)

type Color struct{ R, G, B uint8 }

// Hex parses "#rrggbb". It returns black for anything it can't parse.
func Hex(s string) Color {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return Color{}
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return Color{}
	}
	return Color{uint8(v >> 16), uint8(v >> 8), uint8(v)}
}

// Mix blends a towards b; t=0 gives a, t=1 gives b.
func Mix(a, b Color, t float64) Color {
	t = min(max(t, 0), 1)
	f := func(x, y uint8) uint8 {
		return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5)
	}
	return Color{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B)}
}

// Scale multiplies the brightness of a colour.
func Scale(c Color, f float64) Color {
	g := func(x uint8) uint8 {
		return uint8(min(max(float64(x)*f, 0), 255) + 0.5)
	}
	return Color{g(c.R), g(c.G), g(c.B)}
}

type Canvas struct {
	W, H int // pixels; H is always even
	px   []Color
}

// New creates a canvas. The height is rounded up to an even number.
func New(w, h int) *Canvas {
	if h%2 != 0 {
		h++
	}
	return &Canvas{W: w, H: h, px: make([]Color, w*h)}
}

func (c *Canvas) in(x, y int) bool { return x >= 0 && y >= 0 && x < c.W && y < c.H }

// Set paints one pixel. Pixels outside the canvas are ignored.
func (c *Canvas) Set(x, y int, col Color) {
	if c.in(x, y) {
		c.px[y*c.W+x] = col
	}
}

func (c *Canvas) At(x, y int) Color {
	if !c.in(x, y) {
		return Color{}
	}
	return c.px[y*c.W+x]
}

func (c *Canvas) Fill(col Color) {
	for i := range c.px {
		c.px[i] = col
	}
}

func (c *Canvas) Rect(x, y, w, h int, col Color) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.Set(i, j, col)
		}
	}
}

// Line draws a straight line (Bresenham).
func (c *Canvas) Line(x0, y0, x1, y1 int, col Color) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		c.Set(x0, y0, col)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// Shade replaces every pixel with f(x, y, current colour).
func (c *Canvas) Shade(f func(x, y int, col Color) Color) {
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			c.px[y*c.W+x] = f(x, y, c.px[y*c.W+x])
		}
	}
}

// String renders the canvas as terminal text: one line per two pixel rows.
func (c *Canvas) String() string {
	var b strings.Builder
	b.Grow(c.W * c.H * 8)

	for y := 0; y < c.H; y += 2 {
		if y > 0 {
			b.WriteByte('\n')
		}
		var fg, bg Color
		first := true
		for x := 0; x < c.W; x++ {
			top, bot := c.px[y*c.W+x], c.px[(y+1)*c.W+x]
			if first || top != fg || bot != bg {
				b.WriteString("\x1b[38;2;")
				writeRGB(&b, top)
				b.WriteString(";48;2;")
				writeRGB(&b, bot)
				b.WriteByte('m')
				fg, bg, first = top, bot, false
			}
			b.WriteString("▀")
		}
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

func writeRGB(b *strings.Builder, c Color) {
	b.WriteString(strconv.Itoa(int(c.R)))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(int(c.G)))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(int(c.B)))
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
