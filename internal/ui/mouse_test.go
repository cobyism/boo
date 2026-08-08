package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func click(t *testing.T, m Model, x, y int) Model {
	t.Helper()
	mm, _ := m.Update(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	return mm.(Model)
}

func wheel(t *testing.T, m Model, x, y int, up bool) Model {
	t.Helper()
	btn := tea.MouseButtonWheelDown
	if up {
		btn = tea.MouseButtonWheelUp
	}
	mm, _ := m.Update(tea.MouseMsg{X: x, Y: y, Button: btn})
	return mm.(Model)
}

// TestPaneAtCoversSidebarAndContent walks a grid of columns across a wide
// terminal and checks the sidebar/content split lines up with sidebarWidth
// plus the border frame renderTreeBody actually draws.
func TestPaneAtCoversSidebarAndContent(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	if !m.canShowSidebar() {
		t.Fatal("expected sidebar to fit at 100x30")
	}
	sidebarEnd := sidebarWidth + sidebarBorderStyle.GetHorizontalFrameSize()
	midBody := m.headerRows() + m.bodyHeight/2

	if got := m.paneAt(0, midBody); got != paneSidebar {
		t.Errorf("paneAt(0, mid) = %v; want paneSidebar", got)
	}
	if got := m.paneAt(sidebarEnd-1, midBody); got != paneSidebar {
		t.Errorf("paneAt(sidebarEnd-1, mid) = %v; want paneSidebar (last sidebar column)", got)
	}
	if got := m.paneAt(sidebarEnd, midBody); got != paneContent {
		t.Errorf("paneAt(sidebarEnd, mid) = %v; want paneContent (first content column)", got)
	}
	if got := m.paneAt(m.width-1, midBody); got != paneContent {
		t.Errorf("paneAt(width-1, mid) = %v; want paneContent", got)
	}

	// Above/below the body (header row, help bar row) hit nothing.
	if got := m.paneAt(0, m.headerRows()+m.bodyHeight); got != paneNone {
		t.Errorf("paneAt just below body = %v; want paneNone", got)
	}
}

// TestPaneAtFallsBackToContentWhenSidebarHidden mirrors renderTreeBody's
// own fallback: below canShowSidebar's threshold the whole body is content,
// even at x=0.
func TestPaneAtFallsBackToContentWhenSidebarHidden(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 40, 30) // narrower than canShowSidebar's floor
	if m.canShowSidebar() {
		t.Fatal("expected sidebar to be hidden at 40 cols")
	}
	if got := m.paneAt(0, m.headerRows()); got != paneContent {
		t.Errorf("paneAt(0, top) with no sidebar = %v; want paneContent", got)
	}
}

// TestSidebarRowAtMatchesTreeRows clicks every visible sidebar row and
// checks it resolves to the same index renderTreeBody would have drawn
// there (verbatim treeRows, offset by the header and the top border row).
func TestSidebarRowAtMatchesTreeRows(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)

	top := m.headerRows() + sidebarBorderStyle.GetBorderTopSize()
	sidebarH := m.bodyHeight - sidebarBorderStyle.GetVerticalFrameSize()
	if sidebarH > len(m.treeRows) {
		sidebarH = len(m.treeRows)
	}

	for i := 0; i < sidebarH; i++ {
		row, ok := m.sidebarRowAt(top + i)
		if !ok || row != i {
			t.Errorf("sidebarRowAt(y=%d) = %d, %v; want %d, true", top+i, row, ok, i)
		}
	}

	// One row past the rendered content, and the border row itself, must
	// both miss.
	if _, ok := m.sidebarRowAt(top + sidebarH); ok {
		t.Error("sidebarRowAt past rendered rows should miss")
	}
	if _, ok := m.sidebarRowAt(top - 1); ok {
		t.Error("sidebarRowAt on the border row should miss")
	}
}

// TestClickSidebarRowSelectsTab clicks a known category row and checks
// currentTab moves there and focus stays on the sidebar (a single click
// picks a destination; it doesn't also dive into its list).
func TestClickSidebarRowSelectsTab(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	m.treeFocusList = true // start focused elsewhere so the click's effect is visible

	// Find a selectable row that isn't the current tab.
	var targetRow, targetTab int
	for i, r := range m.treeRows {
		if !r.isHeader && r.tabIndex != m.currentTab {
			targetRow, targetTab = i, r.tabIndex
			break
		}
	}

	y := m.headerRows() + sidebarBorderStyle.GetBorderTopSize() + targetRow
	m = click(t, m, 0, y)

	if m.currentTab != targetTab {
		t.Errorf("currentTab = %d; want %d", m.currentTab, targetTab)
	}
	if m.treeFocusList {
		t.Error("clicking the sidebar should leave focus on the sidebar")
	}
}

