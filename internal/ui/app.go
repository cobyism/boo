// Package ui implements the boo terminal UI: a bubbletea program for
// browsing and editing ghostty configuration options and themes.
package ui

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/cobyism/boo/internal/ghostty"
)

type screen int

const (
	screenList screen = iota
	screenDetail
)

const sidebarWidth = 24

// categoryOffset is how many synthetic tabs (Quick Access, Search All)
// precede the real categories in Model.tabs, so currentTab can be mapped
// back onto Model.optionLists.
const categoryOffset = 2

// treeRow is one line of the sidebar: either a non-selectable group
// heading or a selectable entry (a category, Quick Access, Search All, or
// Themes) that maps to an index into Model.tabs.
type treeRow struct {
	label    string
	isHeader bool
	tabIndex int // valid when !isHeader; index into Model.tabs
}

// Model is the root bubbletea model for boo.
type Model struct {
	cfg        *ghostty.Config
	configPath string

	screen screen
	width  int
	height int

	tabs        []string // "Quick Access", "Search All", categories..., "Themes"
	currentTab  int
	optionLists []list.Model // one per real category; index via categoryIndex()
	themeList   list.Model

	quickAccessList list.Model // curated, commonly-tweaked settings
	searchList      list.Model // every option, flattened, across categories

	treeRows      []treeRow
	treeFocusList bool // false = sidebar has focus, true = the option/theme list does

	bodyHeight int // rows available for list/sidebar content, set by applySizes

	themeColorCache map[string]*ghostty.ThemeColors

	detailOpt optionItem
	viewport  viewport.Model
	input     textinput.Model
	editing   bool

	help help.Model // bottom help bar; "?" expands it

	status    string
	statusErr bool
	statusAt  time.Time
}

// New builds the initial model from live ghostty data.
func New(opts []ghostty.Option, themes []ghostty.Theme, cfg *ghostty.Config, configPath string) Model {
	currentThemeRaw, _ := cfg.Get("theme")
	currentTheme := ghostty.Unquote(currentThemeRaw)

	optsByKey := make(map[string]ghostty.Option, len(opts))
	for _, o := range opts {
		optsByKey[o.Key] = o
	}

	categories := ghostty.Categories()
	optsByCategory := make(map[string][]ghostty.Option, len(categories))
	for _, o := range opts {
		if o.Key == "theme" {
			continue // has its own dedicated Themes tab
		}
		optsByCategory[o.Category] = append(optsByCategory[o.Category], o)
	}

	// Align the list chrome to a single left edge: item text starts at
	// column 1 (the delegates render a 1-space lead), so pull the title
	// bar's chip to column 0 (its own 1-col padding lands the text at 1)
	// and bring the status line, pager dots, and empty-list message in
	// from bubbles' default 2-col indent to 1.
	alignListChrome := func(l *list.Model) {
		l.Styles.TitleBar = l.Styles.TitleBar.PaddingLeft(0)
		l.Styles.StatusBar = l.Styles.StatusBar.PaddingLeft(1)
		l.Styles.PaginationStyle = l.Styles.PaginationStyle.PaddingLeft(1)
		l.Styles.NoItems = l.Styles.NoItems.PaddingLeft(1)
	}

	newOptionList := func(title string, catOpts []ghostty.Option, showCategory bool) list.Model {
		items := make([]list.Item, 0, len(catOpts))
		for _, o := range catOpts {
			v, found := cfg.Get(o.Key)
			items = append(items, optionItem{opt: o, current: v, overridden: found})
		}
		l := list.New(items, optionDelegate{showCategory: showCategory}, 0, 0)
		l.Title = title
		l.Styles.Title = titleBarStyle
		l.SetStatusBarItemName("option", "options")
		l.SetShowHelp(false)
		alignListChrome(&l)
		return l
	}

	optionLists := make([]list.Model, len(categories))
	for i, cat := range categories {
		optionLists[i] = newOptionList(cat, optsByCategory[cat], false)
	}

	quickOpts := make([]ghostty.Option, 0, len(ghostty.QuickAccessKeys()))
	for _, k := range ghostty.QuickAccessKeys() {
		if o, ok := optsByKey[k]; ok {
			quickOpts = append(quickOpts, o)
		}
	}
	quickAccessList := newOptionList("Quick Access", quickOpts, true)

	allOpts := make([]ghostty.Option, 0, len(opts))
	for _, o := range opts {
		if o.Key == "theme" {
			continue
		}
		allOpts = append(allOpts, o)
	}
	sort.SliceStable(allOpts, func(i, j int) bool { return allOpts[i].Key < allOpts[j].Key })
	searchList := newOptionList("Search All", allOpts, true)

	themeItems := make([]list.Item, 0, len(themes))
	for _, t := range themes {
		themeItems = append(themeItems, themeItem{theme: t, current: t.Name == currentTheme})
	}
	sort.SliceStable(themeItems, func(i, j int) bool {
		ti, tj := themeItems[i].(themeItem), themeItems[j].(themeItem)
		if ti.current != tj.current {
			return ti.current
		}
		return ti.theme.Name < tj.theme.Name
	})

	tl := list.New(themeItems, themeDelegate{}, 0, 0)
	tl.Title = "Theme"
	tl.Styles.Title = titleBarStyle
	tl.SetStatusBarItemName("theme", "themes")
	tl.SetShowHelp(false)
	alignListChrome(&tl)

	ti := textinput.New()
	ti.Prompt = "› "
	ti.PromptStyle = inputLabelStyle
	ti.CharLimit = 0

	tabs := append([]string{"Quick Access", "Search All"}, categories...)
	tabs = append(tabs, "Themes")

	return Model{
		cfg:             cfg,
		configPath:      configPath,
		screen:          screenList,
		tabs:            tabs,
		optionLists:     optionLists,
		themeList:       tl,
		quickAccessList: quickAccessList,
		searchList:      searchList,
		treeRows:        buildTreeRows(tabs),
		themeColorCache: make(map[string]*ghostty.ThemeColors),
		viewport:        viewport.New(0, 0),
		input:           ti,
		help:            newHelpModel(),
	}
}

