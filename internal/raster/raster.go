// Package raster turns a PNG page into rows a printer driver can take.
package raster

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"github.com/ruamflow/agent/internal/fault"
)

// MaxPixels bounds the memory of one page. A3 at 300 dpi needs 17 million.
const MaxPixels = 40_000_000

// Image is a page with 1, 8 or 24 bits per pixel. One-bit rows are packed with
// the leftmost pixel in the high bit, and a set bit is white.
type Image struct {
	W, H, Bits int
	Stride     int
	Pix        []byte
}

// Check reads only the header, so an oversized image is refused before it is
// unpacked.
func Check(data []byte) (w, h int, err error) {
	c, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || c.Width < 1 || c.Height < 1 {
		return 0, 0, fault.BadImage
	}
	if c.Width > MaxPixels/c.Height {
		return 0, 0, fault.TooLarge
	}
	return c.Width, c.Height, nil
}

// Decode unpacks a page over white and picks the smallest pixel format that
// loses nothing.
func Decode(data []byte) (*Image, error) {
	if _, _, err := Check(data); err != nil {
		return nil, err
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fault.BadImage
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	gray, ok := src.(*image.Gray)
	if !ok {
		rgba := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(rgba, rgba.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
		draw.Draw(rgba, rgba.Bounds(), src, b.Min, draw.Over)
		if !isGray(rgba) {
			out := &Image{W: w, H: h, Bits: 24, Stride: w * 3, Pix: make([]byte, 0, w*h*3)}
			for i := 0; i < len(rgba.Pix); i += 4 {
				out.Pix = append(out.Pix, rgba.Pix[i], rgba.Pix[i+1], rgba.Pix[i+2])
			}
			return out, nil
		}
		gray = image.NewGray(rgba.Bounds())
		for i := range gray.Pix {
			gray.Pix[i] = rgba.Pix[i*4]
		}
	}
	out := &Image{W: w, H: h, Bits: 1, Stride: (w + 7) / 8}
	out.Pix = make([]byte, out.Stride*h)
	for y := range h {
		row := gray.Pix[y*gray.Stride : y*gray.Stride+w]
		for x, v := range row {
			switch v {
			case 0xff:
				out.Pix[y*out.Stride+x/8] |= 0x80 >> (x % 8)
			case 0:
			default:
				return grayImage(gray, w, h), nil
			}
		}
	}
	return out, nil
}

func grayImage(g *image.Gray, w, h int) *Image {
	out := &Image{W: w, H: h, Bits: 8, Stride: w, Pix: make([]byte, 0, w*h)}
	for y := range h {
		out.Pix = append(out.Pix, g.Pix[y*g.Stride:y*g.Stride+w]...)
	}
	return out
}

func isGray(m *image.RGBA) bool {
	for i := 0; i < len(m.Pix); i += 4 {
		if m.Pix[i] != m.Pix[i+1] || m.Pix[i] != m.Pix[i+2] {
			return false
		}
	}
	return true
}