// TestClickSidebarHeaderRowIsNoop clicks a group heading (non-selectable)
// row and checks nothing moves.
func TestClickSidebarHeaderRowIsNoop(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	startTab := m.currentTab

	var headerRow int
	for i, r := range m.treeRows {
		if r.isHeader {
			headerRow = i
			break
		}
	}
	y := m.headerRows() + sidebarBorderStyle.GetBorderTopSize() + headerRow
	m = click(t, m, 0, y)

	if m.currentTab != startTab {
		t.Errorf("clicking a header row changed currentTab to %d", m.currentTab)
	}
}

// TestClickContentFocusesThenActivates verifies the two-step click
// contract described in mouse.go: the first click on the content pane
// (while the sidebar has focus) only focuses it, and a second click there
// activates the current selection, matching what enter would do.
func TestClickContentFocusesThenActivates(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	m.currentTab = 1 // Search All: guaranteed non-empty
	m.treeFocusList = false

	contentX := sidebarWidth + sidebarBorderStyle.GetHorizontalFrameSize() + 1
	contentY := m.headerRows() + 1

	m = click(t, m, contentX, contentY)
	if !m.treeFocusList {
		t.Fatal("first click on content pane should focus it")
	}
	if m.screen != screenList {
		t.Fatal("first click should not have activated anything yet")
	}

	m = click(t, m, contentX, contentY)
	if m.screen != screenDetail {
		t.Error("second click on the focused content pane should activate the selection (open detail)")
	}
}

// TestClickThemeActivatesApply is the Themes-tab analogue: activating
// applies the selected theme rather than opening a detail screen.
func TestClickThemeActivatesApply(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	m.currentTab = len(m.tabs) - 1 // Themes
	m.treeFocusList = true

	contentX := sidebarWidth + sidebarBorderStyle.GetHorizontalFrameSize() + 1
	contentY := m.headerRows() + 1
	m = click(t, m, contentX, contentY)

	applied := false
	for _, it := range m.themeList.Items() {
		if it.(themeItem).current {
			applied = true
		}
	}
	if !applied {
		t.Error("clicking the focused theme list should apply the selected theme")
	}
}

// TestWheelScrollsSidebarAndContent checks wheel events move the cursor in
// whichever pane the pointer is over, without needing a click to focus it
// first — matching ordinary scroll-wheel behavior in GUI apps.
func TestWheelScrollsSidebarAndContent(t *testing.T) {
	m := newTestModel(t)
	m = resize(t, m, 100, 30)
	startTab := m.currentTab

	m = wheel(t, m, 0, m.headerRows()+2, false) // scroll down over the sidebar
	if m.currentTab == startTab {
		t.Error("wheel over the sidebar should move currentTab")
	}

	m.currentTab = 1 // Search All
	before := m.activeOptionList().Index()
	contentX := sidebarWidth + sidebarBorderStyle.GetHorizontalFrameSize() + 1
	m = wheel(t, m, contentX, m.headerRows()+2, false)
	if m.activeOptionList().Index() == before {
		t.Error("wheel over the content list should move its cursor")
	}
}

// TestMouseNeverPanics runs the same key-mashing spirit as
// TestKeysNeverPanic but for mouse events, across every tab and a range of
// coordinates including out-of-bounds ones (off the edge of a narrow
// terminal, below the body into the help bar, etc).
func TestMouseNeverPanics(t *testing.T) {
	base := newTestModel(t)
	for _, w := range []int{20, 40, 100} {
		for _, h := range []int{6, 12, 30} {
			for _, tab := range selectableTabs(base) {
				m := base
				m.currentTab = tab
				m = resize(t, m, w, h)
				for y := -1; y <= h+1; y++ {
					for _, x := range []int{-1, 0, w / 2, w - 1, w, w + 5} {
						m = click(t, m, x, y)
						m = wheel(t, m, x, y, y%2 == 0)
					}
				}
				_ = m.View()
			}
		}
	}
}
