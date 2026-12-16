package apex

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/registry"
)

func init() {
	registry.Register(registry.Info{
		Name:  "Apex",
		Order: 60,
		New:   func() tea.Model { return New() },
	})
}
