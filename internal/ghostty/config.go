package ghostty

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// configFileNames are the filenames ghostty looks for inside a config
// directory, most preferred first: the canonical "config.ghostty" name,
// falling back to the legacy bare "config" name for existing installs.
var configFileNames = []string{"config.ghostty", "config"}

// resolveDirFile finds the config file ghostty would use inside dir, if
// any exists, per configFileNames' preference order. If neither name is
// present, it returns the canonical path as a creation target.
func resolveDirFile(dir string) (path string, exists, nonEmpty bool) {
	for _, name := range configFileNames {
		p := filepath.Join(dir, name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, true, info.Size() > 0
		}
	}
	return filepath.Join(dir, configFileNames[0]), false, false
}

// ConfigPath locates the single config file ghostty itself would load,
// mirroring the precedence documented by `ghostty +edit-config --help`:
// ghostty checks the XDG path first, and on macOS falls back to the
// Application Support path, preferring whichever one exists and is
// non-empty. If neither exists, ghostty creates the file in Application
// Support on macOS, or the XDG directory everywhere else — the opposite
// of "prefer XDG", which is easy to get backwards.
//
// This does not follow `config-file` import directives inside the chosen
// file; it only reproduces ghostty's own default-location selection.
func ConfigPath() (path string, exists bool) {
	home, _ := os.UserHomeDir()

	xdgBase := os.Getenv("XDG_CONFIG_HOME")
	if xdgBase == "" && home != "" {
		xdgBase = filepath.Join(home, ".config")
	}

	var dirs []string
	if xdgBase != "" {
		dirs = append(dirs, filepath.Join(xdgBase, "ghostty"))
	}
	if home != "" && runtime.GOOS == "darwin" {
		dirs = append(dirs, filepath.Join(home, "Library", "Application Support", "com.mitchellh.ghostty"))
	}
	if len(dirs) == 0 {
		return "", false
	}

	var firstExisting string
	for _, dir := range dirs {
		p, exists, nonEmpty := resolveDirFile(dir)
		if nonEmpty {
			return p, true
		}
		if exists && firstExisting == "" {
			firstExisting = p
		}
	}
	if firstExisting != "" {
		return firstExisting, true // exists but empty; still ghostty's chosen file
	}

	createDir := dirs[0]
	if runtime.GOOS == "darwin" {
		createDir = dirs[len(dirs)-1]
	}
	p, _, _ := resolveDirFile(createDir)
	return p, false
}

var directiveRe = regexp.MustCompile(`^([A-Za-z0-9_-]+)\s*=\s*(.*)$`)
var disabledDirectiveRe = regexp.MustCompile(`^#\s*([A-Za-z0-9_-]+)\s*=\s*(.*)$`)

// LineKind classifies a raw line in a ghostty config file.
type LineKind int

const (
	LineBlank LineKind = iota
	LineComment
	LineDisabledDirective // a directive commented out, e.g. "#font-size = 12"
	LineDirective
)

// Line is one line of a ghostty config file, preserved verbatim unless
// explicitly edited.
type Line struct {
	Raw   string
	Kind  LineKind
	Key   string
	Value string
}

// Config is an in-memory, order-preserving representation of a ghostty
// config file. Editing goes through Set/Unset so untouched lines (comments,
// blanks, unrelated directives) are never disturbed.
type Config struct {
	Path  string
	Lines []Line
}

// Load reads the config file at path, or returns an empty Config if it
// doesn't exist yet (the file is created on first Save).
func Load(path string) (*Config, error) {
	c := &Config{Path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return nil, err
	}
	text := strings.TrimSuffix(string(data), "\n")
	if text == "" {
		return c, nil
	}
	for _, raw := range strings.Split(text, "\n") {
		c.Lines = append(c.Lines, classify(raw))
	}
	return c, nil
}

