package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/cobyism/boo/internal/ghostty"
)

func testOptions() []ghostty.Option {
	keys := []string{
		"font-family", "font-size", "cursor-style", "background",
		"window-padding-x", "keybind", "mystery-option-with-a-rather-long-name",
	}
	opts := make([]ghostty.Option, 0, len(keys))
	for _, k := range keys {
		opts = append(opts, ghostty.Option{
			Key:      k,
			Category: ghostty.CategoryFor(k),
			Default:  "a default value that is long enough to need truncating in narrow lists",
			Defaults: []string{"a default value that is long enough to need truncating in narrow lists"},
			Doc:      "Some documentation sentence. Followed by considerably more detail that runs on for a while to exercise wrapping.",
			Summary:  "Some documentation sentence.",
		})
	}
	return opts
}

func testThemes() []ghostty.Theme {
	return []ghostty.Theme{
		{Name: "Test Dark", Source: "resources"},
		{Name: "Test Light", Source: "resources"},
		{Name: "A Very Long Theme Name That Goes On And On Forever", Source: "resources"},
	}
}

func newTestModel(t *testing.T) Model {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte("theme = \"Test Dark\"\nfont-size = 13\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := ghostty.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return New(testOptions(), testThemes(), cfg, path)
}

func resize(t *testing.T, m Model, w, h int) Model {
	t.Helper()
	mm, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return mm.(Model)
}

func press(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "left":
			msg = tea.KeyMsg{Type: tea.KeyLeft}
		case "right":
			msg = tea.KeyMsg{Type: tea.KeyRight}
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		mm, _ := m.Update(msg)
		m = mm.(Model)
	}
	return m
}

// selectableTabs returns every tab index reachable through the sidebar.
func selectableTabs(m Model) []int {
	var tabs []int
	for _, r := range m.treeRows {
		if !r.isHeader {
			tabs = append(tabs, r.tabIndex)
		}
	}
	return tabs
}

func assertFits(t *testing.T, view string, w, h int, context string) {
	t.Helper()
	if got := lipgloss.Height(view); got > h {
		t.Errorf("%s: view is %d rows tall for a %dx%d terminal", context, got, w, h)
	}
	if got := lipgloss.Width(view); got > w {
		for i, line := range strings.Split(view, "\n") {
			if lw := lipgloss.Width(line); lw > w {
				t.Errorf("%s: line %d is %d cols wide for a %dx%d terminal: %q", context, i+1, lw, w, h, line)
				return
			}
		}
	}
}

// TestViewFitsTerminal renders every tab, both focus states, at a grid of
// terminal sizes and asserts the view never exceeds the terminal. This
// guards the class of bug where a bordered or unclipped block makes the
// view taller/wider than the screen and scrolls content out of sight.
func TestViewFitsTerminal(t *testing.T) {
	base := newTestModel(t)
	for _, w := range []int{40, 46, 60, 72, 80, 100, 140} {
		for _, h := range []int{8, 12, 20, 30, 50} {
			for _, tab := range selectableTabs(base) {
				for _, focus := range []bool{false, true} {
					m := base
					m.currentTab = tab
					m.treeFocusList = focus
					m = resize(t, m, w, h)
					ctx := fmt.Sprintf("tab %d (%s) focus=%v", tab, m.tabs[tab], focus)
					assertFits(t, m.View(), w, h, ctx)
				}
			}
		}
	}
}

// TestDetailViewFits opens an option's detail screen (and its edit state)
// across the same size grid.
func TestDetailViewFits(t *testing.T) {
	base := newTestModel(t)
	for _, w := range []int{40, 80, 140} {
		for _, h := range []int{8, 20, 50} {
			m := resize(t, newTestModelLike(t, base), w, h)
			m.currentTab = 1 // Search All: every option present
			m.treeFocusList = true
			m = press(t, m, "enter")
			if m.screen != screenDetail {
				t.Fatalf("enter on search list did not open detail at %dx%d", w, h)
			}
			assertFits(t, m.View(), w, h, "detail")
			m = press(t, m, "e")
			assertFits(t, m.View(), w, h, "detail editing")
		}
	}
}

