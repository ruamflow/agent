// Package app joins the parts into a tray program and its worker.
package app

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"fyne.io/systray"

	"github.com/ruamflow/agent/assets"
	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/desktop"
	"github.com/ruamflow/agent/internal/fault"
)

const (
	crashLimit  = 3
	crashWindow = 5 * time.Minute
)

// Tray shows the icon and keeps the worker running. With quiet it does not open
// the welcome page, which suits tests and a start at login. The menu always works.
func Tray(version string, quiet bool) error {
	home, err := desktop.DataDir()
	if err != nil {
		return err
	}
	release, free, err := desktop.Lock(home)
	if err != nil {
		return err
	}
	if !free { // already running: show it instead of starting a second one
		url, err := ask(home, "/local/open?page=printers")
		for i := 0; err != nil && i < 25; i++ { // the first one may still be starting
			time.Sleep(200 * time.Millisecond)
			url, err = ask(home, "/local/open?page=printers")
		}
		if err != nil || quiet {
			return err
		}
		return desktop.OpenURL(url)
	}
	defer release()
	if err := config.WriteFile(trayPath(home), []byte(strconv.Itoa(os.Getpid()))); err != nil {
		return err
	}
	_, log, err := openLog(home, "tray")
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	t := &tray{exe: exe, log: log, quiet: quiet, reports: make(chan report, 16), exits: make(chan *child, 1), choice: make(chan desktop.QuitChoice, 1)}
	t.last = status{Icon: "ready", Lang: desktop.Language()}
	t.last.Text = say(textStarting, t.last.Lang)
	done := make(chan struct{})
	systray.Run(func() {
		t.build()
		go func() { t.run(); close(done); systray.Quit() }()
	}, nil)
	select {
	case <-done:
	case <-time.After(15 * time.Second): // the session is ending and took the icon away first
		t.kill()
	}
	return nil
}

type tray struct {
	exe     string
	log     io.Writer
	quiet   bool
	worker  *child
	reports chan report
	exits   chan *child
	choice  chan desktop.QuitChoice
	crashes []time.Time
	last    status
	icon    string
	asking  bool
	ending  bool // quit once the pending jobs are done

	state, jobs, test, pair, settings, pause, restart, newest, quit *systray.MenuItem
}

type child struct {
	cmd  *exec.Cmd
	in   io.WriteCloser
	done chan struct{}
}

func (t *tray) build() {
	add := func() *systray.MenuItem { return systray.AddMenuItem("", "") }
	t.state = add()
	t.state.Disable()
	systray.AddSeparator()
	t.jobs, t.test, t.pair, t.settings = add(), add(), add(), add()
	systray.AddSeparator()
	t.pause, t.restart, t.newest = add(), add(), add()
	systray.AddSeparator()
	t.quit = add()
	t.show(t.last)
}

func (t *tray) show(s status) {
	t.last = s
	if s.Icon != t.icon {
		t.icon = s.Icon
		// Only macOS uses the first one.
		systray.SetTemplateIcon(assets.TrayMac(s.Icon), assets.Tray(s.Icon, runtime.GOOS == "windows"))
	}
	systray.SetTooltip("RuamFlow Agent – " + s.Text)
	title := func(m *systray.MenuItem, text fault.Text, args ...any) { m.SetTitle(say(text, s.Lang, args...)) }
	visible := func(m *systray.MenuItem, on bool) {
		if on {
			m.Show()
		} else {
			m.Hide()
		}
	}
	t.state.SetTitle(s.Text)
	title(t.jobs, menuJobs, s.Stuck)
	title(t.test, menuTest)
	title(t.pair, menuPair)
	title(t.settings, menuSettings)
	if s.Paused {
		title(t.pause, menuContinue)
	} else {
		title(t.pause, menuPause)
	}
	title(t.restart, menuRestart)
	title(t.newest, menuUpdate, s.Newest)
	title(t.quit, menuQuit)
	visible(t.jobs, s.Stuck > 0)
	visible(t.newest, s.Newest != "")
}

