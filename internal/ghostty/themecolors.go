package ghostty

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ThemeColors holds the color values parsed from a theme file. All values
// are normalized hex strings like "#282a36"; missing values are "".
type ThemeColors struct {
	Background  string
	Foreground  string
	CursorColor string
	CursorText  string
	SelectionBg string
	SelectionFg string
	Palette     [16]string
}

// LoadThemeColors locates the theme file for name and parses its colors.
func LoadThemeColors(name string) (*ThemeColors, error) {
	for _, dir := range themeDirs() {
		path := filepath.Join(dir, name)
		if fileExists(path) {
			return parseThemeFile(path)
		}
	}
	return nil, fmt.Errorf("theme file for %q not found", name)
}

// themeDirs returns candidate directories containing theme files, user
// config dirs first (matching ghostty's own precedence).
func themeDirs() []string {
	var dirs []string

	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		dirs = append(dirs, filepath.Join(xdg, "ghostty", "themes"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs,
			filepath.Join(home, ".config", "ghostty", "themes"),
			filepath.Join(home, "Library", "Application Support", "com.mitchellh.ghostty", "themes"),
		)
	}

	if res := os.Getenv("GHOSTTY_RESOURCES_DIR"); res != "" {
		dirs = append(dirs, filepath.Join(res, "themes"))
	}
	if bin, err := BinaryPath(); err == nil {
		binDir := filepath.Dir(bin)
		dirs = append(dirs,
			// macOS app bundle: Contents/MacOS/ghostty -> Contents/Resources/ghostty/themes
			filepath.Join(binDir, "..", "Resources", "ghostty", "themes"),
			// Unix-style install: bin/ghostty -> share/ghostty/themes
			filepath.Join(binDir, "..", "share", "ghostty", "themes"),
		)
	}
	return dirs
}

func parseThemeFile(path string) (*ThemeColors, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tc := &ThemeColors{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "background":
			tc.Background = normalizeHex(val)
		case "foreground":
			tc.Foreground = normalizeHex(val)
		case "cursor-color":
			tc.CursorColor = normalizeHex(val)
		case "cursor-text":
			tc.CursorText = normalizeHex(val)
		case "selection-background":
			tc.SelectionBg = normalizeHex(val)
		case "selection-foreground":
			tc.SelectionFg = normalizeHex(val)
		case "palette":
			idxStr, hex, ok := strings.Cut(val, "=")
			if !ok {
				continue
			}
			idx, err := strconv.Atoi(strings.TrimSpace(idxStr))
			if err != nil || idx < 0 || idx > 15 {
				continue
			}
			tc.Palette[idx] = normalizeHex(strings.TrimSpace(hex))
		}
	}
	return tc, nil
}

func normalizeHex(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, "#") {
		s = "#" + s
	}
	return s
}
