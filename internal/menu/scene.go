package menu

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	sceneH   = 5
	trackLen = 40 // frames per loop, and the length of the spike track
	playerX  = 6
	maxScene = 36 // must stay below trackLen

	// Length 10, so it divides trackLen and the ground loops seamlessly.
	groundPattern = "__.__,___."
)

// Positions of the spikes along the track.
var spikes = []int{18, 34}

const (
	roleSky = iota
	roleGround
	roleSpike
	rolePlayer
)

var roleStyles = []lipgloss.Style{
	roleSky:    lipgloss.NewStyle().Foreground(lipgloss.Color("#5c6370")),
	roleGround: lipgloss.NewStyle().Foreground(lipgloss.Color("#8a8a8a")),
	roleSpike:  lipgloss.NewStyle().Foreground(lipgloss.Color("#f65e3b")),
	rolePlayer: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#6fcf9f")),
}

type cell struct {
	r    rune
	role int
}

// playerHeight returns how many rows above the ground the player is on a
// given frame: it jumps whenever a spike is about to pass underneath.
func playerHeight(frame int) int {
	for _, p := range spikes {
		f0 := ((p-playerX)%trackLen + trackLen) % trackLen
		d := ((frame-f0)%trackLen+trackLen+trackLen/2)%trackLen - trackLen/2
		switch d {
		case -1, 0, 1:
			return 2
		case -2, 2:
			return 1
		}
	}
	return 0
}

// renderScene draws one frame of the running-robot animation.
func renderScene(frame, w int) string {
	if w > maxScene {
		w = maxScene
	}

	grid := make([][]cell, sceneH)
	for r := range grid {
		grid[r] = make([]cell, w)
		for c := range grid[r] {
			grid[r][c] = cell{' ', roleSky}
		}
	}
	put := func(row, col int, s string, role int) {
		for i, ch := range []rune(s) {
			c := col + i
			if row < 0 || row >= sceneH || c < 0 || c >= w {
				continue
			}
			grid[row][c] = cell{ch, role}
		}
	}

	// Clouds drift at half speed. Period 20, so the loop is seamless.
	clouds := []struct {
		row, at int
		art     string
	}{{0, 12, "~~"}, {1, 3, "~~~"}}
	for _, cl := range clouds {
		start := ((cl.at-frame/2)%20 + 20) % 20
		for col := start - 20; col < w; col += 20 {
			put(cl.row, col, cl.art, roleSky)
		}
	}

	// Ground scrolls left.
	for c := 0; c < w; c++ {
		ch := rune(groundPattern[(c+frame)%len(groundPattern)])
		grid[sceneH-1][c] = cell{ch, roleGround}
	}

	// Spikes scroll left along the track.
	for _, p := range spikes {
		col := ((p-frame)%trackLen + trackLen) % trackLen
		put(sceneH-2, col, "^", roleSpike)
	}

	// The robot.
	h := playerHeight(frame)
	legs := "/ \\"
	switch {
	case h > 0:
		legs = "\\_/"
	case (frame/2)%2 == 1:
		legs = "| |"
	}
	put(sceneH-3-h, playerX-1, "[o]", rolePlayer)
	put(sceneH-2-h, playerX-1, legs, rolePlayer)

	// Turn the grid into styled lines, one style per run of equal roles.
	lines := make([]string, sceneH)
	for r, row := range grid {
		var b strings.Builder
		for start := 0; start < len(row); {
			end := start
			for end < len(row) && row[end].role == row[start].role {
				end++
			}
			run := make([]rune, 0, end-start)
			for _, c := range row[start:end] {
				run = append(run, c.r)
			}
			b.WriteString(roleStyles[row[start].role].Render(string(run)))
			start = end
		}
		lines[r] = b.String()
	}
	return strings.Join(lines, "\n")
}
