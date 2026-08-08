package ui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

// newHelpModel builds the help bubble styled to match boo's palette.
func newHelpModel() help.Model {
	h := help.New()
	h.Styles.ShortKey = lipgloss.NewStyle().Foreground(colorFg).Bold(true)
	h.Styles.ShortDesc = lipgloss.NewStyle().Foreground(colorMuted)
	h.Styles.ShortSeparator = lipgloss.NewStyle().Foreground(colorBorderDim)
	h.Styles.FullKey = h.Styles.ShortKey
	h.Styles.FullDesc = h.Styles.ShortDesc
	h.Styles.FullSeparator = h.Styles.ShortSeparator
	return h
}

// Key bindings, declared once with their help text so the handlers
// (key.Matches) and the help bar (help.Model) can never drift apart.
var (
	keyUp   = key.NewBinding(key.WithKeys("up", "k"))
	keyDown = key.NewBinding(key.WithKeys("down", "j"))
	// keyNavigate and keyPage exist only for help display (a binding with
	// no keys is treated as disabled and hidden by help.Model), standing
	// in for keyUp/keyDown and bubbles/list's own paging keys.
	keyNavigate = key.NewBinding(key.WithKeys("up", "down", "k", "j"), key.WithHelp("↑/↓", "navigate"))
	keyPage     = key.NewBinding(key.WithKeys("pgup", "pgdown"), key.WithHelp("←/→", "page"))

	keyOpenList = key.NewBinding(key.WithKeys("right", "l", "enter", "tab"), key.WithHelp("→/enter", "open list"))
	keyBack     = key.NewBinding(key.WithKeys("esc", "left"), key.WithHelp("esc/←", "back to sidebar"))
	keyFilter   = key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter"))

	keyViewEdit   = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "view + edit"))
	keyApplyTheme = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "apply theme"))

	keyScrollDocs = key.NewBinding(key.WithKeys("up", "down", "k", "j"), key.WithHelp("↑/↓", "scroll docs"))
	keyEdit       = key.NewBinding(key.WithKeys("e", "enter"), key.WithHelp("e/enter", "edit value"))
	keyReset      = key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "reset to default"))
	keyDetailBack = key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back"))

	keySave   = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "save"))
	keyCancel = key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel"))

	keyHelp = key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help"))
	keyQuit = key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit"))
)

// helpContext adapts a per-screen set of bindings to help.Model's key.Map.
type helpContext struct {
	short []key.Binding
	full  [][]key.Binding
}

func (h helpContext) ShortHelp() []key.Binding  { return h.short }
func (h helpContext) FullHelp() [][]key.Binding { return h.full }

// helpBindings returns the bindings relevant to the current focus, for the
// help bar to render.
func (m Model) helpBindings() helpContext {
	switch {
	case m.screen == screenDetail && m.editing:
		return helpContext{
			short: []key.Binding{keySave, keyCancel},
			full:  [][]key.Binding{{keySave, keyCancel}},
		}
	case m.screen == screenDetail:
		return helpContext{
			short: []key.Binding{keyScrollDocs, keyEdit, keyReset, keyDetailBack, keyHelp},
			full: [][]key.Binding{
				{keyScrollDocs, keyEdit, keyReset},
				{keyDetailBack, keyHelp, keyQuit},
			},
		}
	case m.isFiltering():
		return helpContext{
			short: []key.Binding{key.NewBinding(key.WithHelp("enter", "apply filter")), keyCancel},
			full:  [][]key.Binding{{keyCancel}},
		}
	case m.treeFocusList && m.isThemesTab():
		return helpContext{
			short: []key.Binding{keyNavigate, keyFilter, keyApplyTheme, keyBack, keyHelp},
			full: [][]key.Binding{
				{keyNavigate, keyPage, keyFilter},
				{keyApplyTheme, keyBack},
				{keyHelp, keyQuit},
			},
		}
	case m.treeFocusList:
		return helpContext{
			short: []key.Binding{keyNavigate, keyFilter, keyViewEdit, keyBack, keyHelp},
			full: [][]key.Binding{
				{keyNavigate, keyPage, keyFilter},
				{keyViewEdit, keyBack},
				{keyHelp, keyQuit},
			},
		}
	default: // sidebar
		return helpContext{
			short: []key.Binding{keyNavigate, keyOpenList, keyHelp, keyQuit},
			full: [][]key.Binding{
				{keyNavigate, keyOpenList},
				{keyHelp, keyQuit},
			},
		}
	}
}

// isFiltering reports whether the focused list is in active filter-entry
// mode, during which printable keys must reach the filter input untouched.
func (m Model) isFiltering() bool {
	if m.screen != screenList || !m.treeFocusList {
		return false
	}
	if m.isThemesTab() {
		return m.themeList.FilterState() == list.Filtering
	}
	return m.activeOptionList().FilterState() == list.Filtering
}
