package app

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/desktop"
)

// The tray and the worker talk in JSON lines over the worker's stdin and stdout.

// order is what the tray asks of the worker.
type order struct {
	Do   string `json:"do"` // "pause", "continue", "drain", "open" or "stop"
	Page string `json:"page,omitempty"`
}

// report is what the worker tells the tray.
type report struct {
	Open   string  `json:"open,omitempty"`  // an address for the browser
	First  bool    `json:"first,omitempty"` // Open is the welcome page, which nobody asked for
	Quit   bool    `json:"quit,omitempty"`
	Status *status `json:"status,omitempty"`
}

type status struct {
	Icon    string `json:"icon"`
	Text    string `json:"text"`
	Lang    string `json:"lang"`
	Pending int    `json:"pending"` // queued or printing
	Stuck   int    `json:"stuck"`   // waiting for a person
	Paused  bool   `json:"paused"`
	Newest  string `json:"newest"`
}

// running tells a second start of the program how to reach the first one.
type running struct {
	Port   int    `json:"port"`
	Secret string `json:"secret"`
}

func runningPath(home string) string { return filepath.Join(home, "running.json") }

const secretHeader = "X-RuamFlow-Secret"

// local serves this program's own commands. A browser cannot know the secret,
// and always sends an Origin with a POST.
func local(secret string, open func(page string) string, quit func()) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /local/open", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, open(r.URL.Query().Get("page")))
	})
	mux.HandleFunc("POST /local/quit", func(http.ResponseWriter, *http.Request) { quit() })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" || subtle.ConstantTimeCompare([]byte(r.Header.Get(secretHeader)), []byte(secret)) != 1 {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func ask(home, path string) (string, error) {
	raw, err := os.ReadFile(runningPath(home))
	if err != nil {
		return "", err
	}
	var at running
	if err := json.Unmarshal(raw, &at); err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:"+strconv.Itoa(at.Port)+path, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set(secretHeader, at.Secret)
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 4096))
	if err == nil && res.StatusCode != http.StatusOK {
		err = errors.New(res.Status)
	}
	return string(bytes.TrimSpace(b)), err
}

// Quit asks the running agent to end and waits until it has. Installers use it.
func Quit() error {
	home, err := desktop.DataDir()
	if err != nil {
		return err
	}
	start := time.Now()
	ended := false
	for ; time.Since(start) < 30*time.Second; time.Sleep(200 * time.Millisecond) {
		release, free, err := desktop.Lock(home)
		if err != nil {
			return err
		}
		if free {
			release()
			return nil
		}
		_, err = ask(home, "/local/quit") // it may still be starting, so keep asking
		if err != nil && !ended && time.Since(start) > 3*time.Second {
			ended = true
			endTray(home) // the worker is down, so only the tray is left to end
		}
	}
	return errors.New("the agent did not end in time")
}

func trayPath(home string) string { return filepath.Join(home, "tray.pid") }

// endTray ends the process that holds the lock. It is called only while the lock
// is held, so the number belongs to the tray.
func endTray(home string) {
	raw, err := os.ReadFile(trayPath(home))
	if err != nil {
		return
	}
	pid, err := strconv.Atoi(string(raw))
	if err != nil || pid <= 1 {
		return
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = p.Kill() // Windows has no polite signal; a queued job is safe on disk
		return
	}
	_ = p.Signal(syscall.SIGTERM) // it may have ended just now
}

func writeRunning(home string, at running) error {
	raw, err := json.Marshal(at)
	if err != nil {
		return err
	}
	return config.WriteFile(runningPath(home), raw)
}
