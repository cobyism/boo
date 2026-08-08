package ghostty

import (
	"strings"
	"testing"
)

// Empty-valued lines in ghostty's output end in "= " with a trailing
// space, which splitKV depends on; built via Join so the spaces are
// explicit and can't be stripped by editors.
var fixtureShowConfig = strings.Join([]string{
	"# The font families to use.",
	"#",
	"# You can generate the list of valid values using the CLI.",
	"font-family = ",
	"font-family = Fallback Mono",
	"",
	"# Font size in points. This is a whole different paragraph of text",
	"# that keeps going.",
	"#",
	"# Second paragraph.",
	"font-size = 13",
	"",
	"# Shared doc for adjacent keys.",
	"adjust-cell-width = ",
	"adjust-cell-height = ",
	"",
	"keybind = ctrl+a=select_all",
	"keybind = ctrl+b=select_none",
	"",
	"this line has no equals sign",
	"bad key = value",
	"",
}, "\n")

func TestParseOptions(t *testing.T) {
	opts := parseOptions(fixtureShowConfig)

	byKey := make(map[string]Option, len(opts))
	for _, o := range opts {
		byKey[o.Key] = o
	}

	if _, ok := byKey["bad key"]; ok {
		t.Error("key containing a space should be rejected")
	}
	if len(opts) != 5 {
		t.Fatalf("expected 5 options, got %d: %v", len(opts), opts)
	}

	ff := byKey["font-family"]
	if !ff.Repeatable() || len(ff.Defaults) != 2 || ff.Defaults[1] != "Fallback Mono" {
		t.Errorf("font-family defaults = %v", ff.Defaults)
	}
	if ff.Default != "" {
		t.Errorf("font-family first default = %q; want empty", ff.Default)
	}
	if !strings.Contains(ff.Doc, "You can generate") {
		t.Errorf("font-family doc lost its second paragraph: %q", ff.Doc)
	}

	fs := byKey["font-size"]
	if fs.Default != "13" || fs.Repeatable() {
		t.Errorf("font-size = %+v", fs)
	}
	if fs.Summary != "Font size in points." {
		t.Errorf("summary = %q; want first sentence only", fs.Summary)
	}

	// A doc block immediately above several keys applies to each of them.
	if byKey["adjust-cell-width"].Doc != "Shared doc for adjacent keys." {
		t.Errorf("adjust-cell-width doc = %q", byKey["adjust-cell-width"].Doc)
	}
	if byKey["adjust-cell-height"].Doc != "Shared doc for adjacent keys." {
		t.Errorf("adjust-cell-height doc = %q", byKey["adjust-cell-height"].Doc)
	}

	for i := 1; i < len(opts); i++ {
		if opts[i-1].Key > opts[i].Key {
			t.Fatalf("options not sorted: %q before %q", opts[i-1].Key, opts[i].Key)
		}
	}
}

func TestSplitKV(t *testing.T) {
	cases := []struct {
		line     string
		key, val string
		ok       bool
	}{
		{"font-size = 13", "font-size", "13", true},
		{"font-family = ", "font-family", "", true},
		{"keybind = ctrl+a=select_all", "keybind", "ctrl+a=select_all", true},
		{"no equals here", "", "", false},
		{"has space = v", "", "", false},
	}
	for _, tc := range cases {
		k, v, ok := splitKV(tc.line)
		if k != tc.key || v != tc.val || ok != tc.ok {
			t.Errorf("splitKV(%q) = %q, %q, %v; want %q, %q, %v", tc.line, k, v, ok, tc.key, tc.val, tc.ok)
		}
	}
}

func TestSummarize(t *testing.T) {
	if got := summarize(""); got != "" {
		t.Errorf("summarize(\"\") = %q", got)
	}
	if got := summarize("One sentence. Two sentence.\n\nNew para."); got != "One sentence." {
		t.Errorf("summarize = %q", got)
	}
	if got := summarize("No trailing period here"); got != "No trailing period here" {
		t.Errorf("summarize = %q", got)
	}
}
