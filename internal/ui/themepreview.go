package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/cobyism/boo/internal/ghostty"
)

// themePreviewWidth returns the width reserved for the preview pane out of
// avail columns, or 0 when there's too little room to show one.
func themePreviewWidth(avail int) int {
	if avail < 72 {
		return 0
	}
	pw := avail / 2
	if pw > 48 {
		pw = 48
	}
	return pw
}

// themesBody renders the theme list plus, width permitting, the preview
// pane beside it. avail/availH are the width/height available for the
// themes body (i.e. already net of the content pane's own border).
func (m Model) themesBody(avail, availH int) string {
	pw := themePreviewWidth(avail)
	if pw > 0 {
		// The preview has a fixed content height; on very short terminals
		// it would exceed the body budget and push the view off screen.
		preview := m.themePreview(pw)
		if lipgloss.Height(preview) <= availH {
			return lipgloss.JoinHorizontal(lipgloss.Top, m.themeList.View(), preview)
		}
	}
	return m.themeList.View()
}

// themeColors loads (and caches) the parsed colors for a theme. A cached
// nil entry means the theme file couldn't be found or parsed.
func (m Model) themeColors(name string) *ghostty.ThemeColors {
	if tc, ok := m.themeColorCache[name]; ok {
		return tc
	}
	tc, err := ghostty.LoadThemeColors(name)
	if err != nil {
		tc = nil
	}
	m.themeColorCache[name] = tc
	return tc
}

// themePreview renders a two-pane mock-terminal preview of the currently
// selected theme, drawn in the theme's own colors. The right pane is dimmed
// the way Ghostty actually dims an unfocused split, using the live config's
// unfocused-split-opacity/-fill, and the panes are separated by a divider
// colored from split-divider-color — so the preview reflects your actual
// window, not just the theme in isolation.
func (m Model) themePreview(width int) string {
	it, ok := m.themeList.SelectedItem().(themeItem)
	if !ok {
		return ""
	}
	inner := width - 4 // border + padding
	if inner < 20 {
		return ""
	}

	tc := m.themeColors(it.theme.Name)
	if tc == nil {
		body := descStyle.Render("no preview available")
		return panelBorderStyle.Width(inner + 2).Render(body)
	}

	cursorStyle := cfgString(m.cfg, "cursor-style", "block")

	dividerW := 1
	paneW := (inner - dividerW) / 2
	title := descStyle.Render(" preview")

	if paneW < 8 {
		rows := renderFocusedPane(tc, inner, cursorStyle)
		panel := panelBorderStyle.Render(lipgloss.JoinVertical(lipgloss.Left, rows...))
		return lipgloss.JoinVertical(lipgloss.Left, title, panel)
	}

	opacity := cfgFloat(m.cfg, "unfocused-split-opacity", 0.7, 0.15, 1)
	fill := cfgString(m.cfg, "unfocused-split-fill", "")
	if _, _, _, ok := parseHex(fill); !ok {
		fill = orDefault(tc.Background, "#000000")
	}
	dividerColor := cfgString(m.cfg, "split-divider-color", "")
	if _, _, _, ok := parseHex(dividerColor); !ok {
		dividerColor = blendHex(orDefault(tc.Background, "#000000"), orDefault(tc.Foreground, "#ffffff"), 0.35)
	}

	focusedRows := renderFocusedPane(tc, paneW, cursorStyle)
	unfocusedRows := renderUnfocusedPane(dimThemeColors(tc, fill, opacity), inner-paneW-dividerW)
	divider := renderDivider(dividerColor, len(focusedRows))

	body := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.JoinVertical(lipgloss.Left, focusedRows...),
		divider,
		lipgloss.JoinVertical(lipgloss.Left, unfocusedRows...),
	)
	panel := panelBorderStyle.Render(body)
	return lipgloss.JoinVertical(lipgloss.Left, title, panel)
}

// paneStyler renders mock terminal content in one pane's colors. base
// carries only colors, not width — width is applied once, in line(), to
// the fully assembled row. Applying it to every individual segment (as
// colored/cursor/swatches produce) would pad each one to the full pane
// width on its own before they're joined, breaking the row apart.
type paneStyler struct {
	base  lipgloss.Style
	width int
	tc    *ghostty.ThemeColors
	bgHex string
	fgHex string
}

func newPaneStyler(tc *ghostty.ThemeColors, w int) paneStyler {
	bgHex := orDefault(tc.Background, "#000000")
	fgHex := orDefault(tc.Foreground, "#ffffff")
	return paneStyler{
		base:  lipgloss.NewStyle().Background(lipgloss.Color(bgHex)).Foreground(lipgloss.Color(fgHex)),
		width: w,
		tc:    tc,
		bgHex: bgHex,
		fgHex: fgHex,
	}
}

func (p paneStyler) line(segments ...string) string {
	return p.base.Width(p.width).Render(strings.Join(segments, ""))
}

func (p paneStyler) colored(idx int, s string, bold bool) string {
	c := p.tc.Palette[idx]
	st := p.base
	if c != "" {
		st = st.Foreground(lipgloss.Color(c))
	}
	return st.Bold(bold).Render(s)
}

func (p paneStyler) swatches(from, to int) string {
	var b strings.Builder
	for i := from; i <= to; i++ {
		c := p.tc.Palette[i]
		if c == "" {
			b.WriteString(p.base.Render("  "))
			continue
		}
		b.WriteString(p.base.Foreground(lipgloss.Color(c)).Render("██"))
	}
	return b.String()
}

