package ui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/cobyism/boo/internal/ghostty"
)

type themeItem struct {
	theme   ghostty.Theme
	current bool
}

func (i themeItem) FilterValue() string { return i.theme.Name }

type themeDelegate struct{}

func (d themeDelegate) Height() int                             { return 1 }
func (d themeDelegate) Spacing() int                            { return 0 }
func (d themeDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d themeDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	it, ok := listItem.(themeItem)
	if !ok {
		return
	}
	selected := index == m.Index()

	ks := keyStyle
	if selected {
		ks = keySelectedStyle
	}
	name := it.theme.Name
	if it.current {
		name += "  ✓"
	}
	row := ks.Render(" " + name + " ")
	// Every ghostty install bundles its themes as "resources", so that
	// label is noise; only non-bundled sources (user themes) are worth
	// flagging, since a user theme shadows a bundled one of the same name.
	if it.theme.Source != "" && it.theme.Source != "resources" {
		row += "  " + descStyle.Render(it.theme.Source)
	}
	fmt.Fprint(w, ansi.Truncate(row, m.Width(), "…"))
}
