package ghostty

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureConfig = `# My ghostty config
# tuned over the years

font-size = 13
font-size = 14
theme = "Catppuccin Mocha"

#cursor-style = block
keybind = ctrl+a=select_all
keybind = ctrl+b=select_none
`

func loadFixture(t *testing.T) *Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(fixtureConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func saved(t *testing.T, c *Config) string {
	t.Helper()
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(c.Path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLoadSaveRoundTrip(t *testing.T) {
	c := loadFixture(t)
	if got := saved(t, c); got != fixtureConfig {
		t.Errorf("round trip changed the file:\n--- want ---\n%s--- got ---\n%s", fixtureConfig, got)
	}
}

func TestLoadMissingFile(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "nope", "config"))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Lines) != 0 {
		t.Errorf("expected empty config, got %d lines", len(c.Lines))
	}
}

func TestGetLastWins(t *testing.T) {
	c := loadFixture(t)
	v, found := c.Get("font-size")
	if !found || v != "14" {
		t.Errorf("Get(font-size) = %q, %v; want \"14\", true", v, found)
	}
	if _, found := c.Get("cursor-style"); found {
		t.Error("Get(cursor-style) found a disabled directive")
	}
	if _, found := c.Get("no-such-key"); found {
		t.Error("Get(no-such-key) reported found")
	}
}

func TestGetAll(t *testing.T) {
	c := loadFixture(t)
	got := c.GetAll("keybind")
	want := []string{"ctrl+a=select_all", "ctrl+b=select_none"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("GetAll(keybind) = %v; want %v", got, want)
	}
}

func TestSetUpdatesInPlaceAndDropsDuplicates(t *testing.T) {
	c := loadFixture(t)
	c.Set("font-size", "16")

	if got := c.GetAll("font-size"); len(got) != 1 || got[0] != "16" {
		t.Fatalf("after Set, GetAll(font-size) = %v; want [16]", got)
	}
	out := saved(t, c)
	if strings.Contains(out, "font-size = 13") || strings.Contains(out, "font-size = 14") {
		t.Errorf("stale font-size lines left behind:\n%s", out)
	}
	if !strings.Contains(out, "font-size = 16") {
		t.Errorf("new value missing:\n%s", out)
	}
	// untouched lines must survive verbatim
	for _, keep := range []string{"# My ghostty config", "#cursor-style = block", "keybind = ctrl+a=select_all"} {
		if !strings.Contains(out, keep) {
			t.Errorf("line %q lost on Set:\n%s", keep, out)
		}
	}
}

func TestSetNewKeyAppendsUnderHeaderOnce(t *testing.T) {
	c := loadFixture(t)
	c.Set("cursor-style-blink", "false")
	c.Set("window-padding-x", "4")

	out := saved(t, c)
	if n := strings.Count(out, addedHeader); n != 1 {
		t.Errorf("expected exactly one %q header, got %d:\n%s", addedHeader, n, out)
	}
	idx := strings.Index(out, addedHeader)
	tail := out[idx:]
	if !strings.Contains(tail, "cursor-style-blink = false") || !strings.Contains(tail, "window-padding-x = 4") {
		t.Errorf("appended keys not under header:\n%s", out)
	}
}

func TestSetOnEmptyConfig(t *testing.T) {
	c := &Config{Path: filepath.Join(t.TempDir(), "config")}
	c.Set("theme", "ENCOM")

	out := saved(t, c)
	want := addedHeader + "\ntheme = ENCOM\n"
	if out != want {
		t.Errorf("empty-config Set wrote:\n%q\nwant:\n%q", out, want)
	}
}

func TestAddKeepsExistingValues(t *testing.T) {
	c := loadFixture(t)
	c.Add("keybind", "ctrl+c=copy_to_clipboard")
	got := c.GetAll("keybind")
	if len(got) != 3 || got[2] != "ctrl+c=copy_to_clipboard" {
		t.Errorf("GetAll(keybind) after Add = %v", got)
	}
}

func TestUnsetCommentsOutWithoutDeleting(t *testing.T) {
	c := loadFixture(t)
	c.Unset("font-size")

	if _, found := c.Get("font-size"); found {
		t.Error("font-size still active after Unset")
	}
	out := saved(t, c)
	if !strings.Contains(out, "#font-size = 13") || !strings.Contains(out, "#font-size = 14") {
		t.Errorf("Unset should preserve prior values as comments:\n%s", out)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		raw  string
		kind LineKind
		key  string
	}{
		{"", LineBlank, ""},
		{"   ", LineBlank, ""},
		{"# just a comment", LineComment, ""},
		{"font-size = 14", LineDirective, "font-size"},
		{"font-size=14", LineDirective, "font-size"},
		{"  font-size  =  14  ", LineDirective, "font-size"},
		{"#font-size = 14", LineDisabledDirective, "font-size"},
		{"# font-size = 14", LineDisabledDirective, "font-size"},
		{"not a directive at all", LineComment, ""},
	}
	for _, tc := range cases {
		got := classify(tc.raw)
		if got.Kind != tc.kind || got.Key != tc.key {
			t.Errorf("classify(%q) = kind %v key %q; want kind %v key %q", tc.raw, got.Kind, got.Key, tc.kind, tc.key)
		}
	}
}

func TestUnquote(t *testing.T) {
	cases := map[string]string{
		`"Catppuccin Mocha"`: "Catppuccin Mocha",
		`ENCOM`:              "ENCOM",
		`""`:                 "",
		`"`:                  `"`,
		`"half`:              `"half`,
	}
	for in, want := range cases {
		if got := Unquote(in); got != want {
			t.Errorf("Unquote(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestSaveCreatesParentDirs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deeply", "nested", "config")
	c := &Config{Path: path}
	c.Set("theme", "ENCOM")
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
