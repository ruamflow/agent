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
	b, err := files.ReadFile("tray-" + state + ext)
	if err != nil {
		panic(err) // the states are fixed at build time
	}
	return b
}
