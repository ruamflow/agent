// Package scan drives document scanners.
package scan

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/ruamflow/agent/internal/fault"
)

// Device is a scanner that is attached or on the local network.
type Device struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Feeder bool   `json:"feeder"`
	Duplex bool   `json:"duplex"`
}

// Options are the settings of one scan. Mode is "bw", "gray" or "colour".
type Options struct {
	DPI    int
	Mode   string
	Duplex bool
}

// Backend is one operating system's scanner system. Scan calls page for every
// image, and returns nil when the paper runs out.
type Backend interface {
	List(ctx context.Context) ([]Device, error)
	Scan(ctx context.Context, device string, o Options, page func([]byte)) error
}

const keep = 10 * time.Minute

// Service runs one scan at a time per device and holds pages until collected.
type Service struct {
	backend Backend
	mu      sync.Mutex
	jobs    map[string]*job
	busy    map[string]bool
}

type job struct {
	origin  string
	stop    context.CancelFunc
	pages   map[int][]byte
	count   int
	done    bool
	err     error
	changed chan struct{}
}

func New(b Backend) *Service {
	return &Service{backend: b, jobs: map[string]*job{}, busy: map[string]bool{}}
}

func (s *Service) List(ctx context.Context) ([]Device, error) { return s.backend.List(ctx) }

// Start begins a scan and returns its id.
func (s *Service) Start(origin, device string, o Options) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy[device] {
		return "", fault.ScannerBusy
	}
	ctx, stop := context.WithTimeout(context.Background(), keep)
	id, j := rand.Text(), &job{origin: origin, stop: stop, pages: map[int][]byte{}, changed: make(chan struct{})}
	s.jobs[id], s.busy[device] = j, true
	go func() {
		err := s.backend.Scan(ctx, device, o, func(b []byte) {
			s.mu.Lock()
			defer s.mu.Unlock()
			j.count++
			j.pages[j.count] = b
			j.signal()
		})
		stop()
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.busy, device)
		if err != nil {
			slog.Warn("scan", "err", err)
			err = fault.From(err)
			if errors.Is(err, fault.Internal) {
				err = fault.ScanFailed
			}
		}
		j.done, j.err = true, err
		j.signal()
		time.AfterFunc(keep, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			delete(s.jobs, id)
		})
	}()
	return id, nil
}

func (j *job) signal() {
	close(j.changed)
	j.changed = make(chan struct{})
}

// Page waits for page n and hands it over once. It returns nil after the last page.
func (s *Service) Page(ctx context.Context, origin, id string, n int) ([]byte, error) {
	for {
		s.mu.Lock()
		j := s.jobs[id]
		if j == nil || j.origin != origin || (n <= j.count && j.pages[n] == nil) {
			s.mu.Unlock()
			return nil, fault.NotFound
		}
		if b := j.pages[n]; b != nil {
			delete(j.pages, n)
			s.mu.Unlock()
			return b, nil
		}
		done, err, changed := j.done, j.err, j.changed
		s.mu.Unlock()
		if done {
			return nil, err
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// Cancel stops the scan and drops its pages.
func (s *Service) Cancel(origin, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if j := s.jobs[id]; j != nil && j.origin == origin {
		j.stop()
		delete(s.jobs, id)
	}
}

// collect sends a finished page file on and removes it.
func collect(path string, page func([]byte)) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	page(b)
	return os.Remove(path)
}

// MIME returns the type of a page image.
func MIME(b []byte) string { return http.DetectContentType(b) }
