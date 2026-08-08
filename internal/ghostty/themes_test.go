package ghostty

import "testing"

func TestParseThemes(t *testing.T) {
	raw := "0x96f (resources)\nWeird (Name) (config)\nNo Source Theme\n\n"
	themes := parseThemes(raw)
	want := []Theme{
		{Name: "0x96f", Source: "resources"},
		{Name: "Weird (Name)", Source: "config"},
		{Name: "No Source Theme", Source: ""},
	}
	if len(themes) != len(want) {
		t.Fatalf("got %d themes, want %d: %v", len(themes), len(want), themes)
	}
	for i := range want {
		if themes[i] != want[i] {
			t.Errorf("theme %d = %+v; want %+v", i, themes[i], want[i])
		}
	}
}
