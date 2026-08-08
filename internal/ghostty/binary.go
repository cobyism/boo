// Package ghostty shells out to the ghostty binary to discover config
// options, themes, and to locate/read/write the user's config file.
package ghostty

import (
	"errors"
	"os/exec"
)

// ErrNotFound is returned when the ghostty binary cannot be located.
var ErrNotFound = errors.New("ghostty binary not found in PATH or standard locations")

// candidatePaths are checked in order when ghostty isn't on PATH.
var candidatePaths = []string{
	"/Applications/Ghostty.app/Contents/MacOS/ghostty",
	"/usr/local/bin/ghostty",
	"/opt/homebrew/bin/ghostty",
	"/usr/bin/ghostty",
}

// BinaryPath resolves the path to the ghostty executable.
func BinaryPath() (string, error) {
	if p, err := exec.LookPath("ghostty"); err == nil {
		return p, nil
	}
	for _, p := range candidatePaths {
		if _, err := exec.LookPath(p); err == nil {
			return p, nil
		}
		if fileExists(p) {
			return p, nil
		}
	}
	return "", ErrNotFound
}

func run(args ...string) (string, error) {
	bin, err := BinaryPath()
	if err != nil {
		return "", err
	}
	out, err := exec.Command(bin, args...).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
