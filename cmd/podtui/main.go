package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/maazghani/podtui/internal/ui"
)

const version = "0.1.0"

func main() {
	demo := flag.Bool("demo", false, "run with built-in sample data")
	podmanBin := flag.String("podman", "podman", "path to the podman executable")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("podtui %s\n", version)
		return
	}

	model := ui.New(ui.Options{
		Version:   version,
		Podman:    *podmanBin,
		DemoOnly:  *demo,
		AltScreen: true,
	})

	program := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "podtui: %v\n", err)
		os.Exit(1)
	}
}
