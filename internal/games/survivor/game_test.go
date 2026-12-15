package survivor

import (
	"math/rand/v2"
	"testing"
)

func newTest() *Game {
	g := NewGame(9, 5, rand.New(rand.NewPCG(1, 2)))
	g.fireIn = 1000 // no shooting unless a test wants it
	return g
}

func TestPlayerStopsAtWall(t *testing.T) {
	g := newTest()
	g.Player = Pos{7, 2}
	g.Steer(1, 0)
	for range 10 {
		g.Step()
	}
	if g.Player.X != 8 {
		t.Errorf("player X = %d, want 8", g.Player.X)
	}
}

func TestEnemyChasesAndHurts(t *testing.T) {
	g := newTest()
	g.Player = Pos{0, 2}
	g.Enemies = []Enemy{{Pos: Pos{4, 2}, Kind: Grunt, HP: 2, cool: 1}}
	for range 20 {
		g.Step()
	}
	if g.HP >= g.MaxHP {
		t.Error("an adjacent enemy should have hurt the player by now")
	}
}

func TestAutoAttackKillsAndDropsGem(t *testing.T) {
	g := newTest()
	g.Player = Pos{0, 0}
	g.fireIn = 1
	g.Enemies = []Enemy{{Pos: Pos{2, 0}, Kind: Runner, HP: 1, cool: 99}}
	g.Step()
	if len(g.Enemies) != 0 || g.Kills != 1 || len(g.Gems) != 1 {
		t.Errorf("enemies=%d kills=%d gems=%d, want 0 1 1", len(g.Enemies), g.Kills, len(g.Gems))
	}
}

func TestGemPickup(t *testing.T) {
	g := newTest()
	g.Gems = []Gem{{Pos: Pos{g.Player.X + 1, g.Player.Y}, Value: 1}}
	g.Step()
	if g.XP != 1 || len(g.Gems) != 0 {
		t.Errorf("XP=%d gems=%d, want 1 0", g.XP, len(g.Gems))
	}
}

func TestLevelUpPausesUntilChosen(t *testing.T) {
	g := newTest()
	g.XP = g.XPNeed()
	g.Step()
	if g.Level != 2 || !g.Choosing() {
		t.Fatalf("Level=%d choosing=%v, want 2 true", g.Level, g.Choosing())
	}
	tick := g.Tick
	g.Step()
	if g.Tick != tick {
		t.Error("the game must stay paused while choosing")
	}
	g.Choose(0)
	if g.Choosing() {
		t.Error("choosing should end after picking")
	}
}

func TestWinAtTimeLimit(t *testing.T) {
	g := newTest()
	g.Tick = WinTicks - 1
	g.Step()
	if !g.Won || !g.Over {
		t.Error("surviving until the time limit should win")
	}
}
