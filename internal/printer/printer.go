// Package printer talks to the printers the current user can see.
package printer

import (
	"context"
	"errors"
	"math"

	"github.com/ruamflow/agent/internal/config"
)

// State is what the printer reports. Many printers report nothing useful.
type State string

const (
	Ready    State = "ready"
	Busy     State = "busy"
	PaperOut State = "paper-out"
	PaperJam State = "paper-jam"
	DoorOpen State = "door-open"
	Offline  State = "offline"
	Paused   State = "paused"
	Failed   State = "error"
	Unknown  State = "unknown"
)

// Trouble reports whether a person has to do something at the printer.
func (s State) Trouble() bool {
	switch s {
	case PaperOut, PaperJam, DoorOpen, Offline, Paused, Failed:
		return true
	}
	return false
}

// Info describes one printer. DPI is 0 when the driver does not say.
type Info struct {
	ID      string
	Name    string
	Default bool
	State   State
	DPI     int
}

// Doc is a document made of one PNG per page. Every page fills Size exactly.
type Doc struct {
	Title     string
	Size      config.Size
	Pages     [][]byte
	FirstCopy int // 1 unless some copies already came out
	Copies    int
	Offset    config.Offset
}

func (d Doc) copiesLeft() int { return d.Copies - max(d.FirstCopy, 1) + 1 }

// ErrOutcomeUnknown means the printer may or may not have printed the document,
// so nobody may print it again without looking at the paper.
var ErrOutcomeUnknown = errors.New("printer: outcome unknown")

// Driver is one operating system's print system.
type Driver interface {
	List(ctx context.Context) ([]Info, error)
	// Print returns once the system has passed the whole document to the
	// printer. Any error other than ErrOutcomeUnknown means nothing came out.
	Print(ctx context.Context, id string, doc Doc) error
	// Raw sends bytes past the driver. It never leaves them queued for later.
	Raw(ctx context.Context, id string, data []byte) error
}

// tolerance is how far a driver's paper may differ from the document, in mm.
const tolerance = 1.0

func near(a, b float64) bool { return math.Abs(a-b) <= tolerance }

// label reports whether a document is a label rather than a sheet. A roll of
// labels feeds one way, so a driver's size that needs turning is the wrong one
// while it also takes the exact size. A sheet in a tray is the other way round.
func label(s config.Size) bool { return max(s.W, s.H) < 200 }

// fit picks the paper to use from the sizes a driver offers. rotated means the
// document has to be turned to sit on the paper.
func fit(want config.Size, papers []config.Size) (index int, rotated, ok bool) {
	for i, p := range papers {
		if near(p.W, want.W) && near(p.H, want.H) {
			return i, false, true
		}
	}
	for i, p := range papers {
		if near(p.H, want.W) && near(p.W, want.H) {
			return i, true, true
		}
	}
	if want.Roll {
		best := -1
		for i, p := range papers {
			if near(p.W, want.W) && p.H >= want.H && (best < 0 || p.H < papers[best].H) {
				best = i
			}
		}
		return best, false, best >= 0
	}
	return 0, false, false
}
