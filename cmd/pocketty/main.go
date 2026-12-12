package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/SarasLad/pocketty/internal/menu"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Printf("pocketty %s\n", version)
		return
	}
	if _, err := tea.NewProgram(menu.New()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}