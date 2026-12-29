package queue

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/demo"
	"github.com/ruamflow/agent/internal/desktop"
	"github.com/ruamflow/agent/internal/fault"
	"github.com/ruamflow/agent/internal/printer"
)

const (
	site = "https://clinic.example"
	id1  = "11111111-1111-4111-8111-111111111111"
	id2  = "22222222-2222-4222-8222-222222222222"
)

var label = config.Size{W: 80, H: 50}

func request(t *testing.T, id string) Request {
	t.Helper()
	page, err := printer.TestPage(label, 203)
	if err != nil {
		t.Fatal(err)
	}
	return Request{ID: id, Origin: site, Title: "RX-1", Printer: "Demo_Label", Size: label, Copies: 1, Pages: [][]byte{page}}
}

func open(t *testing.T, dir string, d printer.Driver, resume bool) *Queue {
	t.Helper()
	vault, err := desktop.OpenVault(dir)
	if err != nil {
		t.Fatal(err)
	}
	q, err := Open(filepath.Join(dir, "queue"), d, vault, func(string) config.Offset { return config.Offset{} }, resume)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func add(t *testing.T, q *Queue, r Request) Job {
	t.Helper()
	j, _, err := q.Add(r)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func state(t *testing.T, q *Queue, id string) State {
	t.Helper()
	j, err := q.Get(site, id)
	if err != nil {
		t.Fatal(err)
	}
	return j.State
}

func TestSendingAgainPrintsOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &demo.Printer{}
		q := open(t, t.TempDir(), p, false)
		ctx, stop := context.WithCancel(t.Context())
		go q.Run(ctx, time.Second)
		r := request(t, id1)
		for i := range 10 {
			_, created, err := q.Add(r)
			if err != nil || created != (i == 0) {
				t.Fatalf("send %d: created=%v err=%v", i, created, err)
			}
			time.Sleep(time.Second)
		}
		if n := len(p.Printed()); n != 1 {
			t.Fatalf("printed %d times", n)
		}
		r.Copies = 2
		if _, _, err := q.Add(r); !errors.Is(err, fault.JobMismatch) {
			t.Fatalf("other content under the same id: %v", err)
		}
		stop()
		synctest.Wait()
	})
}

// A crash at any point must never lead to a second print that nobody asked for.
func TestCrashNeverPrintsAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		hung := &demo.Printer{Before: func(ctx context.Context, _ printer.Doc) error {
			<-ctx.Done()
			return printer.ErrOutcomeUnknown
		}}
		q := open(t, dir, hung, false)
		add(t, q, request(t, id1))
		add(t, q, request(t, id2))
		ctx, crash := context.WithCancel(t.Context())
		q.step(ctx) // the first job is on its way, the second still waits; then the process dies
		var printing, waiting string
		for _, id := range []string{id1, id2} {
			if state(t, q, id) == Printing {
				printing = id
			} else {
				waiting = id
			}
		}

		for _, resume := range []bool{true, false} {
			p := &demo.Printer{}
			copied := t.TempDir()
			if err := os.CopyFS(copied, os.DirFS(dir)); err != nil {
				t.Fatal(err)
			}
			again := open(t, copied, p, resume)
			ctx, stop := context.WithCancel(t.Context())
			go again.Run(ctx, time.Second)
			time.Sleep(time.Hour)
			if s := state(t, again, printing); s != Unknown {
				t.Errorf("resume=%v: interrupted job is %s", resume, s)
			}
			want, prints := Held, 0
			if resume {
				want, prints = Done, 1
			}
			if s := state(t, again, waiting); s != want || len(p.Printed()) != prints {
				t.Errorf("resume=%v: waiting job is %s after %d prints", resume, s, len(p.Printed()))
			}
			if _, err := again.Resume(site, printing, 1); err != nil {
				t.Errorf("a person must be able to print it: %v", err)
			}
			time.Sleep(time.Minute)
			if s := state(t, again, printing); s != Done {
				t.Errorf("after a person asked: %s", s)
			}
			stop()
			synctest.Wait()
		}
		crash()
		synctest.Wait()
	})
}

