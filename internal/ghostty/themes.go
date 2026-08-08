package ghostty

import "strings"

// Theme is a named color scheme bundled with (or discovered by) ghostty.
type Theme struct {
	Name   string
	Source string // e.g. "resources", "config"
}

// Themes returns the full list of themes ghostty knows about.
func Themes() ([]Theme, error) {
	out, err := run("+list-themes")
	if err != nil {
		return nil, err
	}
	return parseThemes(out), nil
}

func parseThemes(raw string) []Theme {
	var themes []Theme
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name := line
		source := ""
		if idx := strings.LastIndex(line, " ("); idx > 0 && strings.HasSuffix(line, ")") {
			name = strings.TrimSpace(line[:idx])
			source = line[idx+2 : len(line)-1]
		}
		themes = append(themes, Theme{Name: name, Source: source})
	}
	return themes
}
