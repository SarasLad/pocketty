package orbit

import (
	"fmt"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
)

// Each terminal cell holds two square pixels, stacked, drawn with half blocks.
// One pixel covers 2×2 of the game's dots.
const (
	pxW = boardCols
	pxH = boardRows * 2
)

type rgb struct{ r, g, b uint8 }

func (c rgb) hex() string { return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b) }

func (c rgb) scale(f float64) rgb {
	ch := func(v uint8) uint8 { return uint8(math.Min(255, float64(v)*f)) }
	return rgb{ch(c.r), ch(c.g), ch(c.b)}
}

var (
	planetInks = []rgb{{90, 170, 255}, {190, 130, 240}, {70, 200, 170}}

	inkLast   = rgb{105, 112, 130}
	inkGuide  = rgb{255, 205, 80}
	inkTrail  = rgb{130, 240, 170}
	inkRed    = rgb{255, 75, 60}
	inkWhite  = rgb{255, 255, 255}
	starStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#5c6370"))

	frame = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#8a93a5"))
)

// canvas maps pixels to colours; an empty string is background.
type canvas [pxH][pxW]string

// dot paints the pixel containing the game position (x, y).
func (c *canvas) dot(x, y float64, ink rgb) {
	i, j := int(math.Floor(x/2)), int(math.Floor(y/2))
	if i >= 0 && j >= 0 && i < pxW && j < pxH {
		c[j][i] = ink.hex()
	}
}

// disc calls shade for every pixel inside b, with offsets from -1 to 1.
func (c *canvas) disc(b Body, shade func(nx, ny float64) rgb) {
	for j := 0; j < pxH; j++ {
		for i := 0; i < pxW; i++ {
			nx := (float64(i*2+1) - b.Pos.X) / b.R
			ny := (float64(j*2+1) - b.Pos.Y) / b.R
			if nx*nx+ny*ny <= 1 {
				c[j][i] = shade(nx, ny).hex()
			}
		}
	}
}

// sphere shades a planet as if lit from the upper left.
func sphere(ink rgb) func(nx, ny float64) rgb {
	return func(nx, ny float64) rgb {
		nz := math.Sqrt(math.Max(0, 1-nx*nx-ny*ny))
		light := math.Max(0, -.5*nx-.6*ny+.62*nz)
		return ink.scale(.35 + math.Round(light*6)/6*.95)
	}
}

func bullseye(nx, ny float64) rgb {
	if r := math.Hypot(nx, ny); r > .35 && r < .7 {
		return inkWhite
	}
	return inkRed
}

func renderBoard(g *Game) string {
	var c canvas
	for _, p := range g.Last {
		c.dot(p.X, p.Y, inkLast)
	}
	for i, p := range g.Planets {
		c.disc(p, sphere(planetInks[i%len(planetInks)]))
	}
	c.disc(g.Target, bullseye)

	if g.State == Aiming {
		rad := g.Angle * math.Pi / 180
		for d := 5.0; d <= 7+g.Power/5; d += 4 {
			c.dot(g.Start.X+d*math.Cos(rad), g.Start.Y-d*math.Sin(rad), inkGuide)
		}
	}
	for _, p := range g.Trail {
		c.dot(p.X, p.Y, inkTrail)
	}
	for _, d := range []Vec{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		c.dot(g.Probe.X+d.X, g.Probe.Y+d.Y, inkWhite)
	}

	stars := map[[2]int]bool{}
	for i := 0; i < 30; i++ {
		stars[[2]int{(i*47 + 13) % boardCols, (i*i*31 + i*7 + 5) % boardRows}] = true
	}

	var b strings.Builder
	for y := 0; y < boardRows; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		for x := 0; x < boardCols; x++ {
			b.WriteString(cell(c[y*2][x], c[y*2+1][x], stars[[2]int{x, y}]))
		}
	}
	return frame.Render(b.String())
}

// cell draws two stacked pixels in one terminal cell.
func cell(top, bottom string, star bool) string {
	style := lipgloss.NewStyle()
	switch {
	case top == "" && bottom == "":
		if star {
			return starStyle.Render("·")
		}
		return " "
	case top == "":
		return style.Foreground(lipgloss.Color(bottom)).Render("▄")
	case bottom == "":
		return style.Foreground(lipgloss.Color(top)).Render("▀")
	default:
		return style.Foreground(lipgloss.Color(top)).Background(lipgloss.Color(bottom)).Render("▀")
	}
}
