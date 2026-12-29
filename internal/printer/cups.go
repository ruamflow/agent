package printer

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/user"
	"strings"
	"time"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
	"github.com/ruamflow/agent/internal/printer/ipp"
)

// CUPS drives the print system of macOS and Linux. It speaks IPP to the local
// server, so it needs no C library and no command line tools.
type CUPS struct {
	ipp  *ipp.Client
	user string
	path func(id string) string
	poll time.Duration
}

var cupsSockets = []string{"/private/var/run/cupsd", "/run/cups/cups.sock", "/var/run/cups/cups.sock"}

// NewCUPS connects through the local socket, or to port 631 without one.
func NewCUPS() *CUPS {
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		for _, s := range cupsSockets {
			if _, err := os.Stat(s); err == nil {
				return d.DialContext(ctx, "unix", s)
			}
		}
		return d.DialContext(ctx, "tcp", "127.0.0.1:631")
	}
	name := "ruamflow"
	if u, err := user.Current(); err == nil {
		name = u.Username
	}
	return &CUPS{
		ipp:  &ipp.Client{HTTP: &http.Client{Transport: &http.Transport{DialContext: dial}}, Base: "http://localhost"},
		user: name,
		path: func(id string) string { return "/printers/" + url.PathEscape(id) },
		poll: 500 * time.Millisecond,
	}
}

func (c *CUPS) target(id string) []ipp.Attr {
	return []ipp.Attr{
		ipp.A(ipp.TagURI, "printer-uri", "ipp://localhost"+c.path(id)),
		ipp.A(ipp.TagName, "requesting-user-name", c.user),
	}
}

func (c *CUPS) List(ctx context.Context) ([]Info, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	want := ipp.A(ipp.TagKeyword, "requested-attributes", "printer-name", "printer-info", "printer-state",
		"printer-state-reasons", "printer-resolution-default", "printer-is-accepting-jobs")
	groups, err := c.ipp.Do(ctx, ipp.CUPSGetPrinters, "/", []ipp.Attr{want}, nil, nil)
	if errors.Is(err, ipp.NotFound) {
		return nil, nil // CUPS answers "not found" when there are no printers
	}
	if err != nil {
		return nil, err
	}
	def := ""
	if g, err := c.ipp.Do(ctx, ipp.CUPSGetDefault, "/", []ipp.Attr{want}, nil, nil); err == nil && len(g) > 0 {
		def = g[0].Str("printer-name")
	}
	var out []Info
	for _, g := range groups {
		id := g.Str("printer-name")
		if id == "" {
			continue
		}
		name := g.Str("printer-info")
		if name == "" {
			name = id
		}
		out = append(out, Info{ID: id, Name: name, Default: id == def, State: cupsState(g), DPI: cupsDPI(g)})
	}
	return out, nil
}

func cupsDPI(g ipp.Group) int {
	if v := g["printer-resolution-default"]; len(v) > 0 {
		if r, ok := v[0].(ipp.Resolution); ok {
			if r.Units == 4 { // dots per centimetre
				return r.X * 254 / 100
			}
			return r.X
		}
	}
	return 0
}

func cupsState(g ipp.Group) State {
	for _, v := range g["printer-state-reasons"] {
		reason, _ := v.(string)
		switch {
		case strings.HasPrefix(reason, "media-empty"), strings.HasPrefix(reason, "media-needed"):
			return PaperOut
		case strings.HasPrefix(reason, "media-jam"):
			return PaperJam
		case strings.HasPrefix(reason, "door-open"), strings.HasPrefix(reason, "cover-open"):
			return DoorOpen
		case strings.HasPrefix(reason, "offline"), strings.HasPrefix(reason, "shutdown"):
			return Offline
		case strings.HasPrefix(reason, "paused"):
			return Paused
		}
	}
	if v := g["printer-is-accepting-jobs"]; len(v) > 0 && v[0] == false {
		return Paused
	}
	switch g.Int("printer-state") {
	case 3:
		return Ready
	case 4:
		return Busy
	case 5:
		return Failed
	}
	return Unknown
}

// media finds the IPP name for a paper size. PWG names end in the size, such as
// iso_a4_210x297mm or na_letter_8.5x11in.
func media(want config.Size, names []any) (name string, paper config.Size, rotated, ok bool) {
	var list []string
	var papers []config.Size
	var low, high config.Size
	for _, v := range names {
		s, _ := v.(string)
		p, valid := pwgSize(s)
		switch {
		case !valid:
		case strings.HasPrefix(s, "custom_min_"):
			low = p
		case strings.HasPrefix(s, "custom_max_"):
			high = p
		default:
			list, papers = append(list, s), append(papers, p)
		}
	}
	exact := want
	exact.Roll = false
	i, turned, known := fit(exact, papers)
	if known && (!turned || !label(want)) {
		return list[i], papers[i], turned, true
	}
	inside := func(w, h float64) bool {
		return high.W > 0 && w >= low.W-tolerance && w <= high.W+tolerance && h >= low.H-tolerance && h <= high.H+tolerance
	}
	custom := func(w, h float64) string { return fmt.Sprintf("custom_%gx%gmm_%gx%gmm", w, h, w, h) }
	if inside(want.W, want.H) {
		return custom(want.W, want.H), config.Size{W: want.W, H: want.H}, false, true
	}
	if known {
		return list[i], papers[i], turned, true
	}
	if inside(want.H, want.W) {
		return custom(want.H, want.W), config.Size{W: want.H, H: want.W}, true, true
	}
	if i, rot, ok := fit(want, papers); ok {
		return list[i], papers[i], rot, true
	}
	return "", config.Size{}, false, false
}

