// Package queue keeps print jobs on disk until they are done, and never prints
// one twice unless a person asks for it.
package queue

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
	"github.com/ruamflow/agent/internal/printer"
	"github.com/ruamflow/agent/internal/raster"
)

// State of a job. See docs/architecture.md for the transitions.
type State string

const (
	Queued    State = "queued"
	Printing  State = "printing"
	Held      State = "held"
	Done      State = "done"
	Failed    State = "failed"
	Unknown   State = "unknown"
	Cancelled State = "cancelled"
)

func (s State) ended() bool   { return s == Done || s == Cancelled }
func (s State) waiting() bool { return s == Held || s == Failed || s == Unknown }

const (
	MaxPages = 50
	MaxBytes = 100 << 20

	holdAfter   = 2 * time.Minute
	expireAfter = 24 * time.Hour
	forgetAfter = 7 * 24 * time.Hour
)

// Job is one print job. Origin is the site that owns it.
type Job struct {
	ID        string       `json:"id"`
	Origin    string       `json:"origin"`
	State     State        `json:"state"`
	Title     string       `json:"title"`
	Printer   string       `json:"printer"`
	Size      config.Size  `json:"size"`
	Copies    int          `json:"copies"`
	Pages     int          `json:"pages"`
	FromCopy  int          `json:"fromCopy"`
	Hash      string       `json:"hash"`
	CreatedAt time.Time    `json:"createdAt"`
	QueuedAt  time.Time    `json:"queuedAt"`
	EndedAt   *time.Time   `json:"endedAt"`
	Error     *fault.Error `json:"error,omitempty"`
}

// Key names a job across sites. Sites choose their own ids, so two sites may
// use the same one.
func (j Job) Key() string { return key(j.Origin, j.ID) }

func key(origin, id string) string {
	sum := sha256.Sum256([]byte(origin))
	return hex.EncodeToString(sum[:4]) + "-" + id
}

// Sealer encrypts page images at rest.
type Sealer interface {
	Seal([]byte) ([]byte, error)
	Open([]byte) ([]byte, error)
}

// Queue owns the jobs.
type Queue struct {
	mu      sync.Mutex
	dir     string
	driver  printer.Driver
	seal    Sealer
	offset  func(printer string) config.Offset
	jobs    map[string]*Job
	active  map[string]bool // printers with a job on the way
	changed chan struct{}   // closed and replaced on every change
	wake    chan struct{}
	stopped bool
	running sync.WaitGroup
	now     func() time.Time
}

// Open loads the jobs left on disk. With resume, jobs that had not started keep
// their place; otherwise they wait for a person.
func Open(dir string, driver printer.Driver, seal Sealer, offset func(string) config.Offset, resume bool) (*Queue, error) {
	q := &Queue{
		dir: dir, driver: driver, seal: seal, offset: offset,
		jobs: map[string]*Job{}, active: map[string]bool{},
		changed: make(chan struct{}), wake: make(chan struct{}, 1), now: time.Now,
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name(), "job.json"))
		var j Job
		if err != nil || json.Unmarshal(raw, &j) != nil || j.Key() != e.Name() {
			// Written without its job file, so no site was told it was accepted.
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
			continue
		}
		q.jobs[e.Name()] = &j
		switch {
		case j.State == Printing:
			q.set(&j, Unknown, fault.Interrupted)
		case j.State == Queued && !resume:
			q.set(&j, Held, nil)
		}
	}
	return q, nil
}

// Request is a new job from a site.
type Request struct {
	ID      string
	Origin  string
	Title   string
	Printer string
	Size    config.Size
	Copies  int
	Pages   [][]byte
}