func buildTreeRows(tabs []string) []treeRow {
	catIndex := make(map[string]int, len(tabs))
	for i, t := range tabs {
		catIndex[t] = i
	}

	var rows []treeRow
	rows = append(rows, treeRow{label: "Quick Access", isHeader: true})
	rows = append(rows, treeRow{label: "  Quick Access", tabIndex: catIndex["Quick Access"]})
	rows = append(rows, treeRow{label: "Search", isHeader: true})
	rows = append(rows, treeRow{label: "  Search All", tabIndex: catIndex["Search All"]})

	for _, g := range ghostty.Groups() {
		cats := ghostty.CategoriesInGroup(g)
		if len(cats) == 0 {
			continue
		}
		rows = append(rows, treeRow{label: g, isHeader: true})
		// Theme is a synthetic category (not in ghostty.Categories()), so it
		// rides at the top of Appearance rather than through the cats loop.
		if g == "Appearance" {
			rows = append(rows, treeRow{label: "  Theme", tabIndex: catIndex["Themes"]})
		}
		for _, c := range cats {
			rows = append(rows, treeRow{label: "  " + c, tabIndex: catIndex[c]})
		}
	}
	return rows
}

func (m Model) isQuickAccessTab() bool { return m.currentTab == 0 }
func (m Model) isSearchTab() bool      { return m.currentTab == 1 }
func (m Model) isThemesTab() bool      { return m.currentTab == len(m.tabs)-1 }
func (m Model) categoryIndex() int     { return m.currentTab - categoryOffset }

// activeOptionList returns whichever list is showing for the current tab.
// Must not be called when isThemesTab() is true.
func (m Model) activeOptionList() list.Model {
	switch {
	case m.isQuickAccessTab():
		return m.quickAccessList
	case m.isSearchTab():
		return m.searchList
	default:
		return m.optionLists[m.categoryIndex()]
	}
}

func (m *Model) setActiveOptionList(l list.Model) {
	switch {
	case m.isQuickAccessTab():
		m.quickAccessList = l
	case m.isSearchTab():
		m.searchList = l
	default:
		m.optionLists[m.categoryIndex()] = l
	}
}

