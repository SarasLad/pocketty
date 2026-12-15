package minesweeper

import "math/rand/v2"

type Cell struct {
	Mine, Open, Flag bool
	Adj              int // mines among the neighbours
}

type Game struct {
	W, H, Mines int
	Cells       []Cell
	Over, Won   bool
	Hit         int // index of the mine that ended the game, or -1

	placed bool
}

func NewGame(w, h, mines int) *Game {
	return &Game{W: w, H: h, Mines: mines, Cells: make([]Cell, w*h), Hit: -1}
}

// Started reports whether the first cell has been opened.
func (g *Game) Started() bool { return g.placed }

// Flags returns how many flags are on the board.
func (g *Game) Flags() int {
	n := 0
	for _, c := range g.Cells {
		if c.Flag {
			n++
		}
	}
	return n
}

func (g *Game) neighbors(i int) []int {
	x, y := i%g.W, i/g.W
	out := make([]int, 0, 8)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if nx >= 0 && nx < g.W && ny >= 0 && ny < g.H {
				out = append(out, ny*g.W+nx)
			}
		}
	}
	return out
}

func (g *Game) countAdj() {
	for i := range g.Cells {
		n := 0
		for _, j := range g.neighbors(i) {
			if g.Cells[j].Mine {
				n++
			}
		}
		g.Cells[i].Adj = n
	}
}

// placeMines scatters the mines, keeping the first click and its
// neighbours clear so the opening always reveals an area.
func (g *Game) placeMines(first int) {
	avoid := map[int]bool{first: true}
	for _, n := range g.neighbors(first) {
		avoid[n] = true
	}

	var candidates []int
	for i := range g.Cells {
		if !avoid[i] {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) < g.Mines { // tiny board: only protect the clicked cell
		candidates = candidates[:0]
		for i := range g.Cells {
			if i != first {
				candidates = append(candidates, i)
			}
		}
	}

	rand.Shuffle(len(candidates), func(a, b int) {
		candidates[a], candidates[b] = candidates[b], candidates[a]
	})
	for _, i := range candidates[:min(g.Mines, len(candidates))] {
		g.Cells[i].Mine = true
	}
	g.countAdj()
	g.placed = true
}

func (g *Game) ToggleFlag(x, y int) {
	c := &g.Cells[y*g.W+x]
	if g.Over || c.Open {
		return
	}
	c.Flag = !c.Flag
}

// Open reveals a cell. On an already-open number it "chords": if the
// flags around it match the number, the other neighbours are opened.
func (g *Game) Open(x, y int) {
	if g.Over {
		return
	}
	i := y*g.W + x
	if g.Cells[i].Flag {
		return
	}
	if !g.placed {
		g.placeMines(i)
	}
	if g.Cells[i].Open {
		g.chord(i)
	} else {
		g.reveal(i)
	}
	g.checkWin()
}

func (g *Game) reveal(i int) {
	if g.Cells[i].Open || g.Cells[i].Flag {
		return
	}
	if g.Cells[i].Mine {
		g.Over = true
		g.Hit = i
		for j := range g.Cells {
			if g.Cells[j].Mine && !g.Cells[j].Flag {
				g.Cells[j].Open = true
			}
		}
		return
	}

	stack := []int{i}
	for len(stack) > 0 {
		j := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		c := &g.Cells[j]
		if c.Open || c.Flag || c.Mine {
			continue
		}
		c.Open = true
		if c.Adj == 0 {
			stack = append(stack, g.neighbors(j)...)
		}
	}
}

func (g *Game) chord(i int) {
	if g.Cells[i].Adj == 0 {
		return
	}
	flags := 0
	for _, n := range g.neighbors(i) {
		if g.Cells[n].Flag {
			flags++
		}
	}
	if flags != g.Cells[i].Adj {
		return
	}
	for _, n := range g.neighbors(i) {
		g.reveal(n)
		if g.Over {
			return
		}
	}
}

func (g *Game) checkWin() {
	if g.Over {
		return
	}
	for _, c := range g.Cells {
		if !c.Mine && !c.Open {
			return
		}
	}
	g.Over, g.Won = true, true
	for i := range g.Cells {
		if g.Cells[i].Mine {
			g.Cells[i].Flag = true
		}
	}
}