func pwgSize(name string) (config.Size, bool) {
	dims := name[strings.LastIndexByte(name, '_')+1:]
	unit := 1.0
	switch {
	case strings.HasSuffix(dims, "in"):
		unit = 25.4
	case !strings.HasSuffix(dims, "mm"):
		return config.Size{}, false
	}
	var w, h float64
	if _, err := fmt.Sscanf(dims[:len(dims)-2], "%fx%f", &w, &h); err != nil || w <= 0 || h <= 0 {
		return config.Size{}, false
	}
	return config.Size{W: w * unit, H: h * unit}, true
}

func (c *CUPS) Print(ctx context.Context, id string, doc Doc) error {
	g, err := c.printer(ctx, id)
	if err != nil {
		return err
	}
	name, paper, rotated, ok := media(doc.Size, g["media-supported"])
	if !ok {
		return fault.SizeUnsupported
	}
	pdf, err := writePDF(doc, paper, rotated)
	if err != nil {
		return err
	}
	job, err := c.send(ctx, id, doc.Title, "application/pdf", []ipp.Attr{
		ipp.A(ipp.TagKeyword, "media", name),
		ipp.A(ipp.TagKeyword, "print-scaling", "none"),
		ipp.A(ipp.TagKeyword, "sides", "one-sided"),
	}, pdf)
	if err != nil {
		return err
	}
	return c.wait(ctx, id, job)
}

func (c *CUPS) printer(ctx context.Context, id string) (ipp.Group, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	op := append(c.target(id), ipp.A(ipp.TagKeyword, "requested-attributes",
		"media-supported", "printer-state", "printer-state-reasons", "printer-is-accepting-jobs"))
	groups, err := c.ipp.Do(ctx, ipp.GetPrinterAttributes, c.path(id), op, nil, nil)
	if errors.Is(err, ipp.NotFound) || (err == nil && len(groups) == 0) {
		return nil, fault.PrinterMissing
	}
	if err != nil {
		return nil, fault.PrintFailed
	}
	return groups[0], nil
}

func (c *CUPS) send(ctx context.Context, id, title, mime string, job []ipp.Attr, data []byte) (int, error) {
	op := append(c.target(id), ipp.A(ipp.TagName, "job-name", title), ipp.A(ipp.TagMime, "document-format", mime))
	groups, err := c.ipp.Do(ctx, ipp.PrintJob, c.path(id), op, job, data)
	var status ipp.Status
	switch {
	case errors.As(err, &status):
		return 0, fault.PrintFailed // the server answered that it did not take the job
	case err != nil:
		var dial *net.OpError
		if errors.As(err, &dial) && dial.Op == "dial" {
			return 0, fault.PrintFailed
		}
		return 0, ErrOutcomeUnknown // the job may have gone through before the connection broke
	}
	for _, g := range groups {
		if n := g.Int("job-id"); n > 0 {
			return n, nil
		}
	}
	return 0, ErrOutcomeUnknown
}

const (
	jobCanceled  = 7
	jobAborted   = 8
	jobCompleted = 9
)

func (c *CUPS) wait(ctx context.Context, id string, job int) error {
	misses := 0
	for {
		state, err := c.jobState(ctx, id, job)
		switch {
		case ctx.Err() != nil:
			return ErrOutcomeUnknown
		case err != nil:
			// The server may be restarting. Give it a while before giving up.
			if misses++; misses > 20 {
				return ErrOutcomeUnknown
			}
		case state == jobCompleted:
			return nil
		case state == jobCanceled, state == jobAborted:
			return ErrOutcomeUnknown // some pages may already be out
		default:
			misses = 0
		}
		select {
		case <-ctx.Done():
			return ErrOutcomeUnknown
		case <-time.After(c.poll):
		}
	}
}

func (c *CUPS) jobState(ctx context.Context, id string, job int) (int, error) {
	op := append(c.target(id), ipp.A(ipp.TagInteger, "job-id", job), ipp.A(ipp.TagKeyword, "requested-attributes", "job-state"))
	groups, err := c.ipp.Do(ctx, ipp.GetJobAttributes, c.path(id), op, nil, nil)
	if err != nil {
		return 0, err
	}
	if len(groups) == 0 {
		return 0, errors.New("no job in the answer")
	}
	return groups[0].Int("job-state"), nil
}

func (c *CUPS) Raw(ctx context.Context, id string, data []byte) error {
	g, err := c.printer(ctx, id)
	if err != nil {
		return err
	}
	if cupsState(g).Trouble() {
		return fault.PrinterNotReady
	}
	job, err := c.send(ctx, id, "RuamFlow", "application/vnd.cups-raw", nil, data)
	if err != nil {
		return fault.DrawerFailed
	}
	waiting, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := c.wait(waiting, id, job); err != nil {
		stop, done := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer done()
		op := append(c.target(id), ipp.A(ipp.TagInteger, "job-id", job))
		_, _ = c.ipp.Do(stop, ipp.CancelJob, c.path(id), op, nil, nil) // nothing more to do if it is already gone
		return fault.DrawerFailed
	}
	return nil
}
