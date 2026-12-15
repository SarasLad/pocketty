package survivor

import (
	"cmp"
	"math/rand/v2"
	"slices"
)

// Tuning knobs. One tick is 100ms.
const (
	WinTicks    = 1800 // survive 3:00 to win
	playerEvery = 2    // the player moves one cell every 2 ticks
	hurtPause   = 8    // ticks of invulnerability after being hit
	startHP     = 5
)

type Pos struct{ X, Y int }

type Kind int

const (
	Grunt Kind = iota
	Runner
	Tank
)

// hp: starting health, every: ticks between moves, dmg: contact damage,
// xp: value of the gem it drops.
type kindInfo struct{ hp, every, dmg, xp int }

var kinds = [...]kindInfo{
	Grunt:  {hp: 2, every: 4, dmg: 1, xp: 1},
	Runner: {hp: 1, every: 3, dmg: 1, xp: 1},
	Tank:   {hp: 6, every: 6, dmg: 2, xp: 3},
}

type Enemy struct {
	Pos
	Kind Kind
	HP   int
	cool int
}

type Gem struct {
	Pos
	Value int
}

type Upgrade struct {
	Name, Desc string
	apply      func(*Game)
	ok         func(*Game) bool // nil means always available
}

var upgrades = []Upgrade{
	{Name: "Power", Desc: "+1 damage", apply: func(g *Game) { g.dmg++ }},
	{Name: "Rapid fire", Desc: "shoot faster", apply: func(g *Game) { g.fireEvery-- },
		ok: func(g *Game) bool { return g.fireEvery > 2 }},
	{Name: "Long range", Desc: "+2 range", apply: func(g *Game) { g.reach += 2 },
		ok: func(g *Game) bool { return g.reach < 11 }},
	{Name: "Multishot", Desc: "+1 target", apply: func(g *Game) { g.targets++ },
		ok: func(g *Game) bool { return g.targets < 4 }},
	{Name: "Tough", Desc: "+2 max HP", apply: func(g *Game) {
		g.MaxHP += 2
		g.HP = min(g.HP+2, g.MaxHP)
	}},
	{Name: "Magnet", Desc: "bigger pickup", apply: func(g *Game) { g.magnet++ },
		ok: func(g *Game) bool { return g.magnet < 4 }},
}

type Game struct {
	W, H      int
	Player    Pos
	HP, MaxHP int
	Enemies   []Enemy
	Gems      []Gem
	Hits      []Pos // cells hit during the last tick, for the flash effect
	Tick      int
	Kills     int
	Level, XP int
	Choices   []Upgrade // non-empty while the player must pick an upgrade
	Over, Won bool

	heading   Pos
	invuln    int
	fireIn    int
	dmg       int
	fireEvery int
	reach     int
	targets   int
	magnet    int
	rng       *rand.Rand
}

func NewGame(w, h int, rng *rand.Rand) *Game {
	return &Game{
		W: w, H: h, Player: Pos{w / 2, h / 2},
		HP: startHP, MaxHP: startHP, Level: 1,
		dmg: 1, fireEvery: 6, fireIn: 6, reach: 5, targets: 1, magnet: 1,
		rng: rng,
	}
}

func (g *Game) XPNeed() int { return 4 + 3*(g.Level-1) }

func (g *Game) Choosing() bool { return len(g.Choices) > 0 }

// Hurt reports whether the player is in the brief invulnerable phase after a hit.
func (g *Game) Hurt() bool { return g.invuln > 0 }

func (g *Game) SecondsLeft() int { return max(0, (WinTicks-g.Tick+9)/10) }

// Steer sets the running direction; it stays until Stop or another Steer.
func (g *Game) Steer(dx, dy int) { g.heading = Pos{dx, dy} }

func (g *Game) Stop() { g.heading = Pos{} }

// Step advances the game by one tick.
func (g *Game) Step() {
	if g.Over || g.Choosing() {
		return
	}
	g.Tick++
	g.Hits = g.Hits[:0]
	if g.invuln > 0 {
		g.invuln--
	}

	g.movePlayer()
	g.collectGems()
	g.fire()
	g.moveEnemies()
	g.spawn()
	g.checkLevelUp()

	switch {
	case g.HP <= 0:
		g.Over = true
	case g.Tick >= WinTicks:
		g.Won, g.Over = true, true
	}
}

func (g *Game) enemyAt(p Pos) bool {
	for _, e := range g.Enemies {
		if e.Pos == p {
			return true
		}
	}
	return false
}

func (g *Game) movePlayer() {
	if g.Tick%playerEvery != 0 || g.heading == (Pos{}) {
		return
	}
	np := Pos{g.Player.X + g.heading.X, g.Player.Y + g.heading.Y}
	if np.X < 0 || np.X >= g.W || np.Y < 0 || np.Y >= g.H || g.enemyAt(np) {
		return
	}
	g.Player = np
}

func (g *Game) collectGems() {
	kept := g.Gems[:0]
	for _, gm := range g.Gems {
		if max(abs(gm.X-g.Player.X), abs(gm.Y-g.Player.Y)) <= g.magnet {
			g.XP += gm.Value
		} else {
			kept = append(kept, gm)
		}
	}
	g.Gems = kept
}

