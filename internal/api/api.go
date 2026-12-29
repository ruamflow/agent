// Package api serves the contract in api/openapi.yaml to paired sites.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ruamflow/agent/internal/card"
	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
	"github.com/ruamflow/agent/internal/printer"
	"github.com/ruamflow/agent/internal/queue"
	"github.com/ruamflow/agent/internal/scan"
)

// Server answers paired sites.
type Server struct {
	Version  string
	Store    *config.Store
	Pairing  *Pairing
	Printers printer.Driver
	Queue    *queue.Queue
	Drawer   *Drawer
	Cards    *card.Service
	Scans    *scan.Service
	Paused   func() bool
}

type siteHandler func(w http.ResponseWriter, r *http.Request, site *config.Site) error

// Handler returns the routes under /v1.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	open := func(pattern string, h func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if err := h(w, r); err != nil {
				Fail(w, err)
			}
		})
	}
	paired := func(pattern string, allowed func(config.Allow) bool, h siteHandler) {
		open(pattern, func(w http.ResponseWriter, r *http.Request) error {
			token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			site := s.site(r.Header.Get("Origin"), token)
			if site == nil {
				return fault.Unpaired
			}
			if allowed != nil && !allowed(site.Allow) {
				return fault.FeatureOff
			}
			return h(w, r, site)
		})
	}
	prints := func(a config.Allow) bool { return a.Print }
	drawer := func(a config.Allow) bool { return a.Drawer }
	cards := func(a config.Allow) bool { return a.Card }
	scans := func(a config.Allow) bool { return a.Scan }

	open("GET /v1/health", s.health)
	open("POST /v1/pair", s.pair)
	paired("DELETE /v1/pair", nil, s.unpair)
	paired("GET /v1/status", nil, s.status)
	paired("PUT /v1/purposes", prints, s.putPurposes)
	paired("GET /v1/printers", prints, s.listPrinters)
	paired("GET /v1/print-jobs", prints, s.listJobs)
	paired("PUT /v1/print-jobs/{id}", prints, s.putJob)
	paired("GET /v1/print-jobs/{id}", prints, s.getJob)
	paired("DELETE /v1/print-jobs/{id}", prints, s.cancelJob)
	paired("POST /v1/print-jobs/{id}/resume", prints, s.resumeJob)
	paired("PUT /v1/drawer-openings/{id}", drawer, s.openDrawer)
	paired("GET /v1/card-events", cards, s.cardEvents)
	paired("GET /v1/devices", scans, s.listScanners)
	paired("POST /v1/jobs", scans, s.startScan)
	paired("GET /v1/jobs/{id}/pages/{n}", scans, s.scanPage)
	paired("DELETE /v1/jobs/{id}", scans, s.cancelScan)
	open("/v1/", func(http.ResponseWriter, *http.Request) error { return fault.NotFound })
	return browser(mux)
}

// browser lets through only real sites and answers their CORS questions. A site
// that is not paired still learns that it is not paired, because every route
// checks the token itself.
func browser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if !ValidOrigin(origin) {
			Fail(w, fault.Forbidden)
			return
		}
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Allow-Private-Network", "true")
			h.Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// LocalHost refuses requests sent to another name that resolves to this machine
// (DNS rebinding).
func LocalHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if host != "127.0.0.1" && host != "localhost" {
			Fail(w, fault.Forbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ValidOrigin accepts https sites, and http only from this machine.
func ValidOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || origin != u.Scheme+"://"+u.Host {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")
}

var statuses = map[string]int{
	fault.Internal.Code: 500, fault.Invalid.Code: 400, fault.NotFound.Code: 404, fault.Forbidden.Code: 403,
	fault.Unpaired.Code: 401, fault.FeatureOff.Code: 403, fault.Paused.Code: 503, fault.BadCode.Code: 403,
	fault.TooMany.Code: 429, fault.TooLarge.Code: 413, fault.BadImage.Code: 400, fault.NoPrinter.Code: 400,
	fault.PrinterMissing.Code: 400,
}

// Fail writes an error. Everything without its own status is a conflict with
// the state of a job or a device.
func Fail(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return // the page went away
	}
	f := fault.From(err)
	if f == fault.Internal {
		slog.Error("request", "err", err)
	}
	status, ok := statuses[f.Code]
	if !ok {
		status = http.StatusConflict
	}
	Reply(w, status, f)
}

// Reply writes a JSON body.
func Reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body) // the connection is gone if this fails
}

