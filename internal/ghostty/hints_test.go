package ghostty

import (
	"strings"
	"testing"
)

func TestComputeHints(t *testing.T) {
	cases := []struct {
		name        string
		doc         string
		platform    string
		since       string
		generateCmd string
		notes       []string
	}{
		{
			name:        "generate command",
			doc:         "The font families to use.\n\nYou can generate the list of valid values using the CLI:\n\n    ghostty +list-fonts",
			generateCmd: "ghostty +list-fonts",
		},
		{
			name:     "trailing platform phrasing",
			doc:      "Some setting.\n\nGTK only.\n\nAvailable since: 1.1.0",
			platform: "GTK",
			since:    "1.1.0",
		},
		{
			name:     "leading platform phrasing",
			doc:      "Some setting. This is only supported on macOS.",
			platform: "macOS",
		},
		{
			name:     "contrastive clause excludes the other platform",
			doc:      "Control the auto-update functionality. This is only supported on macOS currently, since Linux builds are distributed via package managers that are not centrally controlled.",
			platform: "macOS",
		},
		{
			name:  "restart note",
			doc:   "Some setting. On macOS, changing this configuration requires restarting Ghostty completely.",
			notes: []string{"requires restarting Ghostty to take effect"},
		},
		{
			name:  "cannot reload note",
			doc:   "Some setting. Warning: This setting cannot be reloaded at runtime. You must fully restart Ghostty.",
			notes: []string{"cannot be reloaded at runtime — requires restarting Ghostty", "requires restarting Ghostty to take effect"},
		},
		{
			name: "no signal",
			doc:  "A perfectly ordinary setting with no restrictions or gotchas.",
		},
		{
			name:     "bullet-only platform note doesn't restrict the whole setting",
			doc:      "Pick a mode.\n\nValid values are:\n\n  * `native`\n  * `non-native` - (macOS only) Start in non-native fullscreen.",
			platform: "",
		},
		{
			name: "empty doc",
			doc:  "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := computeHints(tc.doc)
			if h.Platform != tc.platform {
				t.Errorf("Platform = %q, want %q", h.Platform, tc.platform)
			}
			if h.Since != tc.since {
				t.Errorf("Since = %q, want %q", h.Since, tc.since)
			}
			if h.GenerateCmd != tc.generateCmd {
				t.Errorf("GenerateCmd = %q, want %q", h.GenerateCmd, tc.generateCmd)
			}
			if strings.Join(h.Notes, "; ") != strings.Join(tc.notes, "; ") {
				t.Errorf("Notes = %v, want %v", h.Notes, tc.notes)
			}
		})
	}
}
