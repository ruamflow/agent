package printer

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
	"github.com/ruamflow/agent/internal/raster"
)

var (
	winspool = windows.NewLazySystemDLL("winspool.drv")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")

	pEnumPrinters       = winspool.NewProc("EnumPrintersW")
	pGetDefaultPrinter  = winspool.NewProc("GetDefaultPrinterW")
	pOpenPrinter        = winspool.NewProc("OpenPrinterW")
	pClosePrinter       = winspool.NewProc("ClosePrinter")
	pGetPrinter         = winspool.NewProc("GetPrinterW")
	pDocumentProperties = winspool.NewProc("DocumentPropertiesW")
	pDeviceCapabilities = winspool.NewProc("DeviceCapabilitiesW")
	pGetJob             = winspool.NewProc("GetJobW")
	pSetJob             = winspool.NewProc("SetJobW")
	pStartDocPrinter    = winspool.NewProc("StartDocPrinterW")
	pStartPagePrinter   = winspool.NewProc("StartPagePrinter")
	pWritePrinter       = winspool.NewProc("WritePrinter")
	pEndPagePrinter     = winspool.NewProc("EndPagePrinter")
	pEndDocPrinter      = winspool.NewProc("EndDocPrinter")

	pCreateDC          = gdi32.NewProc("CreateDCW")
	pCreateIC          = gdi32.NewProc("CreateICW")
	pDeleteDC          = gdi32.NewProc("DeleteDC")
	pGetDeviceCaps     = gdi32.NewProc("GetDeviceCaps")
	pStartDoc          = gdi32.NewProc("StartDocW")
	pStartPage         = gdi32.NewProc("StartPage")
	pEndPage           = gdi32.NewProc("EndPage")
	pEndDoc            = gdi32.NewProc("EndDoc")
	pAbortDoc          = gdi32.NewProc("AbortDoc")
	pSetStretchBltMode = gdi32.NewProc("SetStretchBltMode")
	pStretchDIBits     = gdi32.NewProc("StretchDIBits")
)

type printerInfo2 struct {
	server, printer, share, port, driver, comment, location *uint16
	devMode                                                 unsafe.Pointer
	sepFile, processor, datatype, parameters                *uint16
	security                                                unsafe.Pointer
	attributes, priority, defaultPriority                   uint32
	startTime, untilTime, status, jobs, averagePPM          uint32
}

type jobInfo1 struct {
	id                                                     uint32
	printer, machine, user, document, datatype, statusText *uint16
	status, priority, position, total, printed             uint32
	submitted                                              windows.Systemtime
}

type docInfo struct {
	size                   int32
	name, output, datatype *uint16
	kind                   uint32
}

type docInfo1 struct{ name, output, datatype *uint16 }

// Spooler drives the Windows print system through GDI.
type Spooler struct {
	mu  sync.Mutex
	dpi map[string]int
}

// System returns the driver for this operating system.
func System() Driver { return &Spooler{dpi: map[string]int{}} }

func (s *Spooler) List(ctx context.Context) ([]Info, error) {
	const localAndConnections = 2 | 4
	var need, count uint32
	pEnumPrinters.Call(localAndConnections, 0, 2, 0, 0, uintptr(unsafe.Pointer(&need)), uintptr(unsafe.Pointer(&count)))
	if need == 0 {
		return nil, nil
	}
	buf := make([]uint64, need/8+1) // uint64 keeps the structs aligned
	ok, _, err := pEnumPrinters.Call(localAndConnections, 0, 2, uintptr(unsafe.Pointer(&buf[0])), uintptr(need),
		uintptr(unsafe.Pointer(&need)), uintptr(unsafe.Pointer(&count)))
	if ok == 0 {
		return nil, fmt.Errorf("EnumPrinters: %w", err)
	}
	def := defaultPrinter()
	var out []Info
	for _, p := range unsafe.Slice((*printerInfo2)(unsafe.Pointer(&buf[0])), count) {
		name := windows.UTF16PtrToString(p.printer)
		out = append(out, Info{ID: name, Name: name, Default: name == def, State: spoolState(p.status, p.attributes)})
	}
	runtime.KeepAlive(buf)
	s.fillDPI(ctx, out)
	return out, nil
}

