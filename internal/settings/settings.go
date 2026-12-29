// Package settings serves the settings page to the user of this machine.
package settings

import (
	"context"
	"crypto/rand"
	"embed"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/ruamflow/agent/internal/api"
	"github.com/ruamflow/agent/internal/card"
	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
	"github.com/ruamflow/agent/internal/printer"
	"github.com/ruamflow/agent/internal/queue"
	"github.com/ruamflow/agent/internal/update"
)

//go:embed web
var files embed.FS

// Look returns the style sheets, fonts and icons of the page, which the demo
// shares with the example pages.
func Look() fs.FS {
	look, err := fs.Sub(files, "web/ds")
	if err != nil {
		panic(err) // embedded at build time
	}
	return look
}

// Owner is the origin of the test pages the user prints here.
const Owner = "settings"

const (
	linkLife = 30 * time.Second
	idleLife = 30 * time.Minute
	cookie   = "ruamflow_settings"
)

// Server serves the page. Web sites cannot reach it: it needs a cookie that only
// a link opened from the tray can set, and it never answers CORS.
type Server struct {
	Version  string
	Base     string // http://127.0.0.1:port
	Store    *config.Store
	Pairing  *api.Pairing
	Printers printer.Driver
	Queue    *queue.Queue
	Drawer   *api.Drawer
	Cards    *card.Service
	Updates  *update.Service
	LogDir   string
	Language func() string
	Changed  func() // called after the settings change
	Install  func(path string) error

	mu       sync.Mutex
	links    map[string]time.Time
	sessions map[string]time.Time
}

// Link returns an address that opens the page once, within 30 seconds.
func (s *Server) Link(page string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.links == nil {
		s.links, s.sessions = map[string]time.Time{}, map[string]time.Time{}
	}
	key := rand.Text()
	s.links[key] = time.Now().Add(linkLife)
	return s.Base + "/settings/open?key=" + key + "&page=" + page
}

func (s *Server) enter(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	key := r.URL.Query().Get("key")
	until, ok := s.links[key]
	delete(s.links, key)
	if !ok || time.Now().After(until) {
		s.mu.Unlock()
		http.Redirect(w, r, "/settings/", http.StatusSeeOther) // an open session may still be fine
		return
	}
	id := rand.Text()
	s.sessions[id] = time.Now()
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: cookie, Value: id, Path: "/settings/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	page := r.URL.Query().Get("page")
	if !slices.Contains([]string{"general", "printers", "jobs", "drawer", "sites", "card", "help"}, page) {
		page = "printers"
	}
	http.Redirect(w, r, "/settings/#"+page, http.StatusSeeOther)
}

func (s *Server) inside(r *http.Request) bool {
	c, err := r.Cookie(cookie)
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	seen, ok := s.sessions[c.Value]
	if !ok || time.Since(seen) > idleLife {
		delete(s.sessions, c.Value)
		return false
	}
	s.sessions[c.Value] = time.Now()
	return true
}