func (m Model) Init() tea.Cmd { return tea.SetWindowTitle("boo · Ghostty config") }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.applySizes()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case reloadResultMsg:
		if msg.err == nil {
			m.setStatus(m.status+"  ·  reloaded", m.statusErr)
		}
		return m, nil
	}

	// Forward everything else (filter-match results, spinner ticks, cursor
	// blinks, ...) to whichever component is currently active, so async
	// commands they issued on a previous Update actually get delivered.
	var cmd tea.Cmd
	switch m.screen {
	case screenList:
		if m.isThemesTab() {
			m.themeList, cmd = m.themeList.Update(msg)
		} else {
			l := m.activeOptionList()
			l, cmd = l.Update(msg)
			m.setActiveOptionList(l)
		}
	case screenDetail:
		if m.editing {
			m.input, cmd = m.input.Update(msg)
		} else {
			m.viewport, cmd = m.viewport.Update(msg)
		}
	}
	return m, cmd
}

// applySizes recomputes list/sidebar/viewport dimensions. Must be called
// whenever width or height changes.
func (m *Model) applySizes() {
	// The help bar is one row collapsed but several when expanded with "?",
	// so its height must be measured, not assumed.
	m.help.Width = max(m.width-2, 0)
	helpH := lipgloss.Height(m.renderHelp())
	listH := m.height - m.headerRows() - helpH
	if listH < 0 {
		listH = 0
	}
	m.bodyHeight = listH

	bodyWidth := m.contentWidth()
	contentListH := m.contentHeight()

	for i := range m.optionLists {
		m.optionLists[i].SetSize(bodyWidth, contentListH)
	}
	m.quickAccessList.SetSize(bodyWidth, contentListH)
	m.searchList.SetSize(bodyWidth, contentListH)
	m.themeList.SetSize(bodyWidth-themePreviewWidth(bodyWidth), contentListH)
	m.viewport.Width = max(m.width-4, 0)
	// detailHeaderRows (value line + optional hint/note lines mined from
	// docs + trailing blank) and the panel border vary in height per
	// option, so they're measured rather than assumed; detailSafetyMargin
	// preserves the slack the layout already had before hint/note lines
	// existed (2 rows beyond header+border for a hint-less, note-less
	// option, i.e. the original hardcoded "listH-6").
	const detailSafetyMargin = 2
	m.viewport.Height = max(listH-m.detailHeaderRows()-panelBorderStyle.GetVerticalFrameSize()-detailSafetyMargin, 0)
	// Bound the edit field so long values scroll horizontally inside it
	// instead of overflowing the row ("new value:" label + prompt ≈ 16).
	m.input.Width = max(m.width-16, 5)
}

// canShowSidebar reports whether the terminal is large enough to draw the
// sidebar and a bordered content pane beside it. Below this, both are
// dropped and content fills the full, unbordered body: bubbles/list's own
// title/status/pagination chrome has a height floor list.SetSize can't
// shrink below, and at small enough heights that floor alone can exceed
// what's left after the border's frame, overflowing the terminal.
func (m Model) canShowSidebar() bool {
	if m.width-sidebarWidth-contentBorderStyle.GetHorizontalFrameSize() < 20 {
		return false
	}
	return m.bodyHeight-contentBorderStyle.GetVerticalFrameSize() >= 6
}

// contentWidth is the width available to the content pane's actual list
// rows: the full terminal width, minus the sidebar column and the content
// pane's own border/padding frame, when there's room for both.
func (m Model) contentWidth() int {
	if !m.canShowSidebar() {
		return m.width
	}
	return m.width - sidebarWidth - contentBorderStyle.GetHorizontalFrameSize()
}

// contentHeight is contentWidth's vertical counterpart: bodyHeight minus
// the content pane's border frame, when it's shown at all.
func (m Model) contentHeight() int {
	if !m.canShowSidebar() {
		return m.bodyHeight
	}
	return max(m.bodyHeight-contentBorderStyle.GetVerticalFrameSize(), 0)
}

// paneBorderColor highlights whichever pane currently has keyboard focus,
// so focus is legible at a glance instead of only through the (subtler)
// sidebar row styling.
func (m Model) paneBorderColor(focused bool) lipgloss.Color {
	if focused {
		return colorAccent
	}
	return colorBorderDim
}