func defaultPrinter() string {
	var buf [512]uint16
	n := uint32(len(buf))
	if ok, _, _ := pGetDefaultPrinter.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); ok == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:])
}

// fillDPI asks each driver once. A driver that hangs only loses its own answer.
func (s *Spooler) fillDPI(ctx context.Context, list []Info) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for i := range list {
		name := list[i].ID
		s.mu.Lock()
		dpi, known := s.dpi[name]
		if !known {
			s.dpi[name] = 0
		}
		s.mu.Unlock()
		if !known {
			done := make(chan int, 1)
			go func() {
				n := askDPI(name)
				s.mu.Lock()
				s.dpi[name] = n
				s.mu.Unlock()
				done <- n
			}()
			select {
			case dpi = <-done:
			case <-ctx.Done():
			}
		}
		list[i].DPI = dpi
	}
}

func askDPI(name string) int {
	ic, _, _ := pCreateIC.Call(uintptr(unsafe.Pointer(wide("WINSPOOL"))), uintptr(unsafe.Pointer(wide(name))), 0, 0)
	if ic == 0 {
		return 0
	}
	defer pDeleteDC.Call(ic)
	return caps(ic, capDPIX)
}

func spoolState(status, attributes uint32) State {
	switch {
	case status&0x8 != 0:
		return PaperJam
	case status&(0x10|0x40) != 0:
		return PaperOut
	case status&0x400000 != 0:
		return DoorOpen
	case status&(0x80|0x1000) != 0 || attributes&0x400 != 0:
		return Offline
	case status&0x1 != 0:
		return Paused
	case status&(0x2|0x100000) != 0:
		return Failed
	case status&(0x200|0x400|0x4000) != 0:
		return Busy
	}
	return Ready
}

// wide converts a name for a system call. The conversion to uintptr has to stay
// in the call itself, or the string may be freed before the call reads it.
func wide(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		p = new(uint16) // a name with a NUL inside matches no printer
	}
	return p
}

func openPrinter(name string) (uintptr, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, fault.PrinterMissing
	}
	var h uintptr
	if ok, _, _ := pOpenPrinter.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&h)), 0); ok == 0 {
		return 0, fault.PrinterMissing
	}
	return h, nil
}

const (
	capDPIX, capDPIY          = 88, 90
	capPaperW, capPaperH      = 110, 111
	capMarginX, capMarginY    = 112, 113
	dmOrientation             = 0x1
	dmPaperSize               = 0x2
	dmPaperLength             = 0x4
	dmPaperWidth              = 0x8
	dmScale, dmCopies         = 0x10, 0x100
	dmDuplex, dmFormName      = 0x1000, 0x10000
	paperUser                 = 256
	dmOut, dmIn               = 2, 8
	dcPapers, dcPaperSize     = 2, 3
	jobDeleting, jobDeleted   = 0x4, 0x100
	jobPrinted, jobComplete   = 0x80, 0x1000
	jobControlDelete          = 5
	stretchPlain, stretchFine = 3, 4
)

func caps(dc uintptr, index int) int {
	n, _, _ := pGetDeviceCaps.Call(dc, uintptr(index))
	return int(int32(n))
}

// paper is one way to ask the driver for the document's size.
type paper struct {
	id            uint16
	width, length float64 // only for a custom size
	rotated       bool
}