// fire shoots the nearest enemies in range.
func (g *Game) fire() {
	g.fireIn--
	if g.fireIn > 0 {
		return
	}

	type target struct{ idx, d2 int }
	var ts []target
	for i, e := range g.Enemies {
		dx, dy := e.X-g.Player.X, e.Y-g.Player.Y
		if d2 := dx*dx + dy*dy; d2 <= g.reach*g.reach {
			ts = append(ts, target{i, d2})
		}
	}
	if len(ts) == 0 {
		g.fireIn = 1 // try again next tick
		return
	}

	slices.SortFunc(ts, func(a, b target) int { return cmp.Compare(a.d2, b.d2) })
	if len(ts) > g.targets {
		ts = ts[:g.targets]
	}

	dead := map[int]bool{}
	for _, t := range ts {
		e := &g.Enemies[t.idx]
		e.HP -= g.dmg
		g.Hits = append(g.Hits, e.Pos)
		if e.HP <= 0 {
			dead[t.idx] = true
		}
	}
	if len(dead) > 0 {
		alive := g.Enemies[:0]
		for i, e := range g.Enemies {
			if dead[i] {
				g.Kills++
				g.Gems = append(g.Gems, Gem{Pos: e.Pos, Value: kinds[e.Kind].xp})
			} else {
				alive = append(alive, e)
			}
		}
		g.Enemies = alive
	}
	g.fireIn = g.fireEvery
}

func (g *Game) hurt(dmg int) {
	if g.invuln > 0 {
		return
	}
	g.HP -= dmg
	g.invuln = hurtPause
}

func (g *Game) moveEnemies() {
	occ := make(map[Pos]bool, len(g.Enemies))
	for _, e := range g.Enemies {
		occ[e.Pos] = true
	}

	for i := range g.Enemies {
		e := &g.Enemies[i]
		e.cool--
		if e.cool > 0 {
			continue
		}
		e.cool = kinds[e.Kind].every

		dx, dy := g.Player.X-e.X, g.Player.Y-e.Y
		if abs(dx)+abs(dy) == 1 { // next to the player: attack
			g.hurt(kinds[e.Kind].dmg)
			continue
		}

		// Step along the longer axis first, then try the other one.
		first, second := Pos{sign(dx), 0}, Pos{0, sign(dy)}
		if abs(dy) > abs(dx) {
			first, second = second, first
		}
		for _, s := range [2]Pos{first, second} {
			if s == (Pos{}) {
				continue
			}
			np := Pos{e.X + s.X, e.Y + s.Y}
			if np == g.Player || occ[np] {
				continue
			}
			delete(occ, e.Pos)
			occ[np] = true
			e.Pos = np
			break
		}
	}
}

func (g *Game) spawn() {
	interval := max(8, 30-g.Tick/60)
	if g.Tick%interval != 0 || len(g.Enemies) >= g.W*g.H/5 {
		return
	}
	for range 1 + g.Tick/900 {
		g.spawnOne()
	}
}

func (g *Game) spawnOne() {
	for try := 0; try < 30; try++ {
		var p Pos
		switch g.rng.IntN(4) {
		case 0:
			p = Pos{g.rng.IntN(g.W), 0}
		case 1:
			p = Pos{g.rng.IntN(g.W), g.H - 1}
		case 2:
			p = Pos{0, g.rng.IntN(g.H)}
		default:
			p = Pos{g.W - 1, g.rng.IntN(g.H)}
		}
		if abs(p.X-g.Player.X)+abs(p.Y-g.Player.Y) < 6 || g.enemyAt(p) {
			continue
		}
		k := g.pickKind()
		g.Enemies = append(g.Enemies, Enemy{
			Pos:  p,
			Kind: k,
			HP:   kinds[k].hp + g.Tick/600, // enemies get tougher over time
			cool: kinds[k].every,
		})
		return
	}
}

func (g *Game) pickKind() Kind {
	sec := g.Tick / 10
	r := g.rng.IntN(100)
	switch {
	case sec < 30:
		return Grunt
	case sec < 60:
		if r < 30 {
			return Runner
		}
		return Grunt
	default:
		switch {
		case r < 20:
			return Tank
		case r < 50:
			return Runner
		}
		return Grunt
	}
}

func (g *Game) checkLevelUp() {
	if g.Choosing() || g.XP < g.XPNeed() {
		return
	}
	g.XP -= g.XPNeed()
	g.Level++
	g.Choices = g.rollChoices()
}

func (g *Game) rollChoices() []Upgrade {
	var pool []Upgrade
	for _, u := range upgrades {
		if u.ok == nil || u.ok(g) {
			pool = append(pool, u)
		}
	}
	g.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool[:min(3, len(pool))]
}

// Choose applies the i-th offered upgrade.
func (g *Game) Choose(i int) {
	if i < 0 || i >= len(g.Choices) {
		return
	}
	g.Choices[i].apply(g)
	g.Choices = nil
	g.checkLevelUp() // in case enough XP is left for another level
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func sign(v int) int {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}