// Read parses a JSON body into v.
func Read(w http.ResponseWriter, r *http.Request, v any) error {
	if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
		return fault.Invalid
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		return fault.Invalid
	}
	return nil
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) error {
	Reply(w, 200, map[string]any{"app": "ruamflow-agent", "api": 1})
	return nil
}

func (s *Server) pair(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Code, Name string }
	if err := Read(w, r, &in); err != nil {
		return err
	}
	if len([]rune(in.Name)) > 60 {
		return fault.Invalid
	}
	token, err := s.Pairing.Use(r.Header.Get("Origin"), in.Name, in.Code)
	if err != nil {
		return err
	}
	Reply(w, 200, map[string]string{"token": token})
	return nil
}

func (s *Server) unpair(w http.ResponseWriter, _ *http.Request, site *config.Site) error {
	if err := Unpair(s.Store, site.Origin); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

func (s *Server) status(w http.ResponseWriter, _ *http.Request, site *config.Site) error {
	features := site.Allow
	features.Drawer = features.Drawer && s.Store.Get().Drawer.Printer != ""
	Reply(w, 200, map[string]any{"version": s.Version, "paused": s.Paused(), "features": features})
	return nil
}

var purposeID = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

func validSize(z config.Size) bool { return z.W >= 10 && z.W <= 450 && z.H >= 10 && z.H <= 3000 }

func (s *Server) putPurposes(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	var in []config.Purpose
	if err := Read(w, r, &in); err != nil {
		return err
	}
	if len(in) > 50 {
		return fault.Invalid
	}
	seen := map[string]bool{}
	for _, p := range in {
		if !purposeID.MatchString(p.ID) || seen[p.ID] || p.Name.TH == "" || p.Name.EN == "" ||
			len([]rune(p.Name.TH)) > 60 || len([]rune(p.Name.EN)) > 60 || p.Size != nil && !validSize(*p.Size) {
			return fault.Invalid
		}
		seen[p.ID] = true
	}
	type answer struct {
		ID      string  `json:"id"`
		Printer *string `json:"printer"`
	}
	out := []answer{}
	err := s.Store.Update(func(c *config.Config) error {
		live := c.Site(site.Origin)
		if live == nil {
			return fault.Unpaired
		}
		for i := range in {
			in[i].Printer = "" // only the user chooses the printer
			if old := live.Purpose(in[i].ID); old != nil {
				in[i].Printer = old.Printer
			}
			a := answer{ID: in[i].ID}
			if in[i].Printer != "" {
				a.Printer = &in[i].Printer
			}
			out = append(out, a)
		}
		live.Purposes = in
		return nil
	})
	if err != nil {
		return err
	}
	Reply(w, 200, out)
	return nil
}

func (s *Server) listPrinters(w http.ResponseWriter, r *http.Request, _ *config.Site) error {
	list, err := s.Printers.List(r.Context())
	if err != nil {
		return err
	}
	type info struct {
		ID      string        `json:"id"`
		Name    string        `json:"name"`
		Default bool          `json:"default"`
		State   printer.State `json:"state"`
		DPI     *int          `json:"dpi"`
	}
	out := []info{}
	for _, p := range list {
		i := info{ID: p.ID, Name: p.Name, Default: p.Default, State: p.State}
		if p.DPI > 0 {
			i.DPI = &p.DPI
		}
		out = append(out, i)
	}
	Reply(w, 200, out)
	return nil
}

type jobBody struct {
	ID        string       `json:"id"`
	State     queue.State  `json:"state"`
	Title     string       `json:"title"`
	Printer   string       `json:"printer"`
	Copies    int          `json:"copies"`
	Pages     int          `json:"pages"`
	CreatedAt time.Time    `json:"createdAt"`
	EndedAt   *time.Time   `json:"endedAt"`
	Error     *fault.Error `json:"error,omitempty"`
}

func body(j queue.Job) jobBody {
	return jobBody{j.ID, j.State, j.Title, j.Printer, j.Copies, j.Pages, j.CreatedAt, j.EndedAt, j.Error}
}

func (s *Server) listJobs(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	var want []string
	if v := r.URL.Query().Get("state"); v != "" {
		want = strings.Split(v, ",")
	}
	out := []jobBody{}
	for _, j := range s.Queue.List(site.Origin) {
		if (want == nil || slices.Contains(want, string(j.State))) && len(out) < 200 {
			out = append(out, body(j))
		}
	}
	Reply(w, 200, out)
	return nil
}

var uuid = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// jobID reads the id. It becomes a folder name, so nothing but a UUID may pass.
func jobID(r *http.Request) (string, error) {
	id := strings.ToLower(r.PathValue("id"))
	if !uuid.MatchString(id) {
		return "", fault.Invalid
	}
	return id, nil
}

type newJob struct {
	Purpose string
	Printer string
	Title   string
	Size    config.Size
	Copies  int
}

func (s *Server) putJob(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	id, err := jobID(r)
	if err != nil {
		return err
	}
	in, pages, err := readJob(http.MaxBytesReader(w, r.Body, queue.MaxBytes+1<<20), r.Header.Get("Content-Type"))
	if err != nil {
		return err
	}
	if in.Title == "" || len([]rune(in.Title)) > 60 || strings.ContainsFunc(in.Title, func(c rune) bool { return c < ' ' }) ||
		in.Copies < 1 || in.Copies > 99 || !validSize(in.Size) || (in.Purpose == "") == (in.Printer == "") {
		return fault.Invalid
	}
	if in.Purpose != "" {
		p := site.Purpose(in.Purpose)
		if p == nil || p.Printer == "" {
			return fault.NoPrinter
		}
		in.Printer = p.Printer
	}
	// A repeat of an accepted job gets its answer even while paused.
	if _, err := s.Queue.Get(site.Origin, id); err != nil && s.Paused() {
		return fault.Paused
	}
	job, created, err := s.Queue.Add(queue.Request{ID: id, Origin: site.Origin, Title: in.Title, Printer: in.Printer,
		Size: in.Size, Copies: in.Copies, Pages: pages})
	if err != nil {
		return err
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	Reply(w, status, body(job))
	return nil
}

func readJob(r io.Reader, contentType string) (*newJob, [][]byte, error) {
	kind, params, err := mime.ParseMediaType(contentType)
	if err != nil || kind != "multipart/form-data" {
		return nil, nil, fault.Invalid
	}
	parts := multipart.NewReader(r, params["boundary"])
	in := &newJob{Copies: 1}
	var pages [][]byte
	seen := false
	for {
		part, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, tooLarge(err)
		}
		data, err := io.ReadAll(part)
		if err != nil {
			return nil, nil, tooLarge(err)
		}
		switch part.FormName() {
		case "job":
			if seen || json.Unmarshal(data, in) != nil {
				return nil, nil, fault.Invalid
			}
			seen = true
		case "page":
			pages = append(pages, data)
		}
	}
	if !seen || len(pages) == 0 {
		return nil, nil, fault.Invalid
	}
	return in, pages, nil
}

func tooLarge(err error) error {
	var big *http.MaxBytesError
	if errors.As(err, &big) {
		return fault.TooLarge
	}
	return fault.Invalid
}

func (s *Server) getJob(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	id, err := jobID(r)
	if err != nil {
		return err
	}
	wait := 0
	if v := r.URL.Query().Get("wait"); v != "" {
		if wait, err = strconv.Atoi(v); err != nil || wait < 0 || wait > 30 {
			return fault.Invalid
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(wait)*time.Second)
	defer cancel()
	job, err := s.Queue.Wait(ctx, site.Origin, id)
	if err != nil {
		return err
	}
	Reply(w, 200, body(job))
	return nil
}

func (s *Server) cancelJob(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	id, err := jobID(r)
	if err != nil {
		return err
	}
	job, err := s.Queue.Cancel(site.Origin, id)
	if err != nil {
		return err
	}
	Reply(w, 200, body(job))
	return nil
}

func (s *Server) resumeJob(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	id, err := jobID(r)
	if err != nil {
		return err
	}
	in := struct{ FromCopy int }{1}
	if r.ContentLength != 0 {
		if err := Read(w, r, &in); err != nil {
			return err
		}
	}
	if s.Paused() {
		return fault.Paused
	}
	job, err := s.Queue.Resume(site.Origin, id, in.FromCopy)
	if err != nil {
		return err
	}
	Reply(w, 200, body(job))
	return nil
}

// Drawer opens the cash drawer through the receipt printer.
type Drawer struct {
	Printers printer.Driver
	Store    *config.Store

	mu   sync.Mutex
	done map[string]time.Time
}

// Open sends the pulse. The same key within a day does nothing more.
func (d *Drawer) Open(ctx context.Context, key string) error {
	set := d.Store.Get().Drawer
	if set.Printer == "" {
		return fault.DrawerNotSet
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for k, at := range d.done {
		if time.Since(at) > 24*time.Hour {
			delete(d.done, k)
		}
	}
	if _, repeated := d.done[key]; repeated {
		return nil
	}
	pin := byte(0)
	if set.Pin == 5 {
		pin = 1
	}
	const on, off = 25, 250 // in units of 2 ms
	err := d.Printers.Raw(ctx, set.Printer, []byte{0x1b, 'p', pin, on, off})
	slog.Info("drawer", "printer", set.Printer, "ok", err == nil)
	if err != nil {
		return err
	}
	if d.done == nil {
		d.done = map[string]time.Time{}
	}
	d.done[key] = time.Now()
	return nil
}

func (s *Server) openDrawer(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	id, err := jobID(r)
	if err != nil {
		return err
	}
	if s.Paused() {
		return fault.Paused
	}
	if err := s.Drawer.Open(r.Context(), site.Origin+" "+id); err != nil {
		return err
	}
	w.WriteHeader(204)
	return nil
}

// cardEvents streams reader events as they happen, until the page closes it.
func (s *Server) cardEvents(w http.ResponseWriter, r *http.Request, _ *config.Site) error {
	fields := strings.Split(r.URL.Query().Get("fields"), ",")
	allowed := s.Store.Get().CardFields
	for _, f := range fields {
		if !slices.Contains(config.CardFields, f) {
			return fault.Invalid
		}
		if !slices.Contains(allowed, f) {
			return fault.FeatureOff
		}
	}
	if s.Paused() {
		return fault.Paused
	}
	return StreamCard(w, r, s.Cards, fields)
}

// StreamCard sends what happens at the card reader until the page goes away.
func StreamCard(w http.ResponseWriter, r *http.Request, cards *card.Service, fields []string) error {
	events, cancel := cards.Listen(fields)
	defer cancel()
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(200)
	out := http.NewResponseController(w)
	beat := time.NewTicker(15 * time.Second)
	defer beat.Stop()
	for {
		var err error
		select {
		case <-r.Context().Done():
			return nil
		case <-beat.C:
			_, err = io.WriteString(w, ": \n\n")
		case e := <-events:
			var data any = struct{}{}
			if e.Card != nil {
				data = e.Card
			} else if e.Error != nil {
				data = e.Error
			}
			raw, merr := json.Marshal(data)
			if merr != nil {
				return merr
			}
			_, err = io.WriteString(w, "event: "+e.Type+"\ndata: "+string(raw)+"\n\n")
		}
		if err == nil {
			err = out.Flush()
		}
		if err != nil {
			return nil // the page closed the stream
		}
	}
}

func (s *Server) listScanners(w http.ResponseWriter, r *http.Request, _ *config.Site) error {
	list, err := s.Scans.List(r.Context())
	if err != nil {
		return err
	}
	if list == nil {
		list = []scan.Device{}
	}
	Reply(w, 200, list)
	return nil
}

func (s *Server) startScan(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	var in struct {
		Device, Mode string
		DPI          int
		Duplex       bool
	}
	if err := Read(w, r, &in); err != nil {
		return err
	}
	if in.Device == "" || !slices.Contains([]int{150, 200, 300, 600}, in.DPI) || !slices.Contains([]string{"bw", "gray", "colour"}, in.Mode) {
		return fault.Invalid
	}
	if s.Paused() {
		return fault.Paused
	}
	id, err := s.Scans.Start(site.Origin, in.Device, scan.Options{DPI: in.DPI, Mode: in.Mode, Duplex: in.Duplex})
	if err != nil {
		return err
	}
	Reply(w, 201, map[string]string{"id": id})
	return nil
}

func (s *Server) scanPage(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 {
		return fault.Invalid
	}
	page, err := s.Scans.Page(r.Context(), site.Origin, r.PathValue("id"), n)
	if err != nil {
		return err
	}
	if page == nil {
		w.WriteHeader(204)
		return nil
	}
	w.Header().Set("Content-Type", scan.MIME(page))
	_, _ = w.Write(page) // the page closed if this fails
	return nil
}

func (s *Server) cancelScan(w http.ResponseWriter, r *http.Request, site *config.Site) error {
	s.Scans.Cancel(site.Origin, r.PathValue("id"))
	w.WriteHeader(204)
	return nil
}