// papers lists the ways to try, best first: a size the driver already knows, a
// custom size, then longer paper for a roll.
func papers(name string, want config.Size) []paper {
	ids, sizes := driverPapers(name)
	exact := want
	exact.Roll = false
	out := []paper{{id: paperUser, width: want.W, length: want.H}}
	if i, rot, ok := fit(exact, sizes); ok {
		named := paper{id: ids[i], rotated: rot}
		if rot && label(want) {
			out = append(out, named)
		} else {
			out = []paper{named, out[0]}
		}
	}
	if want.Roll {
		if i, rot, ok := fit(want, sizes); ok {
			out = append(out, paper{id: ids[i], rotated: rot})
		}
	}
	return out
}

func driverPapers(name string) ([]uint16, []config.Size) {
	n, _, _ := pDeviceCapabilities.Call(uintptr(unsafe.Pointer(wide(name))), 0, dcPapers, 0, 0)
	if int32(n) <= 0 {
		return nil, nil
	}
	ids := make([]uint16, n)
	points := make([][2]int32, n)
	a, _, _ := pDeviceCapabilities.Call(uintptr(unsafe.Pointer(wide(name))), 0, dcPapers, uintptr(unsafe.Pointer(&ids[0])), 0)
	b, _, _ := pDeviceCapabilities.Call(uintptr(unsafe.Pointer(wide(name))), 0, dcPaperSize, uintptr(unsafe.Pointer(&points[0])), 0)
	if a != n || b != n {
		return nil, nil
	}
	sizes := make([]config.Size, n)
	for i, p := range points {
		sizes[i] = config.Size{W: float64(p[0]) / 10, H: float64(p[1]) / 10}
	}
	return ids, sizes
}

// openDC creates a device context whose page really has the wanted size.
func openDC(h uintptr, name string, want config.Size) (uintptr, error) {
	size, _, _ := pDocumentProperties.Call(0, h, uintptr(unsafe.Pointer(wide(name))), 0, 0, 0)
	if int32(size) < 220 {
		return 0, fault.PrintFailed
	}
	base := make([]byte, size)
	if r, _, _ := pDocumentProperties.Call(0, h, uintptr(unsafe.Pointer(wide(name))), uintptr(unsafe.Pointer(&base[0])), 0, dmOut); int32(r) < 0 {
		return 0, fault.PrintFailed
	}
	le := binary.LittleEndian
	for _, p := range papers(name, want) {
		mode := append([]byte(nil), base...)
		fields := le.Uint32(mode[72:]) &^ (dmPaperLength | dmPaperWidth | dmFormName)
		fields |= dmOrientation | dmPaperSize | dmScale | dmCopies | dmDuplex
		orientation := uint16(1)
		if p.rotated {
			orientation = 2
		}
		if p.id == paperUser {
			fields |= dmPaperLength | dmPaperWidth
			le.PutUint16(mode[80:], uint16(math.Round(p.length*10)))
			le.PutUint16(mode[82:], uint16(math.Round(p.width*10)))
		}
		le.PutUint32(mode[72:], fields)
		le.PutUint16(mode[76:], orientation)
		le.PutUint16(mode[78:], p.id)
		le.PutUint16(mode[84:], 100) // scale in percent
		le.PutUint16(mode[86:], 1)   // copies are sent as pages
		le.PutUint16(mode[94:], 1)   // one-sided
		merged := make([]byte, size)
		r, _, _ := pDocumentProperties.Call(0, h, uintptr(unsafe.Pointer(wide(name))), uintptr(unsafe.Pointer(&merged[0])), uintptr(unsafe.Pointer(&mode[0])), dmIn|dmOut)
		if int32(r) < 0 {
			continue
		}
		dc, _, _ := pCreateDC.Call(uintptr(unsafe.Pointer(wide("WINSPOOL"))), uintptr(unsafe.Pointer(wide(name))), 0, uintptr(unsafe.Pointer(&merged[0])))
		if dc == 0 {
			continue
		}
		// Drivers often accept a size and then use their own. Trust the page
		// they report, not the answer above.
		w := float64(caps(dc, capPaperW)) * 25.4 / float64(max(caps(dc, capDPIX), 1))
		l := float64(caps(dc, capPaperH)) * 25.4 / float64(max(caps(dc, capDPIY), 1))
		if near(w, want.W) && (near(l, want.H) || want.Roll && l >= want.H) {
			return dc, nil
		}
		pDeleteDC.Call(dc)
	}
	return 0, fault.SizeUnsupported
}

