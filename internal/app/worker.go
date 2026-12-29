package app

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ruamflow/agent/internal/api"
	"github.com/ruamflow/agent/internal/card"
	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/desktop"
	"github.com/ruamflow/agent/internal/printer"
	"github.com/ruamflow/agent/internal/queue"
	"github.com/ruamflow/agent/internal/scan"
	"github.com/ruamflow/agent/internal/settings"
	"github.com/ruamflow/agent/internal/update"
)

const (
	firstPort = 18622
	lastPort  = 18631
	grace     = 10 * time.Second
)

// Worker does the real work: it serves the API and runs the devices. It ends
// when its input closes, so it never outlives the tray.
func Worker(version string, resume bool) error {
	home, err := desktop.DataDir()
	if err != nil {
		return err
	}
	logDir, _, err := openLog(home, "worker")
	if err != nil {
		return err
	}
	err = Serve(version, home, logDir, resume, System(), os.Stdin, os.Stdout)
	if err != nil {
		slog.Error("worker", "err", err)
	}
	return err
}

// Devices are what the worker drives.
type Devices struct {
	Printers printer.Driver
	Cards    *card.Service
	Scans    *scan.Service
}

// System returns the devices of this computer.
func System() Devices {
	return Devices{Printers: printer.System(), Cards: card.New(), Scans: scan.New(scan.System())}
}

// Serve runs until in closes or asks to stop. The demo runs it with made-up
// devices.
func Serve(version, home, logDir string, resume bool, d Devices, in io.Reader, out io.Writer) error {
	w := &worker{version: version, home: home, logDir: logDir, printers: d.Printers, cards: d.Cards, scans: d.Scans,
		out: json.NewEncoder(out), changed: make(chan struct{}, 1)}
	return w.run(in, resume)
}

type worker struct {
	version, home, logDir string

	mu       sync.Mutex
	out      *json.Encoder
	store    *config.Store
	printers printer.Driver
	cards    *card.Service
	scans    *scan.Service
	queue    *queue.Queue
	settings *settings.Server
	updates  *update.Service
	paused   atomic.Bool
	draining atomic.Bool
	changed  chan struct{}
}

func (w *worker) tell(r report) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.out.Encode(r); err != nil {
		slog.Error("tell tray", "err", err)
	}
}

func (w *worker) touch() {
	select {
	case w.changed <- struct{}{}:
	default:
	}
}

func (w *worker) lang() string {
	if l := w.store.Get().Language; l != "" {
		return l
	}
	return desktop.Language()
}

func (w *worker) run(in io.Reader, resume bool) error {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	_, statErr := os.Stat(filepath.Join(w.home, "config.json"))
	first := os.IsNotExist(statErr)
	store, err := config.Open(w.home)
	if err != nil {
		return err
	}
	w.store = store
	if first {
		if err := store.Update(func(*config.Config) error { return nil }); err != nil {
			return err
		}
	}
	vault, err := desktop.OpenVault(w.home)
	if err != nil {
		return err
	}
	w.queue, err = queue.Open(filepath.Join(w.home, "queue"), w.printers, vault,
		func(id string) config.Offset { return store.Get().Offsets[id] }, resume)
	if err != nil {
		return err
	}
	listener, port, err := listen()
	if err != nil {
		return err
	}
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	w.updates = update.New(w.version, w.home)
	pairing, drawer := api.NewPairing(store), &api.Drawer{Printers: w.printers, Store: store}
	w.settings = &settings.Server{
		Version: w.version, Base: base, Store: store, Pairing: pairing, Printers: w.printers, Queue: w.queue, Drawer: drawer, Cards: w.cards,
		Updates: w.updates, LogDir: w.logDir, Language: w.lang, Changed: func() { w.autostart(); w.touch() }, Install: desktop.Install,
	}
	sites := &api.Server{
		Version: w.version, Store: store, Pairing: pairing, Printers: w.printers, Queue: w.queue, Drawer: drawer,
		Cards: w.cards, Scans: w.scans,
		Paused: func() bool { return w.paused.Load() || w.draining.Load() },
	}
	secret := rand.Text()
	mux := http.NewServeMux()
	mux.Handle("/v1/", sites.Handler())
	mux.Handle("/settings/", w.settings.Handler())
	mux.Handle("/local/", local(secret, w.settings.Link, func() { w.tell(report{Quit: true}) }))
	server := &http.Server{
		Handler: api.LocalHost(mux), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	if err := writeRunning(w.home, running{Port: port, Secret: secret}); err != nil {
		return err
	}
	slog.Info("started", "version", w.version, "port", port)

	w.autostart()
	go w.checkUpdates(ctx)
	go w.watch(ctx)
	if first {
		w.tell(report{Open: w.settings.Link("printers"), First: true})
	}

	stopping := make(chan bool, 1) // true when the tray asked, false when it is gone
	go func() { stopping <- w.obey(in) }()
	queueCtx, stopQueue := context.WithCancel(ctx)
	defer stopQueue()
	queueDone := make(chan struct{})
	go func() { w.queue.Run(queueCtx, grace); close(queueDone) }()

	select {
	case err := <-failed:
		return err
	case asked := <-stopping:
		slog.Info("stopping", "asked", asked)
		server.Close()
		stop()
		if asked {
			<-queueDone
		}
	}
	return nil
}

func listen() (net.Listener, int, error) {
	for port := firstPort; port <= lastPort; port++ {
		if l, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(port)); err == nil {
			return l, port, nil
		}
	}
	return nil, 0, errors.New("no free port from 18622 to 18631")
}