// cursor renders ch as it would appear under the terminal cursor, in the
// shape configured by cursor-style. For a block cursor it uses the theme's
// cursor-text color for the glyph (falling back to the pane's own
// background for contrast if the theme doesn't set one), matching how
// Ghostty keeps the character legible against the solid cursor block.
func (p paneStyler) cursor(style, ch string) string {
	cc := orDefault(p.tc.CursorColor, p.fgHex)
	switch style {
	case "bar":
		return p.base.Foreground(lipgloss.Color(cc)).Render("▏") + p.base.Render(ch)
	case "underline":
		return p.base.Underline(true).Render(ch)
	default: // "block"
		textColor := orDefault(p.tc.CursorText, p.bgHex)
		return p.base.Background(lipgloss.Color(cc)).Foreground(lipgloss.Color(textColor)).Render(ch)
	}
}

func renderFocusedPane(tc *ghostty.ThemeColors, w int, cursorStyle string) []string {
	p := newPaneStyler(tc, w)
	return []string{
		p.base.Width(p.width).Bold(true).Render("● active"),
		p.line(p.colored(2, "➜", true), p.base.Render(" "), p.colored(4, "boo", true), p.base.Render(" "), p.colored(1, "(main)", false)),
		p.line(p.base.Render("$ "), p.base.Render("buil"), p.cursor(cursorStyle, "d")),
		p.line(),
		p.line(p.colored(2, "✓", true), p.base.Render(" build ok")),
		p.line(p.colored(3, "⚠", true), p.base.Render(" 2 warnings")),
		p.line(),
		p.line(p.swatches(0, 7)),
		p.line(p.swatches(8, 15)),
	}
}

func renderUnfocusedPane(tc *ghostty.ThemeColors, w int) []string {
	p := newPaneStyler(tc, w)
	return []string{
		p.base.Width(p.width).Render("idle"),
		p.line(p.base.Render("tail -f app.log")),
		p.line(p.colored(2, "GET", false), p.base.Render(" /health 200")),
		p.line(),
		p.line(p.colored(2, "GET", false), p.base.Render(" /api 200")),
		p.line(p.colored(4, "POST", false), p.base.Render(" /save 201")),
		p.line(),
		p.line(p.swatches(0, 7)),
		p.line(p.swatches(8, 15)),
	}
}

func renderDivider(color string, rows int) string {
	glyph := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render("│")
	lines := make([]string, rows)
	for i := range lines {
		lines[i] = glyph
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// dimThemeColors approximates Ghostty's unfocused-split dimming: a
// semi-transparent rectangle of overlay drawn over the pane at opacity,
// i.e. every color blended toward overlay by that fraction.
func dimThemeColors(tc *ghostty.ThemeColors, overlay string, opacity float64) *ghostty.ThemeColors {
	blend := func(c string) string {
		if c == "" {
			return c
		}
		return blendHex(c, overlay, opacity)
	}
	d := &ghostty.ThemeColors{
		Background:  blend(tc.Background),
		Foreground:  blend(tc.Foreground),
		CursorColor: blend(tc.CursorColor),
		CursorText:  blend(tc.CursorText),
		SelectionBg: blend(tc.SelectionBg),
		SelectionFg: blend(tc.SelectionFg),
	}
	for i, c := range tc.Palette {
		d.Palette[i] = blend(c)
	}
	return d
}

// cfgString reads key from cfg, unquoted, falling back to def if unset or
// blank.
func cfgString(cfg *ghostty.Config, key, def string) string {
	v, found := cfg.Get(key)
	if !found {
		return def
	}
	v = ghostty.Unquote(strings.TrimSpace(v))
	if v == "" {
		return def
	}
	return v
}

// cfgFloat reads key from cfg as a float, clamped to [min, max], falling
// back to def if unset or unparseable.
func cfgFloat(cfg *ghostty.Config, key string, def, min, max float64) float64 {
	v, found := cfg.Get(key)
	if !found {
		return def
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(ghostty.Unquote(v)), 64)
	if err != nil {
		return def
	}
	if f < min {
		f = min
	}
	if f > max {
		f = max
	}
	return f
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// parseHex parses a "#RRGGBB" (or "RRGGBB") string into 0-255 components.
func parseHex(s string) (r, g, b int, ok bool) {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	rv, err1 := strconv.ParseInt(s[0:2], 16, 32)
	gv, err2 := strconv.ParseInt(s[2:4], 16, 32)
	bv, err3 := strconv.ParseInt(s[4:6], 16, 32)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	return int(rv), int(gv), int(bv), true
}

func lerp(a, b int, t float64) int {
	v := float64(a) + (float64(b)-float64(a))*t
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return int(v + 0.5)
}

// blendHex mixes hex colors a and b, weighted t toward b (t=0 -> a, t=1 ->
// b). Falls back to whichever color is valid if the other fails to parse.
func blendHex(a, b string, t float64) string {
	ar, ag, ab, aok := parseHex(a)
	br, bg, bb, bok := parseHex(b)
	if !aok {
		return b
	}
	if !bok {
		return a
	}
	return fmt.Sprintf("#%02x%02x%02x", lerp(ar, br, t), lerp(ag, bg, t), lerp(ab, bb, t))
}
