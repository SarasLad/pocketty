package orbit

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/registry"
)

func init() {
	registry.Register(registry.Info{
		Name:  "Orbit",
		Order: 70,
		New:   func() tea.Model { return New() },
	})
}
