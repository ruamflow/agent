package assets

import (
	"bytes"
	"image/png"
	"testing"
)

// macOS keeps only the transparency of the menu bar icon. A coloured or solid
// square picture would show as a blob.
func TestMacIconsAreBlackOnTransparent(t *testing.T) {
	seen := map[string]string{}
	for _, state := range []string{"ready", "busy", "attention", "paused", "error"} {
		data := TrayMac(state)
		if other, ok := seen[string(data)]; ok {
			t.Errorf("%s looks the same as %s", state, other)
		}
		seen[string(data)] = state
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(state, err)
		}
		solid, clear := 0, 0
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				r, g, b, a := img.At(x, y).RGBA()
				if r|g|b != 0 {
					t.Fatalf("%s: colour at %d,%d", state, x, y)
				}
				switch a {
				case 0:
					clear++
				case 0xffff:
					solid++
				}
			}
		}
		if solid < 100 || clear < 100 {
			t.Errorf("%s: %d solid and %d clear pixels", state, solid, clear)
		}
	}
}
