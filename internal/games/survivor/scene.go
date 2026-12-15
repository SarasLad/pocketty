package survivor

import (
	"cmp"
	"slices"

	"github.com/SarasLad/pocketty/internal/gfx"
)

// A short burst of sparks where an enemy was hit.
type effect struct {
	pos Pos
	age int
}

const effectLife = 4

// stepEffects ages the bursts and adds one for every cell hit this tick.
func stepEffects(old []effect, hits []Pos) []effect {
	next := make([]effect, 0, len(old)+len(hits))
	for _, e := range old {
		if e.age+1 < effectLife {
			next = append(next, effect{e.pos, e.age + 1})
		}
	}
	for _, p := range hits {
		next = append(next, effect{pos: p})
	}
	return next
}

type palette struct{ base, light, dark, eye gfx.Color }

var (
	grass   = [3]gfx.Color{gfx.Hex("#263a2c"), gfx.Hex("#2a4030"), gfx.Hex("#2d4533")}
	tuft    = gfx.Hex("#3f6a47")
	shadow  = gfx.Hex("#141c16")
	edge    = gfx.Hex("#5a5248")
	white   = gfx.Hex("#f9f6f2")
	beam    = gfx.Hex("#ffe08a")
	spark   = gfx.Hex("#f59563")
	gemArm  = gfx.Hex("#4fd1c5")
	gemCore = gfx.Hex("#aef5ee")

	playerPal = palette{gfx.Hex("#4fae7b"), gfx.Hex("#8de3b0"), gfx.Hex("#2f7a55"), white}
	hurtPal   = palette{gfx.Hex("#f65e3b"), gfx.Hex("#ff8d6b"), gfx.Hex("#b03a20"), white}
	flashPal  = palette{white, white, gfx.Hex("#cfd8e3"), gfx.Hex("#1f1e1c")}
	gruntPal  = palette{gfx.Hex("#c94a3a"), gfx.Hex("#e8705e"), gfx.Hex("#8e2f25"), beam}
	runnerPal = palette{gfx.Hex("#e0902f"), gfx.Hex("#f5b85a"), gfx.Hex("#a8651a"), gfx.Hex("#1f1e1c")}
	tankPal   = palette{gfx.Hex("#8a5fb0"), gfx.Hex("#b896dc"), gfx.Hex("#5e3d80"), beam}
)

func hash(x, y int) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// renderScene draws the whole arena as one picture. A tile is tile x tile
// pixels. Figures are taller than a tile and stand on their tile's bottom edge.
func renderScene(g *Game, fx []effect, tile int) string {
	c := gfx.New(g.W*tile, g.H*tile)
	c.Fill(grass[0])
	drawGround(c, g, tile)

	hit := make(map[Pos]bool, len(g.Hits))
	for _, p := range g.Hits {
		hit[p] = true
	}

	// Shadows first, so every figure stands on top of every shadow.
	drawShadow(c, g.Player, tile, false)
	for _, e := range g.Enemies {
		drawShadow(c, e.Pos, tile, e.Kind == Tank)
	}

	// Figures are sorted by row: the ones lower on screen are drawn later and
	// overlap the ones behind them, which is what sells the depth.
	type item struct {
		y, x int
		draw func()
	}
	var items []item
	for _, gm := range g.Gems {
		gm := gm
		items = append(items, item{gm.Y, gm.X, func() { drawGem(c, gm.Pos, tile, g.Tick) }})
	}
	for _, e := range g.Enemies {
		e := e
		items = append(items, item{e.Y, e.X, func() { drawEnemy(c, e, tile, g.Tick, hit[e.Pos]) }})
	}
	items = append(items, item{g.Player.Y, g.Player.X, func() { drawPlayer(c, g, tile) }})
	slices.SortStableFunc(items, func(a, b item) int {
		if r := cmp.Compare(a.y, b.y); r != 0 {
			return r
		}
		return cmp.Compare(a.x, b.x)
	})
	for _, it := range items {
		it.draw()
	}

	// Beams from the player to everything just shot, then spark bursts.
	px, py := center(g.Player, tile)
	for _, p := range g.Hits {
		tx, ty := center(p, tile)
		c.Line(px, py-1, tx, ty-1, beam)
	}
	for _, e := range fx {
		drawBurst(c, e, tile)
	}

	// Frame around the arena.
	c.Rect(0, 0, c.W, 1, edge)
	c.Rect(0, c.H-1, c.W, 1, edge)
	c.Rect(0, 0, 1, c.H, edge)
	c.Rect(c.W-1, 0, 1, c.H, edge)

	// Depth: darker in the distance (top) and towards the sides.
	w, h := float64(c.W-1), float64(c.H-1)
	c.Shade(func(x, y int, col gfx.Color) gfx.Color {
		depth := 0.74 + 0.26*float64(y)/h
		dx := float64(x)/w*2 - 1
		return gfx.Scale(col, depth*(1-0.16*dx*dx))
	})
	return c.String()
}

