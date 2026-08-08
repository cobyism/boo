package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/cobyism/boo/internal/ghostty"
)

// optionItem adapts a ghostty.Option (plus the user's current override, if
// any) to bubbles/list.Item.
type optionItem struct {
	opt        ghostty.Option
	current    string
	overridden bool
}

func (i optionItem) FilterValue() string {
	return i.opt.Key + " " + i.opt.Summary + " " + i.opt.Category
}

func (i optionItem) displayValue() string {
	if i.overridden {
		return i.current
	}
	return i.opt.Default
}

// optionDelegate renders option list rows. When showCategory is set (used
// by the all-options search list, which mixes categories together) each
// row's second line is prefixed with the option's category so results
// stay identifiable outside their normal tab.
type optionDelegate struct {
	showCategory bool
}

func (d optionDelegate) Height() int                             { return 2 }
func (d optionDelegate) Spacing() int                            { return 1 }
func (d optionDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d optionDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	it, ok := listItem.(optionItem)
	if !ok {
		return
	}
	selected := index == m.Index()

	ks := keyStyle
	if selected {
		ks = keySelectedStyle
	}
	key := ks.Render(" " + it.opt.Key + " ")

	val := it.displayValue()
	if val == "" {
		val = "(empty)"
	}
	val = truncate(val, 40)
	vs := valueDefaultStyle
	badge := ""
	if it.overridden {
		vs = valueSetStyle
		badge = badgeSetStyle.Render("set")
	}
	line1 := lipgloss.JoinHorizontal(lipgloss.Top, key, "  ", vs.Render(val), " ", badge)

	desc := truncate(it.opt.Summary, 90)
	line2 := "   " + descStyle.Render(desc)
	if d.showCategory {
		line2 += descStyle.Render("  ·  " + it.opt.Category)
	}

	if lw := m.Width(); lw > 0 {
		line1 = ansi.Truncate(line1, lw, "…")
		line2 = ansi.Truncate(line2, lw, "…")
	}
	fmt.Fprintln(w, line1)
	fmt.Fprint(w, line2)
}

func truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}
