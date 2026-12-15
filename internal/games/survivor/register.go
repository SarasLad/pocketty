package survivor

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/registry"
)

func init() {
	registry.Register(registry.Info{
		Name:  "Survivor",
		Order: 50,
		New:   func() tea.Model { return New() },
	})
}
