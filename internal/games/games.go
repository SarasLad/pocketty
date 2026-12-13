// Package games links every playable game into the binary, one sub-package
// per game.
//
// To add a game: create internal/games/<name>/, register it in an init()
// (see CONTRIBUTING.md), then run `go generate ./...`. That rewrites
// imports_gen.go so the game is included.
package games

//go:generate go run ../../tools/genimports