func (s *Spooler) Print(ctx context.Context, name string, doc Doc) error {
	pages := make([]*dib, len(doc.Pages))
	for i, data := range doc.Pages {
		m, err := raster.Decode(data)
		if err != nil {
			return err
		}
		pages[i] = newDIB(m)
	}
	job, err := s.draw(name, doc, pages)
	if err != nil {
		return err
	}
	return s.wait(ctx, name, job)
}

func (s *Spooler) draw(name string, doc Doc, pages []*dib) (uint32, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h, err := openPrinter(name)
	if err != nil {
		return 0, err
	}
	defer pClosePrinter.Call(h)
	dc, err := openDC(h, name, doc.Size)
	if err != nil {
		return 0, err
	}
	defer pDeleteDC.Call(dc)

	title, err := windows.UTF16PtrFromString(doc.Title)
	if err != nil {
		return 0, fault.Invalid
	}
	info := docInfo{name: title}
	info.size = int32(unsafe.Sizeof(info))
	job, _, _ := pStartDoc.Call(dc, uintptr(unsafe.Pointer(&info)))
	if int32(job) <= 0 {
		return 0, fault.PrintFailed
	}
	dpmX, dpmY := float64(caps(dc, capDPIX))/25.4, float64(caps(dc, capDPIY))/25.4
	x := int32(math.Round(doc.Offset.X*dpmX)) - int32(caps(dc, capMarginX))
	y := int32(math.Round(doc.Offset.Y*dpmY)) - int32(caps(dc, capMarginY))
	w, l := int32(math.Round(doc.Size.W*dpmX)), int32(math.Round(doc.Size.H*dpmY))
	for range doc.copiesLeft() {
		for _, p := range pages {
			if !p.page(dc, x, y, w, l) {
				pAbortDoc.Call(dc)
				return 0, ErrOutcomeUnknown // earlier pages may already be out
			}
		}
	}
	if r, _, _ := pEndDoc.Call(dc); int32(r) <= 0 {
		return 0, ErrOutcomeUnknown
	}
	return uint32(job), nil
}

// dib is a bottom-up bitmap, the layout every printer driver accepts.
type dib struct {
	w, h int32
	head []byte
	pix  []byte
}

func newDIB(m *raster.Image) *dib {
	stride := (m.W*m.Bits + 31) / 32 * 4
	d := &dib{w: int32(m.W), h: int32(m.H), head: make([]byte, 40), pix: make([]byte, stride*m.H)}
	le := binary.LittleEndian
	le.PutUint32(d.head[0:], 40)
	le.PutUint32(d.head[4:], uint32(m.W))
	le.PutUint32(d.head[8:], uint32(m.H))
	le.PutUint16(d.head[12:], 1)
	le.PutUint16(d.head[14:], uint16(m.Bits))
	switch m.Bits {
	case 1:
		d.head = append(d.head, 0, 0, 0, 0, 255, 255, 255, 0)
	case 8:
		for i := range 256 {
			d.head = append(d.head, byte(i), byte(i), byte(i), 0)
		}
	}
	for y := range m.H {
		row := d.pix[(m.H-1-y)*stride:]
		copy(row, m.Pix[y*m.Stride:(y+1)*m.Stride])
		if m.Bits == 24 {
			for x := range m.W {
				row[x*3], row[x*3+2] = row[x*3+2], row[x*3]
			}
		}
	}
	return d
}

