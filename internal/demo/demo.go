// Package demo holds made-up devices, for tests and for building web apps
// without hardware. The person on the card does not exist.
package demo

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"sync"
	"time"

	"github.com/somprasongd/go-thai-smartcard/v6/pkg/apdu"
	"github.com/somprasongd/go-thai-smartcard/v6/pkg/transport"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
	"github.com/ruamflow/agent/internal/printer"
	"github.com/ruamflow/agent/internal/scan"
)

// Printer remembers what it was told to print.
type Printer struct {
	mu     sync.Mutex
	State  map[string]printer.State
	Docs   []printer.Doc
	Pulses [][]byte
	// Before runs before each document, and its error becomes the result.
	Before func(ctx context.Context, doc printer.Doc) error
}

// Printers every demo has.
var printers = []printer.Info{
	{ID: "Demo_Label", Name: "Demo Label 203 dpi", DPI: 203},
	{ID: "Demo_Receipt", Name: "Demo Receipt 80 mm", DPI: 203},
	{ID: "Demo_A4", Name: "Demo A4", DPI: 600, Default: true},
}

func (p *Printer) List(context.Context) ([]printer.Info, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := append([]printer.Info(nil), printers...)
	for i := range out {
		out[i].State = printer.Ready
		if s := p.State[out[i].ID]; s != "" {
			out[i].State = s
		}
	}
	return out, nil
}

// Set changes what a printer reports.
func (p *Printer) Set(id string, s printer.State) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.State == nil {
		p.State = map[string]printer.State{}
	}
	p.State[id] = s
}

func (p *Printer) Print(ctx context.Context, id string, doc printer.Doc) error {
	if !known(id) {
		return fault.PrinterMissing
	}
	p.mu.Lock()
	before := p.Before
	p.mu.Unlock()
	if before != nil {
		if err := before(ctx, doc); err != nil {
			return err
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Docs = append(p.Docs, doc)
	return nil
}

func (p *Printer) Raw(_ context.Context, id string, data []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !known(id) {
		return fault.PrinterMissing
	}
	if p.State[id].Trouble() {
		return fault.PrinterNotReady
	}
	p.Pulses = append(p.Pulses, data)
	return nil
}

// Printed returns the documents so far.
func (p *Printer) Printed() []printer.Doc {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]printer.Doc(nil), p.Docs...)
}

// Pulsed returns how often the drawer was opened.
func (p *Printer) Pulsed() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.Pulses)
}

func known(id string) bool {
	for _, p := range printers {
		if p.ID == id {
			return true
		}
	}
	return false
}

// Scanner feeds two sheets.
type Scanner struct{}

func (Scanner) List(context.Context) ([]scan.Device, error) {
	return []scan.Device{{ID: "demo", Name: "Demo Scanner", Feeder: true}}, nil
}

func (Scanner) Scan(ctx context.Context, device string, _ scan.Options, page func([]byte)) error {
	if device != "demo" {
		return fault.ScannerMissing
	}
	for range 2 {
		b, err := printer.TestPage(config.Size{W: 210, H: 297}, 100)
		if err != nil {
			return err
		}
		page(b)
	}
	return nil
}

// The two people who have a demo card. No real number starts with 0.
const (
	First  = "0000000000001"
	Second = "0000000000002"
)

// CardReader is a reader whose card is in while Present says so.
type CardReader struct {
	Present func() bool
	// CID is the number on the card. Without it every card is the same one.
	CID func() string
	// Opened and Closed count sessions, to show the reader is free when nobody listens.
	mu             sync.Mutex
	opened, closed int
}

// Open satisfies card.NewWith.
func (r *CardReader) Open() (transport.Transport, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.opened++
	return &reader{r}, nil
}

// Sessions returns how many were opened and closed.
func (r *CardReader) Sessions() (opened, closed int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.opened, r.closed
}

type reader struct{ r *CardReader }

