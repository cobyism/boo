package ghostty

import (
	"path/filepath"
	"testing"
)

func TestParseThemeFile(t *testing.T) {
	tc, err := parseThemeFile(filepath.Join("testdata", "Sample Theme"))
	if err != nil {
		t.Fatal(err)
	}

	if tc.Background != "#282a36" {
		t.Errorf("bare hex background not normalized: %q", tc.Background)
	}
	if tc.Foreground != "#f8f8f2" || tc.CursorColor != "#f8f8f2" {
		t.Errorf("fg/cursor = %q / %q", tc.Foreground, tc.CursorColor)
	}
	if tc.SelectionBg != "#44475a" || tc.SelectionFg != "#ffffff" {
		t.Errorf("selection = %q / %q", tc.SelectionBg, tc.SelectionFg)
	}
	if tc.Palette[0] != "#21222c" {
		t.Errorf("palette[0] = %q", tc.Palette[0])
	}
	if tc.Palette[1] != "#ff5555" {
		t.Errorf("bare hex palette entry not normalized: %q", tc.Palette[1])
	}
	if tc.Palette[15] != "#ffffff" {
		t.Errorf("palette[15] = %q", tc.Palette[15])
	}
	// out-of-range and non-numeric indices are ignored; unset slots stay empty
	if tc.Palette[9] != "" {
		t.Errorf("palette[9] should be unset, got %q", tc.Palette[9])
	}
}

func TestLoadThemeColorsMissing(t *testing.T) {
	if _, err := LoadThemeColors("definitely-not-a-real-theme-name-xyz"); err == nil {
		t.Error("expected an error for a nonexistent theme")
	}
}

func TestNormalizeHex(t *testing.T) {
	cases := map[string]string{"282a36": "#282a36", "#fff": "#fff", "": "", " #abc ": "#abc"}
	for in, want := range cases {
		if got := normalizeHex(in); got != want {
			t.Errorf("normalizeHex(%q) = %q; want %q", in, got, want)
		}
	}
}
