package snake

import (
	"slices"
	"testing"
)

func newTestGame(body []Point, dir Dir, food Point) *Game {
	return &Game{W: 8, H: 6, Body: body, Food: food, dir: dir}
}

func TestStepMoves(t *testing.T) {
	g := newTestGame([]Point{{3, 2}, {2, 2}, {1, 2}}, Right, Point{7, 5})
	g.Step()
	want := []Point{{4, 2}, {3, 2}, {2, 2}}
	if !slices.Equal(g.Body, want) {
		t.Errorf("body = %v, want %v", g.Body, want)
	}
}

func TestEatGrows(t *testing.T) {
	g := newTestGame([]Point{{3, 2}, {2, 2}, {1, 2}}, Right, Point{4, 2})
	g.Step()
	if len(g.Body) != 4 || g.Score != 10 {
		t.Fatalf("len=%d score=%d, want 4 and 10", len(g.Body), g.Score)
	}
	if slices.Contains(g.Body, g.Food) {
		t.Error("new food was placed on the snake")
	}
}

func TestWallEndsGame(t *testing.T) {
	g := newTestGame([]Point{{7, 2}, {6, 2}, {5, 2}}, Right, Point{0, 0})
	g.Step()
	if !g.Over {
		t.Error("hitting the wall should end the game")
	}
}

func TestSelfCollision(t *testing.T) {
	g := newTestGame([]Point{{2, 2}, {2, 3}, {3, 3}, {3, 2}, {3, 1}}, Right, Point{7, 5})
	g.Step()
	if !g.Over {
		t.Error("running into the body should end the game")
	}
}

func TestMovingIntoTailIsAllowed(t *testing.T) {
	g := newTestGame([]Point{{2, 2}, {2, 3}, {3, 3}, {3, 2}}, Right, Point{7, 5})
	g.Step()
	if g.Over {
		t.Error("the tail cell is vacated on the same step, so this move is legal")
	}
}

func TestTurnQueue(t *testing.T) {
	g := newTestGame([]Point{{4, 2}, {3, 2}, {2, 2}}, Right, Point{7, 5})

	g.Turn(Left) // reversing is ignored
	g.Step()
	if g.Body[0] != (Point{5, 2}) {
		t.Fatalf("head = %v, want {5 2}", g.Body[0])
	}

	g.Turn(Up)
	g.Turn(Left) // allowed: queued behind Up
	g.Step()
	g.Step()
	if g.Body[0] != (Point{4, 1}) {
		t.Errorf("head = %v, want {4 1}", g.Body[0])
	}
}
