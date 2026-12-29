package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/ruamflow/agent/examples/web"
	"github.com/ruamflow/agent/internal/demo"
	"github.com/ruamflow/agent/internal/settings"
)

// site serves the example pages and the buttons that stand in for hardware. It
// also plays the tray: it reads the worker's reports and sends it orders.
type site struct {
	slot     string
	printers *demo.Printer
	orders   *io.PipeReader
	send     *io.PipeWriter
	links    chan string
}

func newSite(slot string, printers *demo.Printer) *site {
	s := &site{slot: slot, printers: printers, links: make(chan string, 1)}
	s.orders, s.send = io.Pipe()
	return s
}

// Write takes one report from the worker.
func (s *site) Write(line []byte) (int, error) {
	var r struct {
		Open  string
		First bool
	}
	if err := json.Unmarshal(line, &r); err != nil {
		return 0, err
	}
	if r.Open != "" && !r.First {
		select {
		case s.links <- r.Open:
		default: // nobody waits any more
		}
	}
	return len(line), nil
}

func (s *site) listen(port int) (string, error) {
	l, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		return "", fmt.Errorf("%w (choose another one with -port)", err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web.Files))
	mux.Handle("GET /ds/", http.StripPrefix("/ds/", http.FileServerFS(settings.Look())))
	mux.HandleFunc("GET /demo/state", s.state)
	mux.HandleFunc("GET /demo/paper/{n}", s.paper)
	mux.HandleFunc("GET /demo/settings", s.settings)
	mux.HandleFunc("POST /demo/card", s.card)
	guard := http.NewCrossOriginProtection()
	go func() {
		fmt.Fprintln(os.Stderr, http.Serve(l, guard.Handler(mux)))
	}()
	return "http://localhost:" + strconv.Itoa(l.Addr().(*net.TCPAddr).Port), nil
}

type sheet struct {
	Title string  `json:"title"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

func (s *site) state(w http.ResponseWriter, _ *http.Request) {
	out := struct {
		Card   string  `json:"card"`
		Papers []sheet `json:"papers"`
		Opened int     `json:"opened"` // how often the drawer opened
	}{Papers: []sheet{}, Opened: s.printers.Pulsed()}
	if b, err := os.ReadFile(s.slot); err == nil {
		out.Card = demo.First
		if len(b) >= 13 {
			out.Card = string(b[:13])
		}
	}
	for _, d := range s.printers.Printed() {
		out.Papers = append(out.Papers, sheet{Title: d.Title, W: d.Size.W, H: d.Size.H})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out) // the page may be gone
}

func (s *site) paper(w http.ResponseWriter, r *http.Request) {
	docs := s.printers.Printed()
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 0 || n >= len(docs) || len(docs[n].Pages) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(docs[n].Pages[0]) // the page may be gone
}

// settings opens the agent's own page, as its tray menu does.
func (s *site) settings(w http.ResponseWriter, r *http.Request) {
	select {
	case <-s.links: // left by someone who gave up waiting
	default:
	}
	if err := json.NewEncoder(s.send).Encode(map[string]string{"do": "open", "page": r.URL.Query().Get("page")}); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	select {
	case link := <-s.links:
		http.Redirect(w, r, link, http.StatusSeeOther)
	case <-time.After(5 * time.Second):
		http.Error(w, "the agent does not answer", http.StatusBadGateway)
	}
}

func (s *site) card(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(io.LimitReader(r.Body, 13))
	if err == nil {
		switch string(b) {
		case "":
			if err = os.Remove(s.slot); errors.Is(err, os.ErrNotExist) {
				err = nil
			}
		case demo.First, demo.Second:
			err = os.WriteFile(s.slot, b, 0o600)
		default:
			err = errors.New("unknown card")
		}
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
