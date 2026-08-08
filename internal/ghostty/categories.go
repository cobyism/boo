package ghostty

// categoryOther is the fallback for any option not explicitly categorized
// below (and the bucket for small, miscellaneous app-level settings).
const categoryOther = "Other"

// categoryOrder is the display order of option tabs.
var categoryOrder = []string{
	"Fonts",
	"Colors",
	"Cursor",
	"Window & Tabs",
	"Mouse & Selection",
	"Keyboard & Clipboard",
	"Shell & Session",
	"macOS",
	"Linux",
	categoryOther,
}

// Categories returns the ordered list of option category names.
func Categories() []string {
	out := make([]string, len(categoryOrder))
	copy(out, categoryOrder)
	return out
}

// categoryByKey maps every known config key to its category. Keys not
// present here fall back to categoryOther.
var categoryByKey = buildCategoryIndex(map[string][]string{
	"Fonts": {
		"adjust-box-thickness", "adjust-cell-height", "adjust-cell-width",
		"adjust-font-baseline", "adjust-icon-height", "adjust-overline-position",
		"adjust-overline-thickness", "adjust-strikethrough-position",
		"adjust-strikethrough-thickness", "adjust-underline-position",
		"adjust-underline-thickness", "font-codepoint-map", "font-family",
		"font-family-bold", "font-family-bold-italic", "font-family-italic",
		"font-feature", "font-shaping-break", "font-size", "font-style",
		"font-style-bold", "font-style-bold-italic", "font-style-italic",
		"font-synthetic-style", "font-thicken", "font-thicken-strength",
		"font-variation", "font-variation-bold", "font-variation-bold-italic",
		"font-variation-italic", "freetype-load-flags", "grapheme-width-method",
	},
	"Colors": {
		"alpha-blending", "background", "background-blur", "background-image",
		"background-image-fit", "background-image-opacity",
		"background-image-position", "background-image-repeat",
		"background-opacity", "background-opacity-cells", "bold-color",
		"custom-shader", "custom-shader-animation", "faint-opacity", "foreground",
		"minimum-contrast", "palette", "palette-generate", "palette-harmonious",
		"search-background", "search-foreground", "search-selected-background",
		"search-selected-foreground", "selection-background", "selection-foreground",
		"split-divider-color", "unfocused-split-fill", "unfocused-split-opacity",
		"window-colorspace", "window-padding-color", "window-theme",
		"window-titlebar-background", "window-titlebar-foreground",
	},
	"Cursor": {
		"adjust-cursor-height", "adjust-cursor-thickness", "cursor-click-to-move",
		"cursor-color", "cursor-opacity", "cursor-style", "cursor-style-blink",
		"cursor-text",
	},
	"Window & Tabs": {
		"confirm-close-surface", "fullscreen", "initial-window", "maximize",
		"quick-terminal-animation-duration", "quick-terminal-autohide",
		"quick-terminal-keyboard-interactivity", "quick-terminal-position",
		"quick-terminal-screen", "quick-terminal-space-behavior",
		"quit-after-last-window-closed", "quit-after-last-window-closed-delay",
		"resize-overlay", "resize-overlay-duration", "resize-overlay-position",
		"scrollbar", "split-inherit-working-directory", "split-preserve-zoom",
		"tab-inherit-working-directory", "title", "title-report",
		"window-decoration", "window-height", "window-inherit-font-size",
		"window-inherit-working-directory", "window-new-tab-position",
		"window-padding-balance", "window-padding-x", "window-padding-y",
		"window-position-x", "window-position-y", "window-save-state",
		"window-show-tab-bar", "window-step-resize", "window-subtitle",
		"window-title-font-family", "window-vsync", "window-width",
	},
	"Mouse & Selection": {
		"click-repeat-interval", "copy-on-select", "focus-follows-mouse",
		"link-previews", "link-url", "mouse-hide-while-typing", "mouse-reporting",
		"mouse-scroll-multiplier", "mouse-shift-capture", "right-click-action",
		"selection-clear-on-copy", "selection-clear-on-typing", "selection-word-chars",
	},
	"Keyboard & Clipboard": {
		"clipboard-codepoint-map", "clipboard-paste-bracketed-safe",
		"clipboard-paste-protection", "clipboard-read", "clipboard-trim-trailing-spaces",
		"clipboard-write", "command-palette-entry", "enquiry-response", "key-remap",
		"keybind", "vt-kam-allowed",
	},
	"Shell & Session": {
		"abnormal-command-exit-runtime", "app-notifications", "bell-audio-path",
		"bell-audio-volume", "bell-features", "command", "desktop-notifications",
		"env", "image-storage-limit", "initial-command", "input",
		"notify-on-command-finish", "notify-on-command-finish-action",
		"notify-on-command-finish-after", "progress-style", "scroll-to-bottom",
		"scrollback-limit", "shell-integration", "shell-integration-features",
		"term", "undo-timeout", "wait-after-command", "working-directory",
	},
	"macOS": {
		"auto-update", "auto-update-channel", "macos-applescript",
		"macos-auto-secure-input", "macos-custom-icon", "macos-dock-drop-behavior",
		"macos-hidden", "macos-icon", "macos-icon-frame", "macos-icon-ghost-color",
		"macos-icon-screen-color", "macos-non-native-fullscreen", "macos-option-as-alt",
		"macos-secure-input-indication", "macos-shortcuts", "macos-titlebar-proxy-icon",
		"macos-titlebar-style", "macos-window-buttons", "macos-window-shadow",
	},
	"Linux": {
		"async-backend", "class", "gtk-custom-css", "gtk-opengl-debug",
		"gtk-quick-terminal-layer", "gtk-quick-terminal-namespace",
		"gtk-single-instance", "gtk-tabs-location", "gtk-titlebar",
		"gtk-titlebar-hide-when-maximized", "gtk-titlebar-style", "gtk-toolbar-style",
		"gtk-wide-tabs", "linux-cgroup", "linux-cgroup-hard-fail",
		"linux-cgroup-memory-limit", "linux-cgroup-processes-limit", "x11-instance-name",
	},
	categoryOther: {
		"config-default-files", "config-file", "language", "osc-color-report-format",
	},
})

