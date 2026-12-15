# Contributing to pocketty

Thanks for helping out! Fork the repo, create a branch, make your change and open a pull request.

## Before you push

```bash
go generate ./...
gofmt -l .        # should print nothing
go vet ./...
go test ./...
```

CI runs the same checks. One change per PR, please.

## Project layout

```
cmd/pocketty/        program entry point
internal/app/        switches between the menu and a running game
internal/menu/       animated main menu
internal/registry/   how games announce themselves
internal/games/      one sub-package per game
internal/ui/         shared styles and helpers
internal/gfx/        pixel canvas (half-block graphics) for games that want it
tools/genimports/    generator that links the games into the binary
```

## Adding a game

1. Create `internal/games/<name>/`. The package name should match the folder.
2. Write the game as a [Bubble Tea](https://github.com/charmbracelet/bubbletea) model. Keep the rules in plain Go with unit tests, separate from the screen code.
3. Register it in a `register.go` file:

   ```go
   package mygame

   import (
   	tea "charm.land/bubbletea/v2"
   	"github.com/SarasLad/pocketty/internal/registry"
   )

   func init() {
   	registry.Register(registry.Info{
   		Name:  "My Game",
   		Order: 60, // menu position; existing games use 10, 20, 30...
   		New:   func() tea.Model { return New() },
   	})
   }
   ```

4. Run `go generate ./...` and commit the changed `internal/games/imports_gen.go`. Don't edit that file by hand.

### Game guidelines

- **Quitting:** `q` and `esc` should return to the menu by returning `game.BackMsg{}` from `internal/game`. `ctrl+c` quits the program.
- **Small screens:** handle `tea.WindowSizeMsg` and stay playable at about 40 columns by 14 rows (a phone terminal). Use `ui.Center` to centre your layout.
- **Keys:** terminals only report key presses, never releases, so don't rely on holding a key. Support arrows, hjkl and wasd where it makes sense.
- **How to play:** new games that aren't already well known need a how-to-play screen (see `ui.HowTo`) and a `?` key to reopen it.
- **Tests:** unit-test your game logic. A shared smoke test already plays every registered game and renders it at several sizes.
- **Style:** use the shared styles in `internal/ui` so the games feel consistent.

## Reporting bugs

Please include your terminal, its size, and how to reproduce the problem.