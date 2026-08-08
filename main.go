// Command boo is a terminal UI for browsing and editing Ghostty
// (https://ghostty.org) configuration options and themes.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/cobyism/boo/internal/ghostty"
	"github.com/cobyism/boo/internal/ui"
)

// version is set at build time via -ldflags "-X main.version=...", e.g. by
// the release workflow's goreleaser build. Local `go build` leaves it at
// "dev".
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Println("boo", version)
		return
	}

	if _, err := ghostty.BinaryPath(); err != nil {
		fmt.Fprintln(os.Stderr, "boo: could not find the ghostty binary — is Ghostty installed?")
		os.Exit(1)
	}

	opts, err := ghostty.Options()
	if err != nil {
		fmt.Fprintf(os.Stderr, "boo: failed to load ghostty config reference: %v\n", err)
		os.Exit(1)
	}

	themes, err := ghostty.Themes()
	if err != nil {
		fmt.Fprintf(os.Stderr, "boo: failed to load ghostty themes: %v\n", err)
		os.Exit(1)
	}

	path, _ := ghostty.ConfigPath()
	if path == "" {
		fmt.Fprintln(os.Stderr, "boo: could not determine ghostty config path")
		os.Exit(1)
	}
	cfg, err := ghostty.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "boo: failed to load config at %s: %v\n", path, err)
		os.Exit(1)
	}

	m := ui.New(opts, themes, cfg, path)
	if _, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "boo: %v\n", err)
		os.Exit(1)
	}
}