// obey follows the tray until it asks to stop or goes away.
func (w *worker) obey(in io.Reader) (asked bool) {
	lines := bufio.NewScanner(in)
	for lines.Scan() {
		var o order
		if err := json.Unmarshal(lines.Bytes(), &o); err != nil {
			slog.Error("order", "err", err)
			continue
		}
		switch o.Do {
		case "pause":
			w.paused.Store(true)
		case "continue":
			w.paused.Store(false)
		case "drain":
			w.draining.Store(true)
		case "open":
			w.tell(report{Open: w.settings.Link(o.Page)})
		case "stop":
			return true
		}
		w.touch()
	}
	return false
}

func (w *worker) autostart() {
	exe, ok := desktop.Installed()
	if !ok {
		return
	}
	if err := desktop.SetAutostart(exe, w.store.Get().Autostart); err != nil {
		slog.Error("start at login", "err", err)
	}
}

func (w *worker) checkUpdates(ctx context.Context) {
	wait := time.Minute
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = 24 * time.Hour
		if !w.store.Get().CheckUpdates {
			continue
		}
		if err := w.updates.Check(ctx); err != nil {
			slog.Info("check update", "err", err)
			continue
		}
		w.touch()
	}
}

// watch keeps the icon in step with the jobs, the printers and the settings.
func (w *worker) watch(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	var printers []printer.Info
	look := true
	var last status
	for {
		jobs := w.queue.Changed() // taken first, so a change during the work below is not lost
		if look {
			list, err := w.printers.List(ctx)
			if err == nil {
				printers = list
			}
			look = false
		}
		if s := w.status(printers); s != last {
			last = s
			w.tell(report{Status: &s})
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			look = true
		case <-w.changed:
		case <-jobs:
		}
	}
}

func (w *worker) status(printers []printer.Info) status {
	lang := w.lang()
	s := status{Lang: lang, Pending: w.queue.Pending(), Paused: w.paused.Load(), Newest: w.updates.Newest()}
	for _, j := range w.queue.List("") {
		if j.State == queue.Held || j.State == queue.Failed || j.State == queue.Unknown {
			s.Stuck++
		}
	}
	used := w.usedPrinters()
	broken := ""
	for _, p := range printers {
		if used[p.ID] && p.State.Trouble() {
			broken = p.Name + ": " + say(trouble[p.State], lang)
			break
		}
	}
	switch {
	case w.draining.Load():
		s.Icon, s.Text = "busy", say(textDraining, lang)
	case s.Paused:
		s.Icon, s.Text = "paused", say(textPaused, lang)
	case broken != "":
		s.Icon, s.Text = "attention", broken
	case s.Stuck > 0:
		s.Icon, s.Text = "attention", say(textStuck, lang, s.Stuck)
	case s.Pending > 0:
		s.Icon, s.Text = "busy", say(textBusy, lang, s.Pending)
	default:
		s.Icon, s.Text = "ready", say(textReady, lang)
	}
	return s
}

func (w *worker) usedPrinters() map[string]bool {
	c := w.store.Get()
	used := map[string]bool{c.Drawer.Printer: true}
	for _, site := range c.Sites {
		for _, p := range site.Purposes {
			used[p.Printer] = true
		}
	}
	return used
}