func (r Request) hash() string {
	h := sha256.New()
	_ = json.NewEncoder(h).Encode([]any{r.Title, r.Size, r.Copies}) // plain data into a hash cannot fail
	for _, p := range r.Pages {
		sum := sha256.Sum256(p)
		h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (r Request) check() error {
	if len(r.Pages) == 0 || r.Copies < 1 {
		return fault.Invalid
	}
	total := 0
	for _, p := range r.Pages {
		total += len(p)
	}
	if len(r.Pages) > MaxPages || total > MaxBytes {
		return fault.TooLarge
	}
	for _, p := range r.Pages {
		w, h, err := raster.Check(p)
		if err != nil {
			return err
		}
		// A page of another shape would come out stretched. Allow for rounding
		// to whole pixels.
		if math.Abs(float64(w)/float64(h)*r.Size.H/r.Size.W-1) > 0.02 {
			return fault.BadImage
		}
	}
	return nil
}

// Add accepts a job. The same request again returns the first job with created
// false. The job is on disk before Add returns.
func (q *Queue) Add(r Request) (job Job, created bool, err error) {
	hash := r.hash()
	q.mu.Lock()
	defer q.mu.Unlock()
	if old := q.jobs[key(r.Origin, r.ID)]; old != nil {
		if old.Hash != hash {
			return Job{}, false, fault.JobMismatch
		}
		return *old, false, nil
	}
	if err := r.check(); err != nil {
		return Job{}, false, err
	}
	if q.stopped {
		return Job{}, false, fault.Paused
	}
	now := q.now()
	j := &Job{
		ID: r.ID, Origin: r.Origin, State: Queued, Title: r.Title, Printer: r.Printer, Size: r.Size,
		Copies: r.Copies, Pages: len(r.Pages), FromCopy: 1, Hash: hash, CreatedAt: now, QueuedAt: now,
	}
	dir := filepath.Join(q.dir, j.Key())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Job{}, false, err
	}
	for i, p := range r.Pages {
		sealed, err := q.seal.Seal(p)
		if err == nil {
			err = config.WriteFile(filepath.Join(dir, strconv.Itoa(i)+".page"), sealed)
		}
		if err != nil {
			_ = os.RemoveAll(dir)
			return Job{}, false, err
		}
	}
	if err := q.save(j); err != nil {
		_ = os.RemoveAll(dir)
		return Job{}, false, err
	}
	q.jobs[j.Key()] = j
	q.notify()
	return *j, true, nil
}

// Get returns one job of a site.
func (q *Queue) Get(origin, id string) (Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	j := q.jobs[key(origin, id)]
	if j == nil {
		return Job{}, fault.NotFound
	}
	return *j, nil
}

// List returns jobs newest first. An empty origin means every site.
func (q *Queue) List(origin string) []Job {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := []Job{}
	for _, j := range q.jobs {
		if origin == "" || j.Origin == origin {
			out = append(out, *j)
		}
	}
	slices.SortFunc(out, func(a, b Job) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return out
}

// Wait returns the job once it is neither queued nor printing, or when ctx ends.
func (q *Queue) Wait(ctx context.Context, origin, id string) (Job, error) {
	for {
		q.mu.Lock()
		changed := q.changed
		q.mu.Unlock()
		j, err := q.Get(origin, id)
		if err != nil || (j.State != Queued && j.State != Printing) {
			return j, err
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return j, nil
		}
	}
}

// Changed returns a channel that closes at the next change.
func (q *Queue) Changed() <-chan struct{} {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.changed
}

// Cancel drops a job that is not on its way to the printer.
func (q *Queue) Cancel(origin, id string) (Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	j := q.jobs[key(origin, id)]
	if j == nil {
		return Job{}, fault.NotFound
	}
	if j.State != Queued && !j.State.waiting() {
		return *j, fault.JobState
	}
	return *j, q.set(j, Cancelled, nil)
}

// Resume prints a waiting job because a person asked for it. fromCopy skips
// copies that already came out.
func (q *Queue) Resume(origin, id string, fromCopy int) (Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	j := q.jobs[key(origin, id)]
	switch {
	case j == nil:
		return Job{}, fault.NotFound
	case !j.State.waiting():
		return *j, fault.JobState
	case fromCopy < 1 || fromCopy > j.Copies:
		return *j, fault.Invalid
	case q.stopped:
		return *j, fault.Paused
	}
	j.FromCopy, j.QueuedAt = fromCopy, q.now()
	err := q.set(j, Queued, nil)
	return *j, err
}

// Pending counts the jobs that would be lost or delayed by quitting now.
func (q *Queue) Pending() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	n := 0
	for _, j := range q.jobs {
		if j.State == Queued || j.State == Printing {
			n++
		}
	}
	return n
}

// Run prints until ctx ends, then waits up to grace for documents that are
// already on their way to a printer.
func (q *Queue) Run(ctx context.Context, grace time.Duration) {
	printCtx, abandon := context.WithCancel(context.WithoutCancel(ctx))
	defer abandon()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		q.step(printCtx)
		select {
		case <-ctx.Done():
			q.mu.Lock()
			q.stopped = true
			q.mu.Unlock()
			done := make(chan struct{})
			go func() { q.running.Wait(); close(done) }()
			select {
			case <-done:
			case <-time.After(grace):
			}
			return
		case <-q.wake:
		case <-tick.C:
		}
	}
}

