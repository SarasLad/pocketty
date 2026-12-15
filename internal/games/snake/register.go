package snake

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/registry"
)

func init() {
	registry.Register(registry.Info{
		Name:  "Snake",
		Order: 20,
		New:   func() tea.Model { return New() },
	})
}