func classify(raw string) Line {
	trimmed := strings.TrimSpace(raw)
	switch {
	case trimmed == "":
		return Line{Raw: raw, Kind: LineBlank}
	case directiveRe.MatchString(trimmed):
		m := directiveRe.FindStringSubmatch(trimmed)
		return Line{Raw: raw, Kind: LineDirective, Key: m[1], Value: m[2]}
	case disabledDirectiveRe.MatchString(trimmed):
		m := disabledDirectiveRe.FindStringSubmatch(trimmed)
		return Line{Raw: raw, Kind: LineDisabledDirective, Key: m[1], Value: m[2]}
	default:
		return Line{Raw: raw, Kind: LineComment}
	}
}

// Get returns the effective value for key: the last active directive
// wins, matching ghostty's own last-write-wins semantics.
func (c *Config) Get(key string) (value string, found bool) {
	for _, l := range c.Lines {
		if l.Kind == LineDirective && l.Key == key {
			value, found = l.Value, true
		}
	}
	return value, found
}

// GetAll returns every active value set for key, in file order. Useful for
// repeatable directives like keybind or font-family.
func (c *Config) GetAll(key string) []string {
	var values []string
	for _, l := range c.Lines {
		if l.Kind == LineDirective && l.Key == key {
			values = append(values, l.Value)
		}
	}
	return values
}

const addedHeader = "# Added by boo"

// Set updates key to value. If the key already has one or more active
// directive lines, the last one is updated in place and any earlier
// duplicates are removed (single-value semantics). Otherwise a new line is
// appended, under a "# Added by boo" marker comment that's created once.
func (c *Config) Set(key, value string) {
	last := -1
	for i, l := range c.Lines {
		if l.Kind == LineDirective && l.Key == key {
			last = i
		}
	}
	newLine := Line{Raw: fmt.Sprintf("%s = %s", key, value), Kind: LineDirective, Key: key, Value: value}
	if last >= 0 {
		c.Lines[last] = newLine
		// drop earlier duplicates so single-value keys don't end up
		// with stale, overridden lines lingering in the file
		out := c.Lines[:0:0]
		for i, l := range c.Lines {
			if i != last && l.Kind == LineDirective && l.Key == key {
				continue
			}
			out = append(out, l)
		}
		c.Lines = out
		return
	}
	c.append(key, newLine)
}

// Add appends an additional value for a repeatable key (e.g. keybind,
// font-family) without touching any existing lines for that key.
func (c *Config) Add(key, value string) {
	c.append(key, Line{Raw: fmt.Sprintf("%s = %s", key, value), Kind: LineDirective, Key: key, Value: value})
}

func (c *Config) append(key string, line Line) {
	if len(c.Lines) == 0 || !c.hasHeader() {
		if len(c.Lines) > 0 {
			c.Lines = append(c.Lines, Line{Kind: LineBlank})
		}
		c.Lines = append(c.Lines, Line{Raw: addedHeader, Kind: LineComment})
	}
	c.Lines = append(c.Lines, line)
}

func (c *Config) hasHeader() bool {
	for _, l := range c.Lines {
		if l.Kind == LineComment && strings.TrimSpace(l.Raw) == addedHeader {
			return true
		}
	}
	return false
}

// Unset comments out any active directive lines for key, reverting it to
// ghostty's built-in default without deleting the line (so the prior value
// isn't lost).
func (c *Config) Unset(key string) {
	for i, l := range c.Lines {
		if l.Kind == LineDirective && l.Key == key {
			c.Lines[i] = Line{Raw: "#" + l.Raw, Kind: LineDisabledDirective, Key: key, Value: l.Value}
		}
	}
}

// Unquote strips a single layer of matching double quotes from a config
// value, e.g. `"Catppuccin Mocha"` -> `Catppuccin Mocha`. Values are stored
// and displayed as raw file text otherwise, quotes and all.
func Unquote(s string) string {
	if len(s) >= 2 && strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) {
		return s[1 : len(s)-1]
	}
	return s
}

// Save writes the config back to disk, creating parent directories as
// needed.
func (c *Config) Save() error {
	if err := os.MkdirAll(filepath.Dir(c.Path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	for _, l := range c.Lines {
		b.WriteString(l.Raw)
		b.WriteByte('\n')
	}
	return os.WriteFile(c.Path, []byte(b.String()), 0o644)
}