func (d *dib) page(dc uintptr, x, y, w, h int32) bool {
	if r, _, _ := pStartPage.Call(dc); int32(r) <= 0 {
		return false
	}
	mode := uintptr(stretchFine)
	if abs(w-d.w) <= 2 && abs(h-d.h) <= 2 {
		mode, w, h = stretchPlain, d.w, d.h // drawn for this print head: keep every dot
	}
	pSetStretchBltMode.Call(dc, mode)
	const copyPixels = 0x00CC0020
	r, _, _ := pStretchDIBits.Call(dc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, uintptr(d.w), uintptr(d.h),
		uintptr(unsafe.Pointer(&d.pix[0])), uintptr(unsafe.Pointer(&d.head[0])), 0, copyPixels)
	if int32(r) <= 0 {
		return false
	}
	r, _, _ = pEndPage.Call(dc)
	return int32(r) > 0
}

func abs(n int32) int32 { return max(n, -n) }

// wait follows the job until the spooler has nothing left to send.
func (s *Spooler) wait(ctx context.Context, name string, job uint32) error {
	h, err := openPrinter(name)
	if err != nil {
		return ErrOutcomeUnknown
	}
	defer pClosePrinter.Call(h)
	var last uint32
	for {
		status, found := jobStatus(h, job)
		switch {
		case !found && last&(jobDeleting|jobDeleted) != 0:
			return ErrOutcomeUnknown
		case !found, status&(jobPrinted|jobComplete) != 0:
			return nil
		}
		last = status
		select {
		case <-ctx.Done():
			return ErrOutcomeUnknown
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func jobStatus(h uintptr, job uint32) (uint32, bool) {
	var need uint32
	pGetJob.Call(h, uintptr(job), 1, 0, 0, uintptr(unsafe.Pointer(&need)))
	if need == 0 {
		return 0, false
	}
	buf := make([]uint64, need/8+1)
	ok, _, _ := pGetJob.Call(h, uintptr(job), 1, uintptr(unsafe.Pointer(&buf[0])), uintptr(need), uintptr(unsafe.Pointer(&need)))
	if ok == 0 {
		return 0, false
	}
	return (*jobInfo1)(unsafe.Pointer(&buf[0])).status, true
}

func (s *Spooler) Raw(ctx context.Context, name string, data []byte) error {
	h, err := openPrinter(name)
	if err != nil {
		return err
	}
	defer pClosePrinter.Call(h)
	if printerState(h).Trouble() {
		return fault.PrinterNotReady
	}
	title, _ := windows.UTF16PtrFromString("RuamFlow")
	raw, _ := windows.UTF16PtrFromString("RAW")
	info := docInfo1{name: title, datatype: raw}
	job, _, _ := pStartDocPrinter.Call(h, 1, uintptr(unsafe.Pointer(&info)))
	if job == 0 {
		return fault.DrawerFailed
	}
	pStartPagePrinter.Call(h)
	var written uint32
	ok, _, _ := pWritePrinter.Call(h, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&written)))
	pEndPagePrinter.Call(h)
	pEndDocPrinter.Call(h)

	waiting, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if ok == 0 || int(written) != len(data) || s.wait(waiting, name, uint32(job)) != nil {
		pSetJob.Call(h, job, 0, 0, jobControlDelete)
		return fault.DrawerFailed
	}
	return nil
}

func printerState(h uintptr) State {
	var need uint32
	pGetPrinter.Call(h, 2, 0, 0, uintptr(unsafe.Pointer(&need)))
	if need == 0 {
		return Unknown
	}
	buf := make([]uint64, need/8+1)
	if ok, _, _ := pGetPrinter.Call(h, 2, uintptr(unsafe.Pointer(&buf[0])), uintptr(need), uintptr(unsafe.Pointer(&need))); ok == 0 {
		return Unknown
	}
	p := (*printerInfo2)(unsafe.Pointer(&buf[0]))
	return spoolState(p.status, p.attributes)
}