func (t *reader) ListReaders() ([]string, error)         { return []string{"Demo Reader"}, nil }
func (t *reader) Connect(string) (transport.Card, error) { return &chip{cid: t.r.CID}, nil }
func (t *reader) Close() error {
	t.r.mu.Lock()
	defer t.r.mu.Unlock()
	t.r.closed++
	return nil
}
func (t *reader) WaitCardPresent(ctx context.Context, _ []string) (int, error) {
	return t.wait(ctx, true)
}
func (t *reader) WaitCardRemove(ctx context.Context, _ []string) (int, error) {
	return t.wait(ctx, false)
}

func (t *reader) wait(ctx context.Context, want bool) (int, error) {
	for range 40 {
		if t.r.Present() == want {
			return 0, nil
		}
		select {
		case <-ctx.Done():
			return -1, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
	return -1, transport.ErrCardTimeout
}

// chip answers the commands of a Thai ID card.
type chip struct {
	cid  func() string
	next []byte
}

func (*chip) Status() (transport.Status, error) {
	return transport.Status{Atr: []byte{0x3b, 0x78, 0x18}}, nil
}
func (*chip) Disconnect() error { return nil }

func (c *chip) Transmit(cmd []byte) ([]byte, error) {
	if len(cmd) > 1 && cmd[1] == 0xc0 { // GET RESPONSE
		return append(c.next, 0x90, 0x00), nil
	}
	p := apdu.PersonalCMD
	cid := First
	if c.cid != nil {
		cid = c.cid()
	}
	thaiName, english, born, sex := "นาย#ทดสอบ##ระบบดี", "Mr.#Thotsop##Rabopdee", "25270312", "1"
	if cid == Second {
		thaiName, english, born, sex = "นางสาว#ตัวอย่าง##ใจดี", "Miss#Tuayang##Jaidee", "25350720", "2"
	}
	for want, value := range map[*[]byte]string{
		&p.Cid:        cid,
		&p.NameThai:   thaiName,
		&p.NameEng:    english,
		&p.Dob:        born,
		&p.Gender:     sex,
		&p.CardIssuer: "ท้องถิ่นเขตตัวอย่าง",
		&p.IssueDate:  "25650101",
		&p.ExpireDate: "99999999",
		&p.Address:    "99/1#หมู่ที่ 4#ซอยตัวอย่าง#ถนนทดสอบ#ตำบลในเมือง#อำเภอเมือง#จังหวัดขอนแก่น",
	} {
		if bytes.Equal(cmd, *want) {
			c.next = thai(value)
			return []byte{0x61, byte(len(c.next))}, nil
		}
	}
	for i, want := range p.FaceImage {
		if bytes.Equal(cmd, want) {
			face, start := portrait(), i*255
			c.next = nil
			if start < len(face) {
				c.next = append(c.next, face[start:min(start+255, len(face))]...)
			}
			return []byte{0x61, byte(len(c.next))}, nil
		}
	}
	if bytes.Equal(cmd, p.Select) {
		return []byte{0x61, 0x0a}, nil
	}
	return nil, errors.New("demo card: unknown command")
}

// thai encodes text as TIS-620, the encoding on the card.
func thai(s string) []byte {
	var out []byte
	for _, r := range s {
		if r >= 0x0e00 {
			r = r - 0x0e00 + 0xa0
		}
		out = append(out, byte(r))
	}
	return out
}

var portrait = sync.OnceValue(func() []byte {
	m := image.NewGray(image.Rect(0, 0, 100, 120))
	for y := range 120 {
		for x := range 100 {
			head := (x-50)*(x-50)+(y-45)*(y-45) < 24*24
			body := (x-50)*(x-50)*2+(y-125)*(y-125)*2 < 60*60*2
			v := uint8(225)
			if head || body {
				v = 120
			}
			m.SetGray(x, y, color.Gray{Y: v})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, &jpeg.Options{Quality: 60}); err != nil {
		panic(err) // a fixed image into memory
	}
	return b.Bytes()
})