func (m Model) headerRows() int {
	rows := 1 // app header (title + config path)
	if m.screen == screenDetail {
		rows++ // breadcrumb
	}
	return rows
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if !m.editing && !m.isFiltering() && key.Matches(msg, keyHelp) {
		m.help.ShowAll = !m.help.ShowAll
		m.applySizes()
		return m, nil
	}
	var (
		next tea.Model = m
		cmd  tea.Cmd
	)
	switch m.screen {
	case screenList:
		next, cmd = m.handleTreeKey(msg)
	case screenDetail:
		next, cmd = m.handleDetailKey(msg)
	}
	// While the help bar is expanded its height varies with context (which
	// bindings apply), so any key that may have moved focus re-sizes.
	if nm, ok := next.(Model); ok && nm.help.ShowAll {
		nm.applySizes()
		return nm, cmd
	}
	return next, cmd
}

func (m Model) handleTreeKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.treeFocusList {
		if m.isThemesTab() {
			return m.handleThemesListKey(msg)
		}
		return m.handleOptionsListKey(msg)
	}

	switch {
	case key.Matches(msg, keyQuit):
		return m, tea.Quit
	case key.Matches(msg, keyUp):
		m.treeMoveCursor(-1)
		return m, nil
	case key.Matches(msg, keyDown):
		m.treeMoveCursor(1)
		return m, nil
	case key.Matches(msg, keyOpenList):
		m.treeFocusList = true
		return m, nil
	}
	return m, nil
}

func (m Model) handleThemesListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.themeList.FilterState() == list.Filtering {
		var cmd tea.Cmd
		m.themeList, cmd = m.themeList.Update(msg)
		return m, cmd
	}
	switch {
	case key.Matches(msg, keyQuit):
		return m, tea.Quit
	case key.Matches(msg, keyBack):
		m.treeFocusList = false
		return m, nil
	case key.Matches(msg, keyApplyTheme):
		return m.activateSelection()
	}
	var cmd tea.Cmd
	m.themeList, cmd = m.themeList.Update(msg)
	return m, cmd
}

func (m Model) handleOptionsListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	activeList := m.activeOptionList()
	if activeList.FilterState() == list.Filtering {
		var cmd tea.Cmd
		activeList, cmd = activeList.Update(msg)
		m.setActiveOptionList(activeList)
		return m, cmd
	}
	switch {
	case key.Matches(msg, keyQuit):
		return m, tea.Quit
	case key.Matches(msg, keyBack):
		m.treeFocusList = false
		return m, nil
	case key.Matches(msg, keyViewEdit):
		return m.activateSelection()
	}
	var cmd tea.Cmd
	activeList, cmd = activeList.Update(msg)
	m.setActiveOptionList(activeList)
	return m, cmd
}

// treeMoveCursor moves currentTab to the next/previous selectable row in
// the sidebar tree, skipping group headings.
func (m *Model) treeMoveCursor(delta int) {
	n := len(m.treeRows)
	if n == 0 {
		return
	}
	idx := m.treeRowIndexForTab(m.currentTab)
	for steps := 0; steps < n; steps++ {
		idx = (idx + delta + n) % n
		if !m.treeRows[idx].isHeader {
			m.currentTab = m.treeRows[idx].tabIndex
			return
		}
	}
}

func (m Model) treeRowIndexForTab(tab int) int {
	for i, r := range m.treeRows {
		if !r.isHeader && r.tabIndex == tab {
			return i
		}
	}
	return 0
}

func (m *Model) applyTheme(name string) {
	m.cfg.Set("theme", quoteIfNeeded(name))
	if err := m.cfg.Save(); err != nil {
		m.setStatus(fmt.Sprintf("failed to save: %v", err), true)
		return
	}
	items := m.themeList.Items()
	newItems := make([]list.Item, len(items))
	for i, it := range items {
		ti := it.(themeItem)
		ti.current = ti.theme.Name == name
		newItems[i] = ti
	}
	m.themeList.SetItems(newItems)
	m.setStatus(fmt.Sprintf("theme set to %q", name), false)
}

