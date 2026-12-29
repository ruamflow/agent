package printer

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/ruamflow/agent/internal/config"
)

// TestPage draws a page to measure with a ruler: a frame 5 mm inside the paper
// edge, with a tick every millimetre.
func TestPage(size config.Size, dpi int) ([]byte, error) {
	if dpi < 100 || dpi > 600 {
		dpi = 300
	}
	px := func(mm float64) int { return int(math.Round(mm * float64(dpi) / 25.4)) }
	w, h := px(size.W), px(size.H)
	m := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.White, color.Black})
	fill := func(x0, y0, x1, y1 int) {
		draw.Draw(m, image.Rect(x0, y0, x1, y1), image.NewUniform(color.Black), image.Point{}, draw.Src)
	}

	const inset = 5.0
	line := max(px(0.25), 1)
	l, t, r, b := px(inset), px(inset), px(size.W-inset), px(size.H-inset)
	fill(l, t, r, t+line)
	fill(l, b-line, r, b)
	fill(l, t, l+line, b)
	fill(r-line, t, r, b)
	tick := func(i int) int {
		if i%10 == 0 {
			return px(3)
		}
		if i%5 == 0 {
			return px(2)
		}
		return px(1)
	}
	for i := 0; float64(i) <= size.W-2*inset; i++ {
		fill(px(inset+float64(i)), t, px(inset+float64(i))+max(line/2, 1), t+tick(i))
	}
	for i := 0; float64(i) <= size.H-2*inset; i++ {
		fill(l, px(inset+float64(i)), l+tick(i), px(inset+float64(i))+max(line/2, 1))
	}
	scale := max(px(2.5)/13, 1)
	text(m, fmt.Sprintf("%g x %g mm", size.W, size.H), l+px(5), t+px(5), scale)
	text(m, "frame is 5 mm from each edge", l+px(5), t+px(5)+15*scale, max(scale/2, 1))

	var out bytes.Buffer
	err := png.Encode(&out, m)
	return out.Bytes(), err
}

// text draws with the built-in 7x13 font, enlarged by whole pixels.
func text(dst draw.Image, s string, x, y, scale int) {
	face := basicfont.Face7x13
	src := image.NewGray(image.Rect(0, 0, len(s)*7, 13))
	(&font.Drawer{Dst: src, Src: image.White, Face: face, Dot: fixed.P(0, 11)}).DrawString(s)
	for sy := range 13 {
		for sx := range src.Rect.Dx() {
			if src.GrayAt(sx, sy).Y > 0 {
				at := image.Rect(x+sx*scale, y+sy*scale, x+(sx+1)*scale, y+(sy+1)*scale)
				draw.Draw(dst, at, image.Black, image.Point{}, draw.Src)
			}
		}
	}
}
