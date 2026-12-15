package breach

import (
	"math/rand/v2"
	"testing"
)

func testGame() *Game {
	return &Game{
		N:       3,
		BufSize: 4,
		Grid:    [][]string{{"A", "B", "C"}, {"D", "E", "F"}, {"G", "H", "I"}},
		Targets: []Target{{Seq: []string{"A", "D"}, Reward: 200}},
	}
}

func TestPickRules(t *testing.T) {
	g := testGame()
	if g.Pick(1, 0) {
		t.Error("the first pick must be in the top row")
	}
	if !g.Pick(0, 1) {
		t.Fatal("a pick in the top row should work")
	}
	if g.Pick(0, 2) {
		t.Error("the second pick must be in the first pick's column")
	}
	if g.Pick(0, 1) {
		t.Error("a cell can't be picked twice")
	}
	if !g.Pick(2, 1) {
		t.Fatal("a pick in the active column should work")
	}
	if g.Pick(1, 0) {
		t.Error("the third pick must be in the second pick's row")
	}
	if !g.Pick(2, 2) {
		t.Error("a pick in the active row should work")
	}
}

func TestWin(t *testing.T) {
	g := testGame()
	g.Pick(0, 0)       // A
	if !g.Pick(1, 0) { // D, same column: completes the target
		t.Fatal("pick rejected")
	}
	if !g.Won || !g.Over {
		t.Error("completing every target should win")
	}
	if g.Score() != 200 {
		t.Errorf("score = %d, want 200", g.Score())
	}
}

func TestBufferFull(t *testing.T) {
	g := testGame()
	g.BufSize = 2
	g.Targets = []Target{{Seq: []string{"Z", "Z"}, Reward: 200}}
	g.Pick(0, 0)
	g.Pick(1, 0)
	if !g.Over || g.Won {
		t.Errorf("Over=%v Won=%v, want true false", g.Over, g.Won)
	}
}

func TestTailMatch(t *testing.T) {
	tests := []struct {
		hay, needle []string
		want        int
	}{
		{[]string{"x", "A"}, []string{"A", "B"}, 1},
		{[]string{"A", "B"}, []string{"A", "B", "C"}, 2},
		{[]string{"B"}, []string{"A", "B"}, 0},
		{nil, []string{"A"}, 0},
	}
	for _, tc := range tests {
		if got := tailMatch(tc.hay, tc.needle); got != tc.want {
			t.Errorf("tailMatch(%v, %v) = %d, want %d", tc.hay, tc.needle, got, tc.want)
		}
	}
}

func TestGeneratedPuzzlesAreSolvable(t *testing.T) {
	for seed := uint64(0); seed < 300; seed++ {
		for _, cfg := range [][2]int{{5, 7}, {6, 8}} {
			g := NewGame(cfg[0], cfg[1], rand.New(rand.NewPCG(seed, 1)))
			for _, p := range g.solution {
				if g.Over {
					break
				}
				if !g.Pick(p.R, p.C) {
					t.Fatalf("seed %d, %v: solution pick %v rejected", seed, cfg, p)
				}
			}
			if !g.Won {
				t.Fatalf("seed %d, %v: following the solution did not win", seed, cfg)
			}
		}
	}
}
