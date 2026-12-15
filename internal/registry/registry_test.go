package registry

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func noop() tea.Model { return nil }

func TestAllIsSortedByOrderThenName(t *testing.T) {
	games = nil
	Register(Info{Name: "B", Order: 20, New: noop})
	Register(Info{Name: "A", Order: 20, New: noop})
	Register(Info{Name: "C", Order: 10, New: noop})

	var got string
	for _, g := range All() {
		got += g.Name
	}
	if got != "CAB" {
		t.Errorf("order = %q, want CAB", got)
	}
}

func TestDuplicateNamePanics(t *testing.T) {
	games = nil
	Register(Info{Name: "X", New: noop})
	defer func() {
		if recover() == nil {
			t.Error("registering the same name twice should panic")
		}
	}()
	Register(Info{Name: "X", New: noop})
}