// Handler returns the routes under /settings/.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	web, err := fs.Sub(files, "web")
	if err != nil {
		panic(err) // embedded at build time
	}
	mux.HandleFunc("GET /settings/open", s.enter)
	mux.Handle("GET /settings/", http.StripPrefix("/settings/", http.FileServerFS(web)))
	route := func(pattern string, h func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if !s.inside(r) {
				api.Fail(w, fault.Unpaired)
				return
			}
			if r.Method != http.MethodGet && r.Header.Get("Origin") != s.Base {
				api.Fail(w, fault.Forbidden)
				return
			}
			if err := h(w, r); err != nil {
				api.Fail(w, err)
				return
			}
			if r.Method != http.MethodGet {
				w.WriteHeader(http.StatusNoContent)
				s.Changed()
			}
		})
	}
	route("GET /settings/api/state", s.state)
	route("GET /settings/api/log", s.log)
	route("POST /settings/api/general", s.general)
	route("POST /settings/api/offset", s.offset)
	route("POST /settings/api/purpose", s.purpose)
	route("POST /settings/api/test", s.test)
	route("POST /settings/api/drawer", s.drawer)
	route("POST /settings/api/drawer/open", s.openDrawer)
	route("POST /settings/api/pair", s.pair)
	route("DELETE /settings/api/pair", s.stopPairing)
	route("POST /settings/api/site", s.site)
	route("DELETE /settings/api/site", s.unpair)
	route("POST /settings/api/card", s.card)
	route("GET /settings/api/card-events", s.tryCard)
	route("POST /settings/api/job", s.job)
	route("POST /settings/api/update/check", s.checkUpdate)
	route("POST /settings/api/update/install", s.installUpdate)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) error {
	c := s.Store.Get()
	for i := range c.Sites {
		c.Sites[i].TokenHash = ""
	}
	list, err := s.Printers.List(r.Context())
	if err != nil {
		slog.Warn("list printers", "err", err)
	}
	type info struct {
		ID, Name string
		Default  bool
		State    printer.State
		DPI      int
	}
	printers := []info{}
	for _, p := range list {
		printers = append(printers, info(p))
	}
	jobs := []queue.Job{}
	for _, j := range s.Queue.List("") {
		if len(jobs) < 50 {
			jobs = append(jobs, j)
		}
	}
	api.Reply(w, 200, map[string]any{
		"version": s.Version, "base": s.Base, "language": s.Language(), "config": c, "allFields": config.CardFields,
		"printers": printers, "jobs": jobs, "pairing": s.Pairing.State(),
		"update": map[string]any{"newest": s.Updates.Newest(), "canInstall": s.Updates.CanInstall(), "page": update.Page},
	})
	return nil
}

func (s *Server) general(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Language                string
		Autostart, CheckUpdates bool
	}
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	if !slices.Contains([]string{"", "th", "en"}, in.Language) {
		return fault.Invalid
	}
	return s.Store.Update(func(c *config.Config) error {
		c.Language, c.Autostart, c.CheckUpdates = in.Language, in.Autostart, in.CheckUpdates
		return nil
	})
}

func (s *Server) offset(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Printer string
		X, Y    float64
	}
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	if in.Printer == "" || max(in.X, -in.X, in.Y, -in.Y) > 50 {
		return fault.Invalid
	}
	return s.Store.Update(func(c *config.Config) error {
		c.Offsets[in.Printer] = config.Offset{X: in.X, Y: in.Y}
		return nil
	})
}

func (s *Server) purpose(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Origin, ID, Printer string }
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	return s.Store.Update(func(c *config.Config) error {
		if site := c.Site(in.Origin); site != nil {
			if p := site.Purpose(in.ID); p != nil {
				p.Printer = in.Printer
				return nil
			}
		}
		return fault.NotFound
	})
}

func (s *Server) test(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Printer string
		Size    config.Size
	}
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	if in.Size.W < 20 || in.Size.W > 450 || in.Size.H < 20 || in.Size.H > 600 {
		return fault.Invalid
	}
	list, err := s.Printers.List(r.Context())
	if err != nil {
		return err
	}
	i := slices.IndexFunc(list, func(p printer.Info) bool { return p.ID == in.Printer })
	if i < 0 {
		return fault.PrinterMissing
	}
	page, err := printer.TestPage(in.Size, list[i].DPI)
	if err != nil {
		return err
	}
	_, _, err = s.Queue.Add(queue.Request{ID: newUUID(), Origin: Owner, Title: "RuamFlow test", Printer: in.Printer,
		Size: in.Size, Copies: 1, Pages: [][]byte{page}})
	return err
}

func (s *Server) drawer(w http.ResponseWriter, r *http.Request) error {
	var in config.Drawer
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	if in.Pin != 2 && in.Pin != 5 {
		return fault.Invalid
	}
	return s.Store.Update(func(c *config.Config) error { c.Drawer = in; return nil })
}

