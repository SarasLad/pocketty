package breach

import (
	"math/rand/v2"
	"slices"
)

var codes = []string{"1C", "55", "BD", "E9", "7A", "FF"}

type Pos struct{ R, C int }

type Target struct {
	Seq    []string
	Reward int
	Done   bool
}

type Game struct {
	N, BufSize int
	Grid       [][]string // [row][col]
	Targets    []Target
	Buffer     []Pos
	Over, Won  bool

	vertical bool // false: the next pick is in row `line`; true: in column `line`
	line     int
	solution []Pos
}

// NewGame builds a puzzle. It first walks a random valid path through the
// grid and cuts the targets out of it, so the puzzle is always solvable.
func NewGame(n, size int, r *rand.Rand) *Game {
	g := &Game{N: n, BufSize: size}

	g.Grid = make([][]string, n)
	for i := range g.Grid {
		g.Grid[i] = make([]string, n)
		for j := range g.Grid[i] {
			g.Grid[i][j] = codes[r.IntN(len(codes))]
		}
	}

	for {
		if path, ok := randomPath(n, size, r); ok {
			g.solution = path
			break
		}
	}
	g.Targets = makeTargets(g.Grid, g.solution, r)
	return g
}

func randomPath(n, size int, r *rand.Rand) ([]Pos, bool) {
	path := make([]Pos, 0, size)
	used := map[Pos]bool{}
	vertical, line := false, 0

	for len(path) < size {
		var free []Pos
		for i := 0; i < n; i++ {
			p := Pos{R: line, C: i}
			if vertical {
				p = Pos{R: i, C: line}
			}
			if !used[p] {
				free = append(free, p)
			}
		}
		if len(free) == 0 {
			return nil, false
		}
		p := free[r.IntN(len(free))]
		used[p] = true
		path = append(path, p)

		if vertical {
			line = p.R
		} else {
			line = p.C
		}
		vertical = !vertical
	}
	return path, true
}

func makeTargets(grid [][]string, path []Pos, r *rand.Rand) []Target {
	lens := []int{2, 3, 3}
	if len(path) >= 8 {
		lens = []int{2, 3, 4}
	}

	var targets []Target
	for _, l := range lens {
		for try := 0; ; try++ {
			start := r.IntN(len(path) - l + 1)
			seq := make([]string, l)
			for i := range seq {
				p := path[start+i]
				seq[i] = grid[p.R][p.C]
			}
			if try < 20 && hasSeq(targets, seq) {
				continue
			}
			targets = append(targets, Target{Seq: seq, Reward: 100 * l})
			break
		}
	}
	return targets
}

func hasSeq(targets []Target, seq []string) bool {
	for _, t := range targets {
		if slices.Equal(t.Seq, seq) {
			return true
		}
	}
	return false
}

// Vertical reports whether the next pick must be in a column (true) or a row (false).
func (g *Game) Vertical() bool { return g.vertical }

// Line is the index of the active row or column.
func (g *Game) Line() int { return g.line }

// LineCell returns the i-th cell of the active line.
func (g *Game) LineCell(i int) Pos {
	if g.vertical {
		return Pos{R: i, C: g.line}
	}
	return Pos{R: g.line, C: i}
}

func (g *Game) Used(r, c int) bool {
	for _, p := range g.Buffer {
		if p.R == r && p.C == c {
			return true
		}
	}
	return false
}

// Free reports whether the i-th cell of the active line can still be picked.
func (g *Game) Free(i int) bool {
	p := g.LineCell(i)
	return !g.Used(p.R, p.C)
}

func (g *Game) anyFree() bool {
	for i := 0; i < g.N; i++ {
		if g.Free(i) {
			return true
		}
	}
	return false
}

// FirstFree returns the first pickable index along the active line.
func (g *Game) FirstFree() int {
	for i := 0; i < g.N; i++ {
		if g.Free(i) {
			return i
		}
	}
	return 0
}

// Move returns the next pickable index along the active line in the given
// direction, wrapping around. It returns cur if nothing else is free.
func (g *Game) Move(cur, delta int) int {
	i := cur
	for range g.N {
		i = ((i+delta)%g.N + g.N) % g.N
		if g.Free(i) {
			return i
		}
	}
	return cur
}

// Pick adds a cell to the buffer. It returns false if the move is not allowed.
func (g *Game) Pick(r, c int) bool {
	if g.Over || r < 0 || r >= g.N || c < 0 || c >= g.N {
		return false
	}
	if (!g.vertical && r != g.line) || (g.vertical && c != g.line) {
		return false
	}
	if g.Used(r, c) {
		return false
	}

	g.Buffer = append(g.Buffer, Pos{r, c})
	if g.vertical {
		g.line = r
	} else {
		g.line = c
	}
	g.vertical = !g.vertical

	g.updateTargets()
	switch {
	case g.allDone():
		g.Won, g.Over = true, true
	case len(g.Buffer) >= g.BufSize:
		g.Over = true
	case !g.anyFree():
		g.Over = true
	}
	return true
}

// Codes returns the buffer as a list of codes.
func (g *Game) Codes() []string {
	out := make([]string, len(g.Buffer))
	for i, p := range g.Buffer {
		out[i] = g.Grid[p.R][p.C]
	}
	return out
}

func (g *Game) updateTargets() {
	buf := g.Codes()
	for i := range g.Targets {
		if !g.Targets[i].Done && contains(buf, g.Targets[i].Seq) {
			g.Targets[i].Done = true
		}
	}
}

func (g *Game) allDone() bool {
	for _, t := range g.Targets {
		if !t.Done {
			return false
		}
	}
	return true
}

// Progress is how many codes of target i are matched so far.
func (g *Game) Progress(i int) int {
	t := g.Targets[i]
	if t.Done {
		return len(t.Seq)
	}
	return tailMatch(g.Codes(), t.Seq)
}

func (g *Game) Score() int {
	s := 0
	for _, t := range g.Targets {
		if t.Done {
			s += t.Reward
		}
	}
	return s
}

func contains(hay, needle []string) bool {
	for i := 0; i+len(needle) <= len(hay); i++ {
		if slices.Equal(hay[i:i+len(needle)], needle) {
			return true
		}
	}
	return false
}

// tailMatch returns the longest k such that hay ends with needle[:k].
func tailMatch(hay, needle []string) int {
	for k := min(len(needle), len(hay)); k >= 1; k-- {
		if slices.Equal(hay[len(hay)-k:], needle[:k]) {
			return k
		}
	}
	return 0
}