// step ages the jobs and starts the oldest one on every free printer.
func (q *Queue) step(ctx context.Context) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	next := map[string]*Job{}
	for k, j := range q.jobs {
		switch {
		case j.State.ended():
			if now.Sub(*j.EndedAt) > forgetAfter {
				delete(q.jobs, k)
				_ = os.RemoveAll(filepath.Join(q.dir, k))
			}
		case j.State != Printing && now.Sub(j.CreatedAt) > expireAfter:
			q.set(j, Cancelled, fault.JobExpired)
		case j.State == Queued && now.Sub(j.QueuedAt) > holdAfter:
			q.set(j, Held, nil)
		case j.State == Queued && !q.active[j.Printer]:
			if n := next[j.Printer]; n == nil || j.QueuedAt.Before(n.QueuedAt) {
				next[j.Printer] = j
			}
		}
	}
	for _, j := range next {
		// Without a record that printing began, a crash could print it twice.
		if err := q.set(j, Printing, nil); err != nil {
			q.set(j, Failed, fault.Internal)
			continue
		}
		q.active[j.Printer] = true
		q.running.Add(1)
		go q.print(ctx, *j)
	}
}

func (q *Queue) print(ctx context.Context, j Job) {
	defer q.running.Done()
	err := q.deliver(ctx, j)
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.active, j.Printer)
	live := q.jobs[j.Key()]
	switch {
	case err == nil:
		q.set(live, Done, nil)
	case errors.Is(err, printer.ErrOutcomeUnknown):
		q.set(live, Unknown, fault.Interrupted)
	default:
		q.set(live, Failed, fault.From(err))
	}
	q.poke()
}

func (q *Queue) deliver(ctx context.Context, j Job) error {
	doc := printer.Doc{Title: j.Title, Size: j.Size, FirstCopy: j.FromCopy, Copies: j.Copies, Offset: q.offset(j.Printer)}
	for i := range j.Pages {
		sealed, err := os.ReadFile(filepath.Join(q.dir, j.Key(), strconv.Itoa(i)+".page"))
		if err != nil {
			return err
		}
		page, err := q.seal.Open(sealed)
		if err != nil {
			return err
		}
		doc.Pages = append(doc.Pages, page)
	}
	return q.driver.Print(ctx, j.Printer, doc)
}

// set changes the state and saves it. Images go as soon as nobody can need them.
func (q *Queue) set(j *Job, s State, reason *fault.Error) error {
	j.State, j.Error, j.EndedAt = s, reason, nil
	if s.ended() {
		now := q.now()
		j.EndedAt = &now
	}
	attrs := []any{"job", j.ID, "site", j.Origin, "printer", j.Printer, "state", s}
	if reason != nil {
		attrs = append(attrs, "reason", reason.Code)
	}
	slog.Info("job", attrs...)
	err := q.save(j)
	if err != nil {
		slog.Error("save job", "job", j.ID, "err", err)
	}
	if s.ended() {
		for i := range j.Pages {
			_ = os.Remove(filepath.Join(q.dir, j.Key(), strconv.Itoa(i)+".page"))
		}
	}
	q.notify()
	return err
}

func (q *Queue) save(j *Job) error {
	raw, err := json.Marshal(j)
	if err != nil {
		return err
	}
	return config.WriteFile(filepath.Join(q.dir, j.Key(), "job.json"), raw)
}

func (q *Queue) notify() {
	close(q.changed)
	q.changed = make(chan struct{})
	q.poke()
}

func (q *Queue) poke() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}
