package ghostty

import (
	"os/exec"
	"runtime"
)

// ReloadConfig asks a running Ghostty instance to reload its configuration
// — the same effect as its default cmd+shift+, keybind. It targets the
// focused terminal in Ghostty's frontmost window via AppleScript (Ghostty's
// scripting dictionary exposes a "perform action" command for exactly
// this), so it's a harmless no-op error if Ghostty has no window open.
// macOS only: there's no equivalent remote-trigger on other platforms.
func ReloadConfig() error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	const script = `tell application "Ghostty" to perform action "reload_config" on (front window's selected tab's focused terminal)`
	return exec.Command("osascript", "-e", script).Run()
}
