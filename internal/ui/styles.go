package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorAccent    = lipgloss.Color("#7DD3FC") // sky
	colorAccent2   = lipgloss.Color("#C4B5FD") // violet
	colorMuted     = lipgloss.Color("#6B7280")
	colorSubtle    = lipgloss.Color("#9CA3AF")
	colorFg        = lipgloss.Color("#E5E7EB")
	colorOverride  = lipgloss.Color("#34D399") // green, value set by user
	colorWarn      = lipgloss.Color("#FBBF24")
	colorBg        = lipgloss.Color("#111827")
	colorSelBg     = lipgloss.Color("#1F2937")
	colorErr       = lipgloss.Color("#F87171")
	colorBorderDim = lipgloss.Color("#374151")
)

var (
	appTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBg).
			Background(colorAccent2).
			Padding(0, 1)

	appPathStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Padding(0, 1)

	titleBarStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#0B1120")).
			Background(colorAccent2).
			Padding(0, 1)

	tabActiveStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBg).
			Background(colorAccent).
			Padding(0, 2)

	sidebarGroupStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorSubtle).
				Padding(0, 1)

	sidebarItemActiveStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorBg).
				Background(colorAccent).
				Padding(0, 1)

	sidebarItemInactiveStyle = lipgloss.NewStyle().
					Foreground(colorFg).
					Padding(0, 1)

	sidebarItemCurrentStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true).
				Padding(0, 1)

	// sidebarBorderStyle and contentBorderStyle share the same frame shape
	// so the two panes read as one continuous split. BorderForeground is
	// overridden per-render (accent when that pane has focus, dim
	// otherwise) rather than fixed here — see Model.paneBorderColor.
	sidebarBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBorderDim).
				Padding(0, 0)

	contentBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBorderDim).
				Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Padding(0, 1)

	statusStyle = lipgloss.NewStyle().
			Foreground(colorBg).
			Background(colorOverride).
			Padding(0, 1).
			Bold(true)

	statusErrStyle = lipgloss.NewStyle().
			Foreground(colorBg).
			Background(colorErr).
			Padding(0, 1).
			Bold(true)

	keyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFg)

	keySelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorBg).
				Background(colorAccent)

	valueDefaultStyle = lipgloss.NewStyle().Foreground(colorMuted)
	valueSetStyle     = lipgloss.NewStyle().Foreground(colorOverride).Bold(true)

	descStyle = lipgloss.NewStyle().Foreground(colorSubtle)

	// hintStyle carries neutral, mined-from-docs facts (platform, since,
	// generate command); noteStyle carries gotchas worth a second look
	// (requires restart, only affects new windows, ...).
	hintStyle = lipgloss.NewStyle().Foreground(colorMuted)
	noteStyle = lipgloss.NewStyle().Foreground(colorWarn)

	badgeSetStyle = lipgloss.NewStyle().
			Foreground(colorBg).
			Background(colorOverride).
			Padding(0, 1)

	panelBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorBorderDim).
				Padding(0, 1)

	docStyle = lipgloss.NewStyle().Foreground(colorFg)

	inputLabelStyle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
)
