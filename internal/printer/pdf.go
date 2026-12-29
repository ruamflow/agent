package printer

import (
	"bytes"
	"compress/zlib"
	"fmt"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/raster"
)

const pointsPerMM = 72 / 25.4

// writePDF lays each page image out at its true size on paper. A PDF carries
// its own page size, so the print system has nothing left to scale.
func writePDF(doc Doc, paper config.Size, rotated bool) ([]byte, error) {
	var out bytes.Buffer
	var offsets []int
	object := func(head string, stream []byte) int {
		offsets = append(offsets, out.Len())
		n := len(offsets)
		fmt.Fprintf(&out, "%d 0 obj\n", n)
		if stream == nil {
			fmt.Fprintf(&out, "%s\n", head)
		} else {
			fmt.Fprintf(&out, "<<%s/Length %d>>\nstream\n", head, len(stream))
			out.Write(stream)
			out.WriteString("\nendstream\n")
		}
		out.WriteString("endobj\n")
		return n
	}
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")

	pw, ph := paper.W*pointsPerMM, paper.H*pointsPerMM
	w, h := doc.Size.W*pointsPerMM, doc.Size.H*pointsPerMM
	dx, dy := doc.Offset.X*pointsPerMM, doc.Offset.Y*pointsPerMM
	// Image space is the unit square with its origin at the bottom left.
	matrix := fmt.Sprintf("%.3f 0 0 %.3f %.3f %.3f", w, h, dx, ph-h-dy)
	if rotated {
		// A quarter turn clockwise: the document's top edge goes to the right.
		matrix = fmt.Sprintf("0 %.3f %.3f 0 %.3f %.3f", -w, h, pw-h-dy, ph-dx)
	}

	type leaf struct{ image, content int }
	var leaves []leaf
	for _, data := range doc.Pages {
		m, err := raster.Decode(data)
		if err != nil {
			return nil, err
		}
		space, bits := "/DeviceGray", m.Bits
		if bits == 24 {
			space, bits = "/DeviceRGB", 8
		}
		img := object(fmt.Sprintf("/Type/XObject/Subtype/Image/Width %d/Height %d/ColorSpace%s/BitsPerComponent %d/Filter/FlateDecode",
			m.W, m.H, space, bits), deflate(m.Pix))
		content := object("", fmt.Appendf(nil, "q %s cm /P Do Q", matrix))
		leaves = append(leaves, leaf{img, content})
	}

	// Copies are pages that share the same image, so they cost almost nothing
	// and always come out collated.
	total := doc.copiesLeft() * len(leaves)
	parent := len(offsets) + total + 1
	var kids bytes.Buffer
	for range doc.copiesLeft() {
		for _, l := range leaves {
			n := object(fmt.Sprintf("<</Type/Page/Parent %d 0 R/MediaBox[0 0 %.3f %.3f]/Resources<</XObject<</P %d 0 R>>>>/Contents %d 0 R>>",
				parent, pw, ph, l.image, l.content), nil)
			fmt.Fprintf(&kids, "%d 0 R ", n)
		}
	}
	object(fmt.Sprintf("<</Type/Pages/Count %d/Kids[%s]>>", total, kids.String()), nil)
	root := object(fmt.Sprintf("<</Type/Catalog/Pages %d 0 R/ViewerPreferences<</PrintScaling/None>>>>", parent), nil)

	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<</Size %d/Root %d 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, root, xref)
	return out.Bytes(), nil
}

func deflate(b []byte) []byte {
	var out bytes.Buffer
	z := zlib.NewWriter(&out)
	z.Write(b) // a bytes.Buffer never fails
	z.Close()
	return out.Bytes()
}
