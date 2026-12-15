package breach

import (
	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/registry"
)

func init() {
	registry.Register(registry.Info{
		Name:  "Breach",
		Order: 40,
		New:   func() tea.Model { return New() },
	})
}