// run is the only goroutine that touches the worker.
func (t *tray) run() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	t.start(false)
	var again <-chan time.Time
	for {
		select {
		case <-t.jobs.ClickedCh:
			t.order("open", "jobs")
		case <-t.test.ClickedCh:
			t.order("open", "printers")
		case <-t.pair.ClickedCh:
			t.order("open", "sites")
		case <-t.settings.ClickedCh:
			t.order("open", "printers")
		case <-t.newest.ClickedCh:
			t.order("open", "help")
		case <-t.pause.ClickedCh:
			if t.last.Paused {
				t.order("continue", "")
			} else {
				t.order("pause", "")
			}
		case <-t.restart.ClickedCh:
			slog.Info("restart")
			t.crashes, again, t.ending = nil, nil, false
			t.show(status{Icon: "busy", Lang: t.last.Lang, Text: say(textStarting, t.last.Lang)})
			t.stop()
			t.start(true)
		case <-t.quit.ClickedCh:
			if t.worker == nil || t.last.Pending == 0 {
				t.stop()
				return
			}
			if !t.asking {
				t.asking = true
				lang, n := t.last.Lang, t.last.Pending
				go func() {
					t.choice <- desktop.AskQuit(say(askQuit, lang, n), say(askWait, lang), say(askNow, lang), say(askCancel, lang))
				}()
			}
		case c := <-t.choice:
			t.asking = false
			if c == desktop.QuitNow {
				t.stop()
				return
			}
			if c == desktop.QuitWait {
				t.ending = true
				t.order("drain", "")
				if t.last.Pending == 0 {
					t.stop()
					return
				}
			}
		case r := <-t.reports:
			if r.Quit {
				t.stop()
				return
			}
			if r.Open != "" && !(r.First && t.quiet) {
				if err := desktop.OpenURL(r.Open); err != nil {
					slog.Error("open browser", "err", err)
				}
			}
			if r.Status != nil {
				t.show(*r.Status)
				if t.ending && r.Status.Pending == 0 {
					t.stop()
					return
				}
			}
		case c := <-t.exits:
			if c != t.worker {
				continue // stopped on purpose
			}
			t.worker = nil
			slog.Error("worker ended by itself", "state", c.cmd.ProcessState)
			again = t.crashed()
		case <-again:
			again = nil
			t.start(true)
		case <-signals:
			t.stop()
			return
		}
	}
}

// crashed plans the next start, or gives up after too many in a short time.
func (t *tray) crashed() <-chan time.Time {
	now := time.Now()
	recent := t.crashes[:0]
	for _, at := range t.crashes {
		if now.Sub(at) < crashWindow {
			recent = append(recent, at)
		}
	}
	t.crashes = append(recent, now)
	if len(t.crashes) >= crashLimit {
		t.show(status{Icon: "error", Lang: t.last.Lang, Text: say(textBroken, t.last.Lang)})
		return nil
	}
	return time.After(time.Duration(len(t.crashes)) * time.Second)
}

func (t *tray) start(resume bool) {
	args := []string{"worker"}
	if resume {
		args = append(args, "--resume")
	}
	c := &child{cmd: exec.Command(t.exe, args...), done: make(chan struct{})}
	c.cmd.Stderr = t.log
	desktop.Hide(c.cmd)
	in, err := c.cmd.StdinPipe()
	var out io.ReadCloser
	if err == nil {
		out, err = c.cmd.StdoutPipe()
	}
	if err == nil {
		c.in = in
		err = c.cmd.Start()
	}
	if err != nil {
		slog.Error("start worker", "err", err)
		t.show(status{Icon: "error", Lang: t.last.Lang, Text: say(textBroken, t.last.Lang)})
		return
	}
	if err := desktop.Tie(c.cmd); err != nil {
		slog.Error("tie worker", "err", err)
	}
	t.worker = c
	go func() {
		lines := bufio.NewScanner(out)
		for lines.Scan() {
			var r report
			if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
				slog.Error("report", "err", err)
				continue
			}
			t.reports <- r
		}
		_ = c.cmd.Wait() // the state is read by whoever receives the exit
		close(c.done)
		t.exits <- c
	}()
}

// stop ends the worker and returns once it is gone. It keeps the channels moving
// so the worker is never stuck telling us something.
func (t *tray) stop() {
	c := t.worker
	if c == nil {
		return
	}
	t.worker = nil
	t.send(c, order{Do: "stop"})
	limit := time.After(grace + 2*time.Second)
	for {
		select {
		case <-t.reports:
		case <-t.exits:
		case <-c.done:
			return
		case <-limit:
			slog.Error("worker did not stop, killing it")
			_ = c.cmd.Process.Kill() // it may have ended just now
			limit = time.After(5 * time.Second)
		}
	}
}

func (t *tray) kill() {
	if c := t.worker; c != nil {
		_ = c.cmd.Process.Kill() // the program is ending anyway
	}
}

func (t *tray) order(do, page string) {
	if t.worker != nil {
		t.send(t.worker, order{Do: do, Page: page})
	}
}

func (t *tray) send(c *child, o order) {
	raw, err := json.Marshal(o)
	if err == nil {
		_, err = c.in.Write(append(raw, '\n'))
	}
	if err != nil {
		slog.Error("order worker", "err", err)
	}
}