// newTestModelLike returns a fresh model with its own temp config so tests
// that save (apply theme, edit values) can't interfere with each other.
func newTestModelLike(t *testing.T, _ Model) Model {
	return newTestModel(t)
}

// TestKeysNeverPanic mashes every key the app handles, on every tab, in
// both focus states. Regression for the out-of-range panic where the
// Themes tab reached activeOptionList (which cannot map the Themes tab
// onto a category list).
func TestKeysNeverPanic(t *testing.T) {
	keys := []string{"down", "up", "right", "enter", "down", "e", "x", "esc", "left", "tab", "/", "f", "esc", "r", "?", "down", "?", "enter", "esc"}
	base := newTestModel(t)
	for _, tab := range selectableTabs(base) {
		for _, focus := range []bool{false, true} {
			m := newTestModel(t)
			m = resize(t, m, 100, 30)
			m.currentTab = tab
			m.treeFocusList = focus
			m = press(t, m, keys...)
			_ = m.View()
		}
	}
}

// TestExpandedHelpFits toggles the "?" full help in every context and
// asserts the view still fits the terminal: the expanded bar is taller and
// its height varies by context, so sizing must track it.
func TestExpandedHelpFits(t *testing.T) {
	base := newTestModel(t)
	for _, w := range []int{40, 80, 140} {
		for _, h := range []int{8, 20, 50} {
			for _, tab := range selectableTabs(base) {
				for _, focus := range []bool{false, true} {
					m := base
					m.currentTab = tab
					m.treeFocusList = focus
					m = resize(t, m, w, h)
					m = press(t, m, "?")
					ctx := fmt.Sprintf("expanded help, tab %d (%s) focus=%v", tab, m.tabs[tab], focus)
					assertFits(t, m.View(), w, h, ctx)
					// focus changes while expanded must re-size too
					m = press(t, m, "enter")
					assertFits(t, m.View(), w, h, ctx+" after enter")
				}
			}
		}
	}
}

// TestThemesListDownArrow is the exact crash report: sidebar to Themes,
// focus the list, press down.
func TestThemesListDownArrow(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	for !m.isThemesTab() {
		m.treeMoveCursor(1)
	}
	m = press(t, m, "enter", "down", "down", "down")
	if !m.isThemesTab() || !m.treeFocusList {
		t.Fatalf("navigation went wrong: tab=%d focus=%v", m.currentTab, m.treeFocusList)
	}
	_ = m.View()
}

func TestApplyThemeMovesCheckmarkAndSaves(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	m.currentTab = len(m.tabs) - 1
	m.treeFocusList = true
	m = press(t, m, "down", "enter") // move off "Test Dark", apply the next theme

	applied := ""
	for _, it := range m.themeList.Items() {
		ti := it.(themeItem)
		if ti.current {
			applied = ti.theme.Name
		}
	}
	if applied == "" || applied == "Test Dark" {
		t.Fatalf("checkmark did not move: still on %q", applied)
	}

	cfg, err := ghostty.Load(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	v, _ := cfg.Get("theme")
	if ghostty.Unquote(v) != applied {
		t.Errorf("config theme = %q; want %q", v, applied)
	}
	// the untouched directive must survive the save
	if fs, _ := cfg.Get("font-size"); fs != "13" {
		t.Errorf("font-size lost on theme save: %q", fs)
	}
}

func TestTreeCursorSkipsHeadersAndWraps(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	tabs := selectableTabs(m)

	seen := []int{m.currentTab}
	for range tabs {
		m = press(t, m, "down")
		seen = append(seen, m.currentTab)
	}
	if seen[len(seen)-1] != seen[0] {
		t.Errorf("down through all rows should wrap back to start: %v", seen)
	}
	for _, tab := range seen {
		for _, r := range m.treeRows {
			if !r.isHeader && r.tabIndex == tab {
				goto ok
			}
		}
		t.Errorf("cursor landed on non-selectable tab %d", tab)
	ok:
	}
}
