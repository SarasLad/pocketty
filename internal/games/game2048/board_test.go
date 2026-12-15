package game2048

import "testing"

func TestSlide(t *testing.T) {
	tests := []struct {
		in, want [Size]int
		gained   int
	}{
		{[Size]int{2, 2, 0, 0}, [Size]int{4, 0, 0, 0}, 4},
		{[Size]int{2, 2, 2, 2}, [Size]int{4, 4, 0, 0}, 8},
		{[Size]int{2, 2, 4, 4}, [Size]int{4, 8, 0, 0}, 12},
		{[Size]int{0, 2, 0, 2}, [Size]int{4, 0, 0, 0}, 4},
		{[Size]int{4, 2, 2, 0}, [Size]int{4, 4, 0, 0}, 4},
		{[Size]int{2, 4, 8, 16}, [Size]int{2, 4, 8, 16}, 0},
	}
	for _, tc := range tests {
		got, gained := slide(tc.in)
		if got != tc.want || gained != tc.gained {
			t.Errorf("slide(%v) = %v, %d; want %v, %d", tc.in, got, gained, tc.want, tc.gained)
		}
	}
}

func TestMoveLeft(t *testing.T) {
	b := &Board{}
	b.cells[0] = [Size]int{2, 0, 2, 4}
	moved, gained := b.Move(Left)
	if !moved || gained != 4 {
		t.Fatalf("moved=%v gained=%d, want true, 4", moved, gained)
	}
	if want := [Size]int{4, 4, 0, 0}; b.cells[0] != want {
		t.Errorf("row = %v, want %v", b.cells[0], want)
	}
}

func TestOver(t *testing.T) {
	b := &Board{cells: [Size][Size]int{
		{2, 4, 2, 4},
		{4, 2, 4, 2},
		{2, 4, 2, 4},
		{4, 2, 4, 2},
	}}
	if !b.Over() {
		t.Error("full board with no merges should be over")
	}
	b.cells[3][3] = 4 // now matches the 4 above and to the left
	if b.Over() {
		t.Error("board with a possible merge should not be over")
	}
}
