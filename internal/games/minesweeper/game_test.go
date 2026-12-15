package minesweeper

import "testing"

// layout builds a game with mines at fixed positions.
func layout(w, h int, mines ...int) *Game {
	g := NewGame(w, h, len(mines))
	for _, i := range mines {
		g.Cells[i].Mine = true
	}
	g.countAdj()
	g.placed = true
	return g
}

func TestAdjacency(t *testing.T) {
	g := layout(3, 3, 4) // mine in the centre
	for i, c := range g.Cells {
		want := 1
		if i == 4 {
			want = 0
		}
		if c.Adj != want {
			t.Errorf("cell %d: Adj = %d, want %d", i, c.Adj, want)
		}
	}
}

func TestFloodFillWins(t *testing.T) {
	g := layout(5, 5, 0) // single mine in the corner
	g.Open(4, 4)
	if !g.Won || !g.Over {
		t.Fatal("opening the empty far corner should clear the board and win")
	}
	if g.Cells[0].Open {
		t.Error("the mine must stay closed after a win")
	}
}

func TestOpenMineLoses(t *testing.T) {
	g := layout(4, 4, 5, 10)
	g.Open(1, 1) // index 5
	if !g.Over || g.Won || g.Hit != 5 {
		t.Fatalf("Over=%v Won=%v Hit=%d, want true false 5", g.Over, g.Won, g.Hit)
	}
	if !g.Cells[10].Open {
		t.Error("other mines should be revealed after losing")
	}
}

func TestFirstClickIsSafe(t *testing.T) {
	for i := 0; i < 200; i++ {
		g := NewGame(9, 9, 10)
		g.Open(4, 4)
		if g.Over && !g.Won {
			t.Fatal("the first click hit a mine")
		}
	}
}

func TestFlagBlocksOpen(t *testing.T) {
	g := layout(3, 3, 0)
	g.ToggleFlag(0, 0)
	g.Open(0, 0)
	if g.Over {
		t.Fatal("a flagged cell must not open")
	}
	g.ToggleFlag(0, 0)
	g.Open(0, 0)
	if !g.Over {
		t.Fatal("an unflagged mine should end the game")
	}
}

func TestChord(t *testing.T) {
	g := layout(3, 3, 0)
	g.Open(1, 1) // a "1": opens only itself
	if g.Cells[1].Open {
		t.Fatal("opening a number must not open its neighbours")
	}
	g.ToggleFlag(0, 0)
	g.Open(1, 1) // chord
	if !g.Won {
		t.Error("chording with the right flag should open the rest and win")
	}
}