// reloadResultMsg reports whether a running Ghostty instance accepted the
// reload-config request triggered after a save.
type reloadResultMsg struct{ err error }

// reloadConfigCmd asks Ghostty to reload its config (see
// ghostty.ReloadConfig) without blocking the update loop. Failure is
// expected and silent whenever Ghostty has no window open to target, so
// it's only surfaced as a status update on success.
func reloadConfigCmd() tea.Cmd {
	return func() tea.Msg {
		return reloadResultMsg{err: ghostty.ReloadConfig()}
	}
}

func (m *Model) openDetail(it optionItem) {
	m.detailOpt = it
	m.screen = screenDetail
	m.editing = false
	// The hint/note lines below depend on this option's docs, so the
	// viewport's share of the available height can change per-option.
	m.applySizes()
	m.viewport.SetContent(wrapDoc(it.opt.Doc, m.viewport.Width))
	m.viewport.GotoTop()
}

func (m Model) handleDetailKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.editing {
		switch {
		case key.Matches(msg, keyCancel):
			m.editing = false
			m.input.Blur()
			return m, nil
		case key.Matches(msg, keySave):
			val := m.input.Value()
			m.cfg.Set(m.detailOpt.opt.Key, val)
			if err := m.cfg.Save(); err != nil {
				m.setStatus(fmt.Sprintf("failed to save: %v", err), true)
			} else {
				m.detailOpt.current = val
				m.detailOpt.overridden = true
				m.syncOptionItem()
				m.setStatus(fmt.Sprintf("%s = %s (saved)", m.detailOpt.opt.Key, val), false)
			}
			m.editing = false
			m.input.Blur()
			return m, nil
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	switch {
	case key.Matches(msg, keyQuit):
		return m, tea.Quit
	case key.Matches(msg, keyDetailBack):
		m.screen = screenList
		return m, nil
	case key.Matches(msg, keyEdit):
		m.editing = true
		val := m.detailOpt.current
		if !m.detailOpt.overridden {
			val = m.detailOpt.opt.Default
		}
		m.input.SetValue(val)
		m.input.CursorEnd()
		m.input.Focus()
		return m, textinput.Blink
	case key.Matches(msg, keyReset):
		if m.detailOpt.overridden {
			m.cfg.Unset(m.detailOpt.opt.Key)
			if err := m.cfg.Save(); err != nil {
				m.setStatus(fmt.Sprintf("failed to save: %v", err), true)
			} else {
				m.detailOpt.overridden = false
				m.detailOpt.current = ""
				m.syncOptionItem()
				m.setStatus(fmt.Sprintf("%s reset to default", m.detailOpt.opt.Key), false)
			}
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// syncOptionItem writes m.detailOpt back into every list it appears in (its
// category list, the Quick Access list if curated, and the flattened
// search list) so edits are reflected immediately everywhere, regardless
// of which list was used to open it.
func (m *Model) syncOptionItem() {
	sync := func(l list.Model) {
		items := l.Items()
		for i, it := range items {
			if oi, ok := it.(optionItem); ok && oi.opt.Key == m.detailOpt.opt.Key {
				items[i] = m.detailOpt
				l.SetItems(items)
				return
			}
		}
	}
	for ci := range m.optionLists {
		sync(m.optionLists[ci])
	}
	sync(m.quickAccessList)
	sync(m.searchList)
}

func (m *Model) setStatus(s string, isErr bool) {
	m.status = s
	m.statusErr = isErr
	m.statusAt = time.Now()
}

func quoteIfNeeded(s string) string {
	needsQuote := false
	for _, r := range s {
		if r == ' ' {
			needsQuote = true
			break
		}
	}
	if !needsQuote {
		return s
	}
	return `"` + s + `"`
}

func (m Model) View() string {
	var body string
	switch m.screen {
	case screenList:
		body = m.renderTreeBody()
	case screenDetail:
		body = m.detailView()
	}

	// bubbles/list won't shrink below its own chrome floor, so on very
	// short terminals the body can exceed its budget; clip it rather than
	// letting it push the help bar off screen.
	body = clampRows(body, m.bodyHeight)

	help := m.renderHelp()
	appHeader := m.renderAppHeader()
	view := lipgloss.JoinVertical(lipgloss.Left, appHeader, body, help)
	if m.screen == screenDetail {
		view = lipgloss.JoinVertical(lipgloss.Left, appHeader, m.renderHeader(), body, help)
	}
	return m.clampBlock(view)
}

// clampRows truncates a block to at most maxRows lines.
func clampRows(s string, maxRows int) string {
	if maxRows < 1 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= maxRows {
		return s
	}
	return strings.Join(lines[:maxRows], "\n")
}

// clampBlock truncates every line of the composed view to the terminal
// width. Components size themselves, but a few (bubbles' list title bar
// among them) can render slightly wide at narrow widths; one wide line
// would otherwise force the terminal to wrap and break the whole layout.
func (m Model) clampBlock(s string) string {
	if m.width <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if lipgloss.Width(l) > m.width {
			lines[i] = ansi.Truncate(l, m.width, "…")
		}
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderTreeBody() string {
	var content string
	if m.isThemesTab() {
		content = m.themesBody(m.contentWidth(), m.contentHeight())
	} else {
		content = m.activeOptionList().View()
	}
	// When contentWidth fell back to the full terminal width there is no
	// room for the sidebar column; drawing it (or a border) anyway would
	// overflow.
	if !m.canShowSidebar() {
		return content
	}

	// Content is already sized to contentWidth()/contentHeight() via
	// SetSize, so — unlike the sidebar below — it fills the border
	// exactly without needing an explicit Width/Height or manual clipping.
	content = contentBorderStyle.
		BorderForeground(m.paneBorderColor(m.treeFocusList)).
		Render(content)

	// Height sets the content height only; the border adds rows on top of
	// it, so subtract the style's frame or the sidebar exceeds bodyHeight
	// and scrolls the top of the view off the terminal. Same for the row
	// content: lipgloss Height is a minimum, so overlong content must be
	// clipped by hand.
	sidebarH := m.bodyHeight - sidebarBorderStyle.GetVerticalFrameSize()
	if sidebarH < 1 {
		return content
	}
	rows := strings.Split(m.renderSidebar(), "\n")
	if len(rows) > sidebarH {
		rows = rows[:sidebarH]
	}
	sidebar := sidebarBorderStyle.
		BorderForeground(m.paneBorderColor(!m.treeFocusList)).
		Width(sidebarWidth).
		Height(sidebarH).
		Render(strings.Join(rows, "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, content)
}

func (m Model) renderSidebar() string {
	lines := make([]string, 0, len(m.treeRows))
	for _, r := range m.treeRows {
		switch {
		case r.isHeader:
			lines = append(lines, sidebarGroupStyle.Render(r.label))
		default:
			isCurrent := r.tabIndex == m.currentTab
			style := sidebarItemInactiveStyle
			switch {
			case isCurrent && !m.treeFocusList:
				style = sidebarItemActiveStyle
			case isCurrent:
				style = sidebarItemCurrentStyle
			}
			lines = append(lines, style.Render(r.label))
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderAppHeader draws the top-of-screen bar: the "boo" title on the left
// and the config file path being edited on the right, so it's always clear
// where changes land. It's rendered on every screen, unlike renderHeader
// (the detail-only breadcrumb).
func (m Model) renderAppHeader() string {
	title := appTitleStyle.Render("boo")
	if m.width <= 0 {
		return title
	}

	path := displayConfigPath(m.configPath)
	gap := m.width - lipgloss.Width(title) - lipgloss.Width(appPathStyle.Render(path))
	if gap < 1 {
		avail := max(m.width-lipgloss.Width(title)-appPathStyle.GetHorizontalPadding()-1, 0)
		path = ansi.Truncate(path, avail, "…")
		gap = max(m.width-lipgloss.Width(title)-lipgloss.Width(appPathStyle.Render(path)), 0)
	}
	return title + strings.Repeat(" ", gap) + appPathStyle.Render(path)
}

// displayConfigPath abbreviates the user's home directory to "~" so the
// header path stays short in the common case.
func displayConfigPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if rel, ok := strings.CutPrefix(path, home); ok {
		return "~" + rel
	}
	return path
}

func (m Model) renderHeader() string {
	title := fmt.Sprintf(" %s › %s ", m.detailOpt.opt.Category, m.detailOpt.opt.Key)
	return tabActiveStyle.Render(title)
}

func (m Model) renderHelp() string {
	if time.Since(m.statusAt) < 4*time.Second && m.status != "" {
		s := statusStyle
		if m.statusErr {
			s = statusErrStyle
		}
		return m.clampWidth(s.Render(m.status))
	}
	return helpStyle.Render(m.help.View(m.helpBindings()))
}

// clampWidth truncates a single rendered line to the terminal width, since
// lipgloss joins pad every other line out to the widest one.
func (m Model) clampWidth(s string) string {
	if m.width > 0 {
		return ansi.Truncate(s, m.width, "…")
	}
	return s
}

func (m Model) detailView() string {
	o := m.detailOpt.opt
	current := o.Default
	label := "default"
	valStyle := valueDefaultStyle
	if m.detailOpt.overridden {
		current = m.detailOpt.current
		label = "current (overridden)"
		valStyle = valueSetStyle
	}
	if current == "" {
		current = "(empty)"
	}

	var valueLine string
	if m.editing {
		valueLine = inputLabelStyle.Render("new value:") + " " + m.input.View()
	} else {
		valueLine = fmt.Sprintf("%s: %s", descStyle.Render(label), valStyle.Render(current))
		if o.Repeatable() {
			valueLine += descStyle.Render(fmt.Sprintf("  (%d built-in defaults; repeatable key)", len(o.Defaults)))
		}
	}

	valueLine = m.clampWidth(valueLine)
	lines := []string{valueLine}
	if hl := m.detailHintLine(); hl != "" {
		lines = append(lines, m.clampWidth(hl))
	}
	if nl := m.detailNoteLine(); nl != "" {
		lines = append(lines, m.clampWidth(nl))
	}
	lines = append(lines, "")
	header := lipgloss.JoinVertical(lipgloss.Left, lines...)
	// No explicit Width on the panel: lipgloss Width includes padding, so
	// forcing it to viewport.Width would leave the content area narrower
	// than the viewport's lines and re-wrap them, adding rows. The
	// viewport pads its lines to its own width, which sizes the panel.
	return lipgloss.JoinVertical(lipgloss.Left, header, panelBorderStyle.Render(m.viewport.View()))
}

// detailHintLine renders the neutral, doc-mined facts for the currently
// open option (platform restriction, minimum version, a `ghostty
// +list-*` command to browse valid values), or "" if the docs stated
// none of them. Nothing here is authoritative — see ghostty.Hints.
func (m Model) detailHintLine() string {
	h := m.detailOpt.opt.Hints
	var parts []string
	if h.Platform != "" {
		parts = append(parts, strings.ReplaceAll(h.Platform, "+", ", ")+" only")
	}
	if h.Since != "" {
		parts = append(parts, "since "+h.Since)
	}
	if h.GenerateCmd != "" {
		parts = append(parts, "try: "+h.GenerateCmd)
	}
	if len(parts) == 0 {
		return ""
	}
	return hintStyle.Render(strings.Join(parts, "   ·   "))
}

// detailNoteLine renders doc-mined gotchas (requires restart, only
// affects new windows, ...) for the currently open option, or "" if none.
func (m Model) detailNoteLine() string {
	notes := m.detailOpt.opt.Hints.Notes
	if len(notes) == 0 {
		return ""
	}
	return noteStyle.Render("⚠ " + strings.Join(notes, "; "))
}

// detailHeaderRows is how many rows detailView's header occupies above
// the bordered doc panel — kept in exact sync with detailView so
// applySizes can measure the viewport's share of the available height
// without rendering the (styled) header just to count its lines.
func (m Model) detailHeaderRows() int {
	rows := 2 // value line + trailing blank
	if m.detailHintLine() != "" {
		rows++
	}
	if m.detailNoteLine() != "" {
		rows++
	}
	return rows
}

func wrapDoc(doc string, width int) string {
	if width < 10 {
		width = 10
	}
	style := docStyle.Width(width)
	return style.Render(doc)
}
