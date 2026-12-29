package printer

import (
	"testing"

	"github.com/ruamflow/agent/internal/config"
)

func TestMedia(t *testing.T) {
	label := []any{"oe_w227h142_80x50mm", "custom_min_20x15mm", "custom_max_108x300mm"}
	turned := []any{"custom_40x60mm_40x60mm", "custom_min_20x15mm", "custom_max_108x300mm"}
	big := []any{"iso_a4_210x297mm", "custom_min_76x127mm", "custom_max_330x482mm"}
	laser := []any{"iso_a4_210x297mm", "na_letter_8.5x11in"}
	receipt := []any{"om_80x297mm_80x297mm", "om_80x3276mm_80x3276mm"}
	for name, c := range map[string]struct {
		want    config.Size
		offered []any
		media   string
		rotated bool
	}{
		"named size":              {config.Size{W: 80, H: 50}, label, "oe_w227h142_80x50mm", false},
		"custom size":             {config.Size{W: 100, H: 75}, label, "custom_100x75mm_100x75mm", false},
		"label size turned":       {config.Size{W: 60, H: 40}, turned, "custom_60x40mm_60x40mm", false},
		"sheet size turned":       {config.Size{W: 297, H: 210}, big, "iso_a4_210x297mm", true},
		"too wide unless turned":  {config.Size{W: 150, H: 100}, label, "custom_100x150mm_100x150mm", true},
		"larger than the printer": {config.Size{W: 210, H: 297}, label, "", false},
		"landscape":               {config.Size{W: 297, H: 210}, laser, "iso_a4_210x297mm", true},
		"label on a laser":        {config.Size{W: 80, H: 50}, laser, "", false},
		"roll":                    {config.Size{W: 80, H: 200, Roll: true}, receipt, "om_80x297mm_80x297mm", false},
		"long roll":               {config.Size{W: 80, H: 600, Roll: true}, receipt, "om_80x3276mm_80x3276mm", false},
		"same length, not a roll": {config.Size{W: 80, H: 200}, receipt, "", false},
	} {
		media, _, rotated, _ := media(c.want, c.offered)
		if media != c.media || rotated != c.rotated {
			t.Errorf("%s: %q rotated=%v, want %q rotated=%v", name, media, rotated, c.media, c.rotated)
		}
	}
}
