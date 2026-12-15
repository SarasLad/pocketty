package snake

import "math/rand/v2"

const startLen = 3

type Point struct{ X, Y int }

type Dir int

const (
	Up Dir = iota
	Down
	Left
	Right
)

func (d Dir) opposite() Dir {
	switch d {
	case Up:
		return Down
	case Down:
		return Up
	case Left:
		return Right
	default:
		return Left
	}
}

func (d Dir) delta() Point {
	switch d {
	case Up:
		return Point{0, -1}
	case Down:
		return Point{0, 1}
	case Left:
		return Point{-1, 0}
	default:
		return Point{1, 0}
	}
}

type Game struct {
	W, H  int
	Body  []Point // Body[0] is the head
	Food  Point
	Score int
	Over  bool
	Won   bool

	dir   Dir   // direction of the last step
	queue []Dir // turns waiting for the next steps (at most 2)
}

func NewGame(w, h int) *Game {
	g := &Game{W: w, H: h, dir: Right}
	for i := 0; i < startLen; i++ {
		g.Body = append(g.Body, Point{X: w/2 - i, Y: h / 2})
	}
	g.placeFood()
	return g
}

// Eaten returns how many pieces of food the snake has eaten.
func (g *Game) Eaten() int { return len(g.Body) - startLen }

// Turn queues a change of direction. Reversing and repeats are ignored.
func (g *Game) Turn(d Dir) {
	last := g.dir
	if n := len(g.queue); n > 0 {
		last = g.queue[n-1]
	}
	if d == last || d == last.opposite() || len(g.queue) >= 2 {
		return
	}
	g.queue = append(g.queue, d)
}

// Step advances the snake by one cell.
func (g *Game) Step() {
	if g.Over {
		return
	}
	if len(g.queue) > 0 {
		g.dir = g.queue[0]
		g.queue = g.queue[1:]
	}

	d := g.dir.delta()
	head := Point{g.Body[0].X + d.X, g.Body[0].Y + d.Y}

	if head.X < 0 || head.X >= g.W || head.Y < 0 || head.Y >= g.H {
		g.Over = true
		return
	}

	eating := head == g.Food
	hittable := g.Body
	if !eating {
		hittable = g.Body[:len(g.Body)-1] // the tail moves out of the way
	}
	for _, p := range hittable {
		if p == head {
			g.Over = true
			return
		}
	}

	g.Body = append([]Point{head}, g.Body...)
	if !eating {
		g.Body = g.Body[:len(g.Body)-1]
		return
	}

	g.Score += 10
	if !g.placeFood() {
		g.Won = true
		g.Over = true
	}
}

// placeFood puts food on a random free cell. It returns false if the
// board is full.
func (g *Game) placeFood() bool {
	occupied := make(map[Point]bool, len(g.Body))
	for _, p := range g.Body {
		occupied[p] = true
	}
	var free []Point
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			p := Point{x, y}
			if !occupied[p] {
				free = append(free, p)
			}
		}
	}
	if len(free) == 0 {
		return false
	}
	g.Food = free[rand.IntN(len(free))]
	return true
}
