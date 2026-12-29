package printer

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
)

// These run in test/linux, which sets up the printers.
func realCUPS(t *testing.T) (*CUPS, context.Context) {
	t.Helper()
	if os.Getenv("RUAMFLOW_TEST_LINUX") == "" {
		t.Skip("needs test/linux")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	return NewCUPS(), ctx
}

// plug switches a network printer on and returns what each job sends to it.
func plug(t *testing.T, port string) <-chan []byte {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	jobs := make(chan []byte, 8)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			b, _ := io.ReadAll(c) // a broken job shows up in the checks
			c.Close()
			jobs <- b
		}
	}()
	return jobs
}

func next(t *testing.T, jobs <-chan []byte) []byte {
	t.Helper()
	select {
	case b := <-jobs:
		return b
	case <-time.After(10 * time.Second):
		t.Fatal("nothing reached the printer")
		return nil
	}
}

func queued(t *testing.T, id string) string {
	t.Helper()
	out, err := exec.Command("lpstat", "-o", id).Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// marks is a white page with a black square whose corner is at x, y in mm.
func marks(t *testing.T, size config.Size, dpi, x, y, side float64) []byte {
	t.Helper()
	px := func(mm float64) int { return int(mm*dpi/25.4 + 0.5) }
	m := image.NewGray(image.Rect(0, 0, px(size.W), px(size.H)))
	for i := range m.Pix {
		m.Pix[i] = 255
	}
	for j := px(y); j < px(y+side); j++ {
		for i := px(x); i < px(x+side); i++ {
			m.SetGray(i, j, color.Gray{})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// black returns the box around the dark pixels, in mm.
func black(w, h int, dpi float64, dark func(x, y int) bool) (x0, y0, x1, y1 float64) {
	a, b, c, d := w, h, -1, -1
	for y := range h {
		for x := range w {
			if dark(x, y) {
				a, b, c, d = min(a, x), min(b, y), max(c, x), max(d, y)
			}
		}
	}
	mm := func(n int) float64 { return float64(n) * 25.4 / dpi }
	return mm(a), mm(b), mm(c + 1), mm(d + 1)
}

func TestCUPSList(t *testing.T) {
	c, ctx := realCUPS(t)
	list, err := c.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Info{}
	for _, p := range list {
		got[p.ID] = p
	}
	if p := got["Label"]; p.State != Ready || p.DPI != 203 {
		t.Errorf("label printer: %+v", p)
	}
	if !got["Laser"].Default {
		t.Errorf("default printer: %+v", list)
	}
}

// The label driver's own output says where every dot goes.
func TestLabelLandsWhereItShould(t *testing.T) {
	c, ctx := realCUPS(t)
	jobs := plug(t, "9101")
	for _, size := range []config.Size{{W: 80, H: 50}, {W: 100, H: 75}, {W: 50.8, H: 25.4}} {
		doc := Doc{Title: "RX-1", Size: size, Pages: [][]byte{marks(t, size, 203, 10, 5, 12)}, Copies: 2}
		if err := c.Print(ctx, "Label", doc); err != nil {
			t.Fatalf("%v: %v", size, err)
		}
		labels := zpl(t, next(t, jobs))
		if len(labels) != 2 {
			t.Fatalf("%v: %d labels, want 2", size, len(labels))
		}
		l := labels[1]
		x0, y0, x1, y1 := black(l.w, l.h, 203, l.dark)
		for name, d := range map[string]float64{"left": x0 - 10, "top": y0 - 5, "right": x1 - 22, "bottom": y1 - 17} {
			if math.Abs(d) > tolerance {
				t.Errorf("%v: %s is %.2f mm off", size, name, d)
			}
		}
		// CUPS itself swaps in the driver's nearest size, up to 1.8 mm away.
		if w, h := float64(l.w)*25.4/203, float64(l.h)*25.4/203; math.Abs(w-size.W) > 2.5 || math.Abs(h-size.H) > 2.5 {
			t.Errorf("%v came out as %.1f x %.1f mm", size, w, h)
		}
		t.Logf("%v: square at %.2f,%.2f to %.2f,%.2f on %dx%d dots", size, x0, y0, x1, y1, l.w, l.h)
	}
}

func TestA4LandsWhereItShould(t *testing.T) {
	c, ctx := realCUPS(t)
	jobs := plug(t, "9102")
	size := config.Size{W: 210, H: 297}
	doc := Doc{Title: "B-1", Size: size, Pages: [][]byte{marks(t, size, 150, 20, 30, 40), marks(t, size, 150, 20, 30, 40)}, Copies: 1, Offset: config.Offset{X: 3, Y: -2}}
	if err := c.Print(ctx, "Laser", doc); err != nil {
		t.Fatal(err)
	}
	toPNG := exec.Command("pdftoppm", "-r", "150", "-gray", "-f", "2", "-l", "2", "-png", "-")
	toPNG.Stdin = bytes.NewReader(next(t, jobs))
	out, err := toPNG.Output()
	if err != nil {
		t.Fatal(err)
	}
	m, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("no second page: %v", err)
	}
	b := m.Bounds()
	x0, y0, x1, y1 := black(b.Dx(), b.Dy(), 150, func(x, y int) bool { r, _, _, _ := m.At(x, y).RGBA(); return r < 0x8000 })
	for name, d := range map[string]float64{"left": x0 - 23, "top": y0 - 28, "right": x1 - 63, "bottom": y1 - 68} {
		if d < -0.4 || d > 0.4 {
			t.Errorf("%s is %.2f mm off", name, d)
		}
	}
}

func TestSizeTheDriverLacksIsRefused(t *testing.T) {
	c, ctx := realCUPS(t)
	size := config.Size{W: 250, H: 400}
	err := c.Print(ctx, "Label", Doc{Size: size, Pages: [][]byte{marks(t, size, 100, 1, 1, 1)}, Copies: 1})
	if !errors.Is(err, fault.SizeUnsupported) || queued(t, "Label") != "" {
		t.Fatalf("%v", err)
	}
	if err := c.Print(ctx, "Nothing", Doc{Size: size, Copies: 1}); !errors.Is(err, fault.PrinterMissing) {
		t.Fatalf("%v", err)
	}
}

func TestDrawerPulse(t *testing.T) {
	c, ctx := realCUPS(t)
	pulse := []byte{0x1b, 'p', 0, 25, 250}
	// Switched off: the drawer must not open later, when nobody is there.
	if err := c.Raw(ctx, "Label", pulse); !errors.Is(err, fault.DrawerFailed) || queued(t, "Label") != "" {
		t.Errorf("printer switched off: %v, queue %q", err, queued(t, "Label"))
	}
	jobs := plug(t, "9101")
	if err := c.Raw(ctx, "Label", pulse); err != nil {
		t.Fatal(err)
	}
	if got := next(t, jobs); !bytes.Equal(got, pulse) {
		t.Fatalf("%q", got)
	}
	run := func(name string, args ...string) {
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %s", name, out)
		}
	}
	run("cupsdisable", "Label")
	defer run("cupsenable", "Label")
	if err := c.Raw(ctx, "Label", pulse); !errors.Is(err, fault.PrinterNotReady) {
		t.Errorf("a stopped printer: %v", err)
	}
	if q := queued(t, "Label"); q != "" {
		t.Errorf("a pulse is left for later: %s", q)
	}
	short, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	size := config.Size{W: 80, H: 50}
	err := c.Print(short, "Label", Doc{Size: size, Pages: [][]byte{marks(t, size, 203, 1, 1, 1)}, Copies: 1})
	if !errors.Is(err, ErrOutcomeUnknown) {
		t.Errorf("stopped while waiting: %v", err)
	}
	run("cancel", "-a", "Label")
}

type bitmap struct {
	w, h int
	rows [][]byte
}

func (b bitmap) dark(x, y int) bool { return b.rows[y][x/8]&(0x80>>(x%8)) != 0 }

var graphic = regexp.MustCompile(`~DGR:CUPS\.GRF,(\d+),(\d+),`)

// zpl reads the graphics in a label printer's language. A letter repeats the hex
// digit after it, a comma fills the row with white and a colon repeats a row.
func zpl(t *testing.T, out []byte) []bitmap {
	t.Helper()
	var labels []bitmap
	for _, at := range graphic.FindAllSubmatchIndex(out, -1) {
		total, _ := strconv.Atoi(string(out[at[2]:at[3]]))
		stride, _ := strconv.Atoi(string(out[at[4]:at[5]]))
		b := bitmap{w: stride * 8, h: total / stride}
		row, repeat := []byte{}, 0
		push := func(hex []byte) {
			line := make([]byte, stride)
			for i, c := range hex {
				v, _ := strconv.ParseUint(string(c), 16, 8)
				line[i/2] |= byte(v) << (4 * (1 - i%2))
			}
			b.rows = append(b.rows, line)
		}
		for _, c := range out[at[1]:] {
			if len(b.rows) == b.h {
				break
			}
			switch {
			case c >= 'G' && c <= 'Y':
				repeat += int(c-'G') + 1
			case c >= 'g' && c <= 'z':
				repeat += (int(c-'g') + 1) * 20
			case c == ',':
				push(row)
				row = row[:0]
			case c == ':':
				b.rows = append(b.rows, b.rows[len(b.rows)-1])
			case c == '^' || c == '~':
				t.Fatalf("graphic ended after %d of %d rows", len(b.rows), b.h)
			case c > ' ':
				row = append(row, bytes.Repeat([]byte{c}, max(repeat, 1))...)
				repeat = 0
				if len(row) >= stride*2 {
					push(row)
					row = row[:0]
				}
			}
		}
		labels = append(labels, b)
	}
	return labels
}