func center(p Pos, tile int) (int, int) {
	return p.X*tile + tile/2, p.Y*tile + tile/2
}

func drawGround(c *gfx.Canvas, g *Game, tile int) {
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			h := hash(x, y)
			ox, oy := x*tile, y*tile
			c.Rect(ox, oy, tile, tile, grass[h%3])
			if (h>>8)%4 == 0 {
				c.Set(ox+int((h>>12)%uint32(tile)), oy+int((h>>16)%uint32(tile)), tuft)
			}
		}
	}
}

func drawShadow(c *gfx.Canvas, p Pos, tile int, big bool) {
	ox, oy := p.X*tile, p.Y*tile
	c.Rect(ox, oy+tile-1, tile, 1, shadow)
	if tile >= 4 || big {
		c.Rect(ox+1, oy+tile-2, tile-2, 1, shadow)
	}
}

// drawBody draws a standing figure: a rounded head, a body with two eyes,
// and a darker row for the feet.
func drawBody(c *gfx.Canvas, x, feetY, w, h int, p palette) {
	top := feetY - h + 1
	c.Rect(x+1, top, w-2, 1, p.light)
	if h > 2 {
		c.Rect(x, top+1, w, h-2, p.base)
	}
	c.Rect(x, feetY, w, 1, p.dark)

	eyeY := top + 1
	if w >= 4 {
		c.Set(x+1, eyeY, p.eye)
		c.Set(x+w-2, eyeY, p.eye)
	} else {
		c.Set(x, eyeY, p.eye)
		c.Set(x+w-1, eyeY, p.eye)
	}
}

func enemyLook(k Kind, tile int) (palette, int) {
	switch k {
	case Runner:
		return runnerPal, tile + tile/2 - 1
	case Tank:
		return tankPal, tile * 2
	default:
		return gruntPal, tile + tile/2
	}
}

func drawEnemy(c *gfx.Canvas, e Enemy, tile, tick int, flash bool) {
	pal, h := enemyLook(e.Kind, tile)
	if flash {
		pal = flashPal
	}
	bob := (tick/2 + e.X + e.Y) % 2
	drawBody(c, e.X*tile, e.Y*tile+tile-2-bob, tile, h, pal)
}

func drawPlayer(c *gfx.Canvas, g *Game, tile int) {
	pal := playerPal
	if g.Hurt() && g.Tick%2 == 0 {
		pal = hurtPal
	}
	bob := 0
	if g.heading != (Pos{}) {
		bob = (g.Tick / 2) % 2
	}
	h := tile + tile/2 + 1 // a little taller than the enemies, so you stand out
	drawBody(c, g.Player.X*tile, g.Player.Y*tile+tile-2-bob, tile, h, pal)
}

func drawGem(c *gfx.Canvas, p Pos, tile, tick int) {
	cx, cy := center(p, tile)
	cy -= (tick/3 + p.X + p.Y) % 2 // gems bob up and down
	c.Set(cx, cy-1, gemArm)
	c.Set(cx-1, cy, gemArm)
	c.Set(cx+1, cy, gemArm)
	c.Set(cx, cy+1, gemArm)
	c.Set(cx, cy, gemCore)
}

func drawBurst(c *gfx.Canvas, e effect, tile int) {
	cx, cy := center(e.pos, tile)
	cy--
	col := gfx.Mix(white, spark, float64(e.age)/float64(effectLife-1))
	d := e.age + 1
	for _, v := range [4][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		c.Set(cx+v[0]*d, cy+v[1]*d, col)
	}
}