func TestLateJobsWaitForAPerson(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		p := &demo.Printer{Before: func(context.Context, printer.Doc) error { <-release; return nil }}
		q := open(t, t.TempDir(), p, false)
		ctx, stop := context.WithCancel(t.Context())
		go q.Run(ctx, time.Second)
		add(t, q, request(t, id1))
		time.Sleep(time.Second)
		add(t, q, request(t, id2))
		time.Sleep(3 * time.Minute)
		if a, b := state(t, q, id1), state(t, q, id2); a != Printing || b != Held {
			t.Fatalf("states %s and %s", a, b)
		}
		close(release)
		time.Sleep(time.Minute)
		if n := len(p.Printed()); n != 1 {
			t.Fatalf("printed %d, the late job must wait", n)
		}
		time.Sleep(25 * time.Hour)
		j, _ := q.Get(site, id2)
		if j.State != Cancelled || !errors.Is(j.Error, fault.JobExpired) {
			t.Fatalf("after a day: %s %v", j.State, j.Error)
		}
		stop()
		synctest.Wait()
	})
}

func TestResumeFromCopy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fail := true
		p := &demo.Printer{Before: func(context.Context, printer.Doc) error {
			if fail {
				fail = false
				return printer.ErrOutcomeUnknown
			}
			return nil
		}}
		q := open(t, t.TempDir(), p, false)
		ctx, stop := context.WithCancel(t.Context())
		go q.Run(ctx, time.Second)
		r := request(t, id1)
		r.Copies = 5
		add(t, q, r)
		time.Sleep(time.Second)
		if _, err := q.Resume(site, id1, 6); !errors.Is(err, fault.Invalid) {
			t.Fatalf("copy 6 of 5: %v", err)
		}
		if _, err := q.Resume(site, id1, 4); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Second)
		if d := p.Printed()[0]; d.FirstCopy != 4 || d.Copies != 5 {
			t.Fatalf("copies %d to %d", d.FirstCopy, d.Copies)
		}
		stop()
		synctest.Wait()
	})
}

func TestPagesAreSealedAndRemoved(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		q := open(t, dir, &demo.Printer{}, false)
		r := request(t, id1)
		j := add(t, q, r)
		files := func() []string {
			f, _ := filepath.Glob(filepath.Join(dir, "queue", j.Key(), "*.page"))
			return f
		}
		raw, err := os.ReadFile(files()[0])
		if err != nil || bytes.Contains(raw, []byte("PNG")) || bytes.Contains(raw, r.Pages[0][:64]) {
			t.Fatalf("page is readable on disk (%v)", err)
		}
		ctx, stop := context.WithCancel(t.Context())
		go q.Run(ctx, time.Second)
		time.Sleep(time.Second)
		if state(t, q, id1) != Done || len(files()) != 0 {
			t.Fatalf("pages left after printing: %v", files())
		}
		stop()
		synctest.Wait()
	})
}

func TestRefusesBadPages(t *testing.T) {
	q := open(t, t.TempDir(), &demo.Printer{}, false)
	good := request(t, id1).Pages[0]
	huge := append([]byte(nil), good...)
	copy(huge[16:24], []byte{0, 0, 0xff, 0xff, 0, 0, 0xff, 0xff}) // width and height in the PNG header
	for name, c := range map[string]struct {
		change func(*Request)
		want   *fault.Error
	}{
		"not an image": {func(r *Request) { r.Pages = [][]byte{[]byte("hello")} }, fault.BadImage},
		"wrong shape":  {func(r *Request) { r.Size.H = 100 }, fault.BadImage},
		"no pages":     {func(r *Request) { r.Pages = nil }, fault.Invalid},
		"too many":     {func(r *Request) { r.Pages = make([][]byte, MaxPages+1) }, fault.TooLarge},
		"image bombs":  {func(r *Request) { r.Pages = [][]byte{huge} }, fault.BadImage},
	} {
		r := request(t, id1)
		c.change(&r)
		_, _, err := q.Add(r)
		if name == "image bombs" { // refused by its header, whichever check sees it first
			if err == nil || !strings.Contains("bad-image too-large", fault.From(err).Code) {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}

func TestSitesDoNotSeeEachOther(t *testing.T) {
	q := open(t, t.TempDir(), &demo.Printer{}, false)
	add(t, q, request(t, id1))
	other := request(t, id1)
	other.Origin, other.Title = "https://other.example", "B-1"
	add(t, q, other) // the same id from another site is another job
	if j, _ := q.Get(site, id1); j.Title != "RX-1" {
		t.Fatalf("got %q", j.Title)
	}
	if _, err := q.Cancel("https://third.example", id1); !errors.Is(err, fault.NotFound) {
		t.Fatal(err)
	}
}
