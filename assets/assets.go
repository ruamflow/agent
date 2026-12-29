// Package assets holds the tray icons.
package assets

import "embed"

//go:embed tray-*.ico tray-*.png
var files embed.FS

// Tray returns the icon for a state, as ICO for Windows and PNG elsewhere.
func Tray(state string, ico bool) []byte {
	ext := ".png"
	if ico {
		ext = ".ico"
	}
	return read("tray-" + state + ext)
}

// TrayMac returns the single-colour icon for a state. macOS paints it white or
// black to suit the menu bar, like the icons of its own apps.
func TrayMac(state string) []byte { return read("tray-mac-" + state + ".png") }

func read(name string) []byte {
	b, err := files.ReadFile(name)
	if err != nil {
		panic(err) // the states are fixed at build time
	}
	return b
}
