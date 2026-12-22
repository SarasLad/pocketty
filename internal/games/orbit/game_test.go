package orbit

import "testing"

func TestEveryLevelIsSolvable(t *testing.T) {
	for _, size := range [][2]int{{60, 20}, {80, 24}} {
		for n := range levels {
			g := NewGame(size[0], size[1])
			g.load(n)
			hits := 0
			for a := -90.0; a <= 90; a += 2 {
				for p := 10.0; p <= 100; p += 2 {
					g.State, g.Angle, g.Power = Aiming, a, p
					g.Launch()
					for g.State == Flying {
						g.Step(1.0 / 30)
					}
					if g.State == Hit {
						hits++
					}
				}
			}
			if hits == 0 {
				t.Errorf("size %v level %d has no solution", size, n+1)
			}
		}
	}
}
