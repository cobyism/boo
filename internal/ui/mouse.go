package ui

import tea "github.com/charmbracelet/bubbletea"

// mousePane identifies which region of the list screen a mouse event
// landed in, mirroring the layout renderTreeBody draws.
type mousePane int

const (
	paneNone mousePane = iota
	paneSidebar
	paneContent
)

// paneAt maps a screen coordinate to the pane drawn there. Only valid for
// screenList; screenDetail has a single pane (the docs viewport) and is
// handled separately since its mouse behavior (wheel scroll) is native to
// viewport.Model.
func (m Model) paneAt(x, y int) mousePane {
	if m.screen != screenList {
		return paneNone
	}
	top := m.headerRows()
	if y < top || y >= top+m.bodyHeight {
		return paneNone
	}
	if m.canShowSidebar() {
		sidebarTotalWidth := sidebarWidth + sidebarBorderStyle.GetHorizontalFrameSize()
		if x < sidebarTotalWidth {
			return paneSidebar
		}
	}
	return paneContent
}

// sidebarRowAt maps a screen row to an index into m.treeRows, accounting
// for the header offset and the sidebar's own top border row. It must stay
// in lockstep with renderTreeBody's sidebar rendering (top border, then
// treeRows verbatim, truncated to the same content height).
func (m Model) sidebarRowAt(y int) (int, bool) {
	rowY := y - m.headerRows() - sidebarBorderStyle.GetBorderTopSize()
	if rowY < 0 || rowY >= len(m.treeRows) {
		return 0, false
	}
	sidebarH := m.bodyHeight - sidebarBorderStyle.GetVerticalFrameSize()
	if rowY >= sidebarH {
		return 0, false
	}
	return rowY, true
}

// handleMouse routes a mouse event by screen and pane. Wheel events scroll
// whichever pane the cursor is over; a left click on a sidebar row jumps
// straight to it. Clicking the content pane focuses it if the sidebar
// currently has focus, or activates the current selection (open detail /
// apply theme — whatever enter would do) if the content pane is already
// focused: without reimplementing bubbles/list's internal title/status/
// pagination chrome height, a click can't be mapped to a specific row, so
// "click to focus, click again to act" is the honest middle ground rather
// than a click landing on the wrong item.
func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.screen == screenDetail {
		if m.editing {
			return m, nil
		}
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}

	switch msg.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
		return m.handleWheel(msg)
	case tea.MouseButtonLeft:
		if msg.Action == tea.MouseActionPress {
			return m.handleClick(msg)
		}
	}
	return m, nil
}

func (m Model) handleWheel(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	delta := 1
	if msg.Button == tea.MouseButtonWheelUp {
		delta = -1
	}

	switch m.paneAt(msg.X, msg.Y) {
	case paneSidebar:
		m.treeMoveCursor(delta)
		return m, nil
	case paneContent:
		if m.isThemesTab() {
			if delta < 0 {
				m.themeList.CursorUp()
			} else {
				m.themeList.CursorDown()
			}
			return m, nil
		}
		l := m.activeOptionList()
		if delta < 0 {
			l.CursorUp()
		} else {
			l.CursorDown()
		}
		m.setActiveOptionList(l)
		return m, nil
	}
	return m, nil
}

func (m Model) handleClick(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch m.paneAt(msg.X, msg.Y) {
	case paneSidebar:
		if row, ok := m.sidebarRowAt(msg.Y); ok && !m.treeRows[row].isHeader {
			m.currentTab = m.treeRows[row].tabIndex
			m.treeFocusList = false
		}
		return m, nil
	case paneContent:
		if !m.treeFocusList {
			m.treeFocusList = true
			return m, nil
		}
		return m.activateSelection()
	}
	return m, nil
}

// activateSelection does whatever enter does for the current tab: apply
// the selected theme or open the selected option's detail screen. Shared
// by the keyboard handlers and click-to-activate.
func (m Model) activateSelection() (tea.Model, tea.Cmd) {
	if m.isThemesTab() {
		if it, ok := m.themeList.SelectedItem().(themeItem); ok {
			m.applyTheme(it.theme.Name)
			return m, reloadConfigCmd()
		}
		return m, nil
	}
	if it, ok := m.activeOptionList().SelectedItem().(optionItem); ok {
		m.openDetail(it)
	}
	return m, nil
}