func (s *Server) openDrawer(_ http.ResponseWriter, r *http.Request) error {
	return s.Drawer.Open(r.Context(), Owner+" "+rand.Text())
}

func (s *Server) pair(w http.ResponseWriter, r *http.Request) error {
	var in config.Allow
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	_, _, err := s.Pairing.Start(in)
	return err
}

func (s *Server) stopPairing(http.ResponseWriter, *http.Request) error {
	s.Pairing.Stop()
	return nil
}

func (s *Server) site(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Origin string
		Allow  config.Allow
	}
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	return s.Store.Update(func(c *config.Config) error {
		site := c.Site(in.Origin)
		if site == nil {
			return fault.NotFound
		}
		site.Allow = in.Allow
		return nil
	})
}

func (s *Server) unpair(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Origin string }
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	return api.Unpair(s.Store, in.Origin)
}

func (s *Server) card(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Fields []string }
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	for _, f := range in.Fields {
		if !slices.Contains(config.CardFields, f) {
			return fault.Invalid
		}
	}
	return s.Store.Update(func(c *config.Config) error { c.CardFields = in.Fields; return nil })
}

// tryCard shows the user the same fields a site would get.
func (s *Server) tryCard(w http.ResponseWriter, r *http.Request) error {
	return api.StreamCard(w, r, s.Cards, s.Store.Get().CardFields)
}

func (s *Server) job(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Origin, ID, Action string
		FromCopy           int
	}
	if err := api.Read(w, r, &in); err != nil {
		return err
	}
	var err error
	switch in.Action {
	case "resume":
		_, err = s.Queue.Resume(in.Origin, in.ID, max(in.FromCopy, 1))
	case "cancel":
		_, err = s.Queue.Cancel(in.Origin, in.ID)
	default:
		err = fault.Invalid
	}
	return err
}

func (s *Server) checkUpdate(_ http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := s.Updates.Check(ctx); err != nil {
		slog.Warn("check update", "err", err)
		text := fault.Text{TH: "ตรวจหารุ่นใหม่ไม่ได้ ตรวจว่าเครื่องต่ออินเทอร์เน็ตอยู่ แล้วลองอีกครั้ง", EN: "Could not check for updates. Check the internet connection and try again."}
		if update.Answered(err) {
			text = fault.Text{TH: "เว็บที่เก็บรุ่นใหม่ยังตอบไม่ได้ ลองอีกครั้งภายหลัง โปรแกรมยังใช้ได้ตามปกติ", EN: "The download site is not answering properly. Try again later. The agent still works as usual."}
		}
		return &fault.Error{Code: "update-check", Message: text}
	}
	return nil
}

func (s *Server) installUpdate(_ http.ResponseWriter, r *http.Request) error {
	path, err := s.Updates.Fetch(r.Context())
	if err == nil {
		err = s.Install(path)
	}
	if err != nil {
		slog.Error("install update", "err", err)
		return &fault.Error{Code: "update-install", Message: fault.Text{TH: "ติดตั้งรุ่นใหม่ไม่ได้ ไฟล์อาจเสียหรือถูกแก้", EN: "Could not install the update. The file may be damaged or changed."}}
	}
	return nil
}

// log sends the log files as one text. They never hold document content.
func (s *Server) log(w http.ResponseWriter, _ *http.Request) error {
	names, err := filepath.Glob(filepath.Join(s.LogDir, "*.log"))
	if err != nil {
		return err
	}
	slices.Sort(names)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="ruamflow-agent-log.txt"`)
	for _, n := range names {
		f, err := os.Open(n)
		if err != nil {
			continue // removed by age since it was listed
		}
		_, err = io.Copy(w, f)
		f.Close()
		if err != nil {
			return nil // the page closed
		}
	}
	return nil
}

func newUUID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	const hex = "0123456789abcdef"
	out := make([]byte, 0, 36)
	for i, v := range b {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			out = append(out, '-')
		}
		out = append(out, hex[v>>4], hex[v&15])
	}
	return string(out)
}
