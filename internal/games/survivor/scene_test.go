package survivor

import (
	"strings"
	"testing"
)

func TestRenderSceneShape(t *testing.T) {
	for _, tile := range []int{3, 4} {
		g := newTest()
		g.Enemies = []Enemy{{Pos: Pos{1, 1}, Kind: Tank, HP: 6, cool: 5}}
		g.Gems = []Gem{{Pos: Pos{2, 2}, Value: 1}}
		g.Hits = []Pos{{1, 1}}

		out := renderScene(g, []effect{{pos: Pos{1, 1}}}, tile)
		lines := strings.Split(out, "\n")

		if want := (g.H*tile + 1) / 2; len(lines) != want {
			t.Errorf("tile %d: lines = %d, want %d", tile, len(lines), want)
		}
		for _, l := range lines {
			if n := strings.Count(l, "▀"); n != g.W*tile {
				t.Errorf("tile %d: blocks per line = %d, want %d", tile, n, g.W*tile)
			}
		}
	}
}
