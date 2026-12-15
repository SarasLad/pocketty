package game2048

import "math/rand/v2"

const Size = 4

type Dir int

const (
	Left Dir = iota
	Right
	Up
	Down
)

type Board struct {
	cells [Size][Size]int
}

func NewBoard() *Board {
	b := &Board{}
	b.Spawn()
	b.Spawn()
	return b
}

func (b *Board) Cell(r, c int) int { return b.cells[r][c] }

// Spawn puts a 2 (90%) or a 4 (10%) in a random empty cell.
func (b *Board) Spawn() {
	var empty [][2]int
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			if b.cells[r][c] == 0 {
				empty = append(empty, [2]int{r, c})
			}
		}
	}
	if len(empty) == 0 {
		return
	}
	pick := empty[rand.IntN(len(empty))]
	v := 2
	if rand.Float64() < 0.1 {
		v = 4
	}
	b.cells[pick[0]][pick[1]] = v
}

// Move slides and merges tiles. It reports whether anything changed
// and how many points the merges earned.
func (b *Board) Move(d Dir) (moved bool, gained int) {
	for i := 0; i < Size; i++ {
		var line [Size]int
		for j := 0; j < Size; j++ {
			r, c := coord(d, i, j)
			line[j] = b.cells[r][c]
		}
		out, g := slide(line)
		gained += g
		for j := 0; j < Size; j++ {
			r, c := coord(d, i, j)
			if b.cells[r][c] != out[j] {
				moved = true
			}
			b.cells[r][c] = out[j]
		}
	}
	return moved, gained
}

// Over reports whether no move is possible.
func (b *Board) Over() bool {
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			v := b.cells[r][c]
			if v == 0 {
				return false
			}
			if c+1 < Size && b.cells[r][c+1] == v {
				return false
			}
			if r+1 < Size && b.cells[r+1][c] == v {
				return false
			}
		}
	}
	return true
}

// Max returns the biggest tile on the board.
func (b *Board) Max() int {
	m := 0
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			if b.cells[r][c] > m {
				m = b.cells[r][c]
			}
		}
	}
	return m
}

// slide moves one line of tiles towards index 0, merging equal pairs once.
func slide(line [Size]int) ([Size]int, int) {
	var out [Size]int
	gained, pos, last := 0, 0, 0
	for _, v := range line {
		if v == 0 {
			continue
		}
		if last == v {
			out[pos-1] = v * 2
			gained += v * 2
			last = 0
			continue
		}
		out[pos] = v
		pos++
		last = v
	}
	return out, gained
}

// coord maps position j along line i, in the direction of travel, to a cell.
func coord(d Dir, i, j int) (row, col int) {
	switch d {
	case Left:
		return i, j
	case Right:
		return i, Size - 1 - j
	case Up:
		return j, i
	default: // Down
		return Size - 1 - j, i
	}
}