func buildCategoryIndex(byCategory map[string][]string) map[string]string {
	index := make(map[string]string)
	for category, keys := range byCategory {
		for _, k := range keys {
			index[k] = category
		}
	}
	return index
}

// CategoryFor returns the category an option key belongs to, defaulting to
// "Other" for anything not explicitly mapped (e.g. a config key ghostty
// added after boo was last updated).
func CategoryFor(key string) string {
	if c, ok := categoryByKey[key]; ok {
		return c
	}
	return categoryOther
}

// groupOrder is the display order of top-level category groups, used when
// categories are shown as a two-level tab bar or a sidebar tree.
var groupOrder = []string{
	"Appearance",
	"Window & Session",
	"Input",
	"Platform",
	"Other",
}

// categoryGroup maps each category to the broader group it belongs to.
var categoryGroup = map[string]string{
	"Fonts":                "Appearance",
	"Colors":               "Appearance",
	"Cursor":               "Appearance",
	"Window & Tabs":        "Window & Session",
	"Shell & Session":      "Window & Session",
	"Mouse & Selection":    "Input",
	"Keyboard & Clipboard": "Input",
	"macOS":                "Platform",
	"Linux":                "Platform",
	categoryOther:          "Other",
}

// Groups returns the ordered list of top-level category groups.
func Groups() []string {
	out := make([]string, len(groupOrder))
	copy(out, groupOrder)
	return out
}

// GroupFor returns the group a category belongs to, defaulting to "Other".
func GroupFor(category string) string {
	if g, ok := categoryGroup[category]; ok {
		return g
	}
	return "Other"
}

// CategoriesInGroup returns the categories belonging to group, in the same
// order they appear in Categories().
func CategoriesInGroup(group string) []string {
	var out []string
	for _, c := range categoryOrder {
		if GroupFor(c) == group {
			out = append(out, c)
		}
	}
	return out
}

// quickAccessKeys are the settings people tend to reach for first — mostly
// everyday appearance and behavior tweaks — surfaced together up front so
// they don't require knowing (or digging through) each one's real category.
// This is a curated view only: CategoryFor still reports each key's actual
// category, so it keeps its normal place there too.
var quickAccessKeys = []string{
	"font-family",
	"font-size",
	"background-opacity",
	"background-blur",
	"cursor-style",
	"cursor-style-blink",
	"window-padding-x",
	"window-padding-y",
	"copy-on-select",
	"confirm-close-surface",
	"mouse-hide-while-typing",
	"shell-integration",
}

// QuickAccessKeys returns the ordered list of config keys surfaced in the
// Quick Access section.
func QuickAccessKeys() []string {
	out := make([]string, len(quickAccessKeys))
	copy(out, quickAccessKeys)
	return out
}
