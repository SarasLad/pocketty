package minesweeper

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/registry"
)

func init() {
	registry.Register(registry.Info{
		Name:  "Minesweeper",
		Order: 30,
		New:   func() tea.Model { return New() },
	})
}
