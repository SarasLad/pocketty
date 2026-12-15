package game2048

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/registry"
)

func init() {
	registry.Register(registry.Info{
		Name:  "2048",
		Order: 10,
		New:   func() tea.Model { return New() },
	})
}
