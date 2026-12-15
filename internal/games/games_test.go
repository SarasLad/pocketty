package games_test

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	_ "github.com/SarasLad/pocketty/internal/games"
	"github.com/SarasLad/pocketty/internal/registry"
)

func TestEveryGameSurvivesBasicUse(t *testing.T) {
	all := registry.All()
	if len(all) == 0 {
		t.Fatal("no games registered; did you run go generate ./...?")
	}

	sizes := []tea.WindowSizeMsg{
		{Width: 80, Height: 30},
		{Width: 40, Height: 14},
		{Width: 20, Height: 8},
	}
	keys := []rune{'?', 'a', 'd', 's', 'w', ' ', 'h', 'j', 'k', 'l', 'p', 'x', '1', 'r'}

	for _, info := range all {
		t.Run(info.Name, func(t *testing.T) {
			m := info.New()
			_ = m.Init()
			for _, size := range sizes {
				m, _ = m.Update(size)
				_ = m.View()
				for _, k := range keys {
					m, _ = m.Update(tea.KeyPressMsg{Code: k, Text: string(k)})
					_ = m.View()
				}
			}
		})
	}
}
