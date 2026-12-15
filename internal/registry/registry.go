// Package registry is where games announce themselves to the menu.
package registry

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type Info struct {
	Name  string           // shown in the menu
	Order int              // menu position, lowest first (use gaps of 10)
	New   func() tea.Model // starts a fresh game
}

var games []Info

// Register adds a game. Games call it from an init() function.
func Register(i Info) {
	if i.Name == "" || i.New == nil {
		panic("registry: a game needs a Name and a New func")
	}
	for _, g := range games {
		if g.Name == i.Name {
			panic(fmt.Sprintf("registry: duplicate game %q", i.Name))
		}
	}
	games = append(games, i)
}

// All returns every registered game in menu order.
func All() []Info {
	out := slices.Clone(games)
	slices.SortStableFunc(out, func(a, b Info) int {
		if c := cmp.Compare(a.Order, b.Order); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

func Lookup(name string) (Info, bool) {
	for _, g := range games {
		if g.Name == name {
			return g, true
		}
	}
	return Info{}, false
}
