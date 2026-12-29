package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pb33f/libopenapi"
	validator "github.com/pb33f/libopenapi-validator"

	"github.com/ruamflow/agent/internal/card"
	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/demo"
	"github.com/ruamflow/agent/internal/desktop"
	"github.com/ruamflow/agent/internal/printer"
	"github.com/ruamflow/agent/internal/queue"
	"github.com/ruamflow/agent/internal/scan"
)

const (
	clinic = "https://clinic.example"
	jobID1 = "11111111-1111-4111-8111-111111111111"
)

type world struct {
	t                *testing.T
	url              string
	printer          *demo.Printer
	reader           *demo.CardReader
	inserted, paused atomic.Bool
	server           *Server
	check            validator.Validator
	seen             map[string]bool // operations whose good answer was checked
}

func newWorld(t *testing.T) *world {
	t.Helper()
	dir := t.TempDir()
	store, err := config.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	vault, err := desktop.OpenVault(dir)
	if err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, printer: &demo.Printer{}, seen: map[string]bool{}}
	w.reader = &demo.CardReader{Present: w.inserted.Load}
	q, err := queue.Open(filepath.Join(dir, "queue"), w.printer, vault, func(string) config.Offset { return config.Offset{} }, false)
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan struct{})
	go func() { q.Run(t.Context(), 5*time.Second); close(stopped) }()
	t.Cleanup(func() { <-stopped }) // it still writes to the folder that is about to go
	w.server = &Server{
		Version: "1.0.0", Store: store, Pairing: NewPairing(store), Printers: w.printer, Queue: q,
		Drawer: &Drawer{Printers: w.printer, Store: store}, Cards: card.NewWith(w.reader.Open), Scans: scan.New(demo.Scanner{}),
		Paused: w.paused.Load,
	}
	s := httptest.NewServer(LocalHost(w.server.Handler()))
	t.Cleanup(s.Close)
	w.url = s.URL

	raw, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := libopenapi.NewDocument(raw)
	if err != nil {
		t.Fatal(err)
	}
	v, errs := validator.NewValidator(doc)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	w.check = v
	return w
}

type answer struct {
	status int
	header http.Header
	body   []byte
}

func (a answer) json(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(a.body, v); err != nil {
		t.Fatalf("%s: %v", a.body, err)
	}
}

func (a answer) code() string {
	var e struct{ Code string }
	_ = json.Unmarshal(a.body, &e)
	return e.Code
}

func (w *world) request(method, path, token, mime string, body []byte) *http.Request {
	r, err := http.NewRequestWithContext(w.t.Context(), method, w.url+path, bytes.NewReader(body))
	if err != nil {
		w.t.Fatal(err)
	}
	r.Header.Set("Origin", clinic)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if mime != "" {
		r.Header.Set("Content-Type", mime)
	}
	return r
}

// do sends a request and checks the answer against the contract.
func (w *world) do(method, path, token string, body any) answer {
	w.t.Helper()
	var raw []byte
	mime := ""
	if body != nil {
		raw, _ = json.Marshal(body)
		mime = "application/json"
	}
	return w.send(w.request(method, path, token, mime, raw), raw)
}

func (w *world) send(r *http.Request, sent []byte) answer {
	w.t.Helper()
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		w.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		w.t.Fatal(err)
	}
	r.Body, res.Body = io.NopCloser(bytes.NewReader(sent)), io.NopCloser(bytes.NewReader(raw))
	r.URL.Host, r.Host = "127.0.0.1:18622", "127.0.0.1:18622"
	if ok, errs := w.check.ValidateHttpResponse(r, res); !ok {
		for _, e := range errs {
			w.t.Errorf("%s %s answered %d outside the contract: %s %s\n%s", r.Method, r.URL.Path, res.StatusCode, e.Message, e.Reason, raw)
		}
	}
	if res.StatusCode < 300 {
		w.seen[r.Method+" "+r.URL.Path] = true
	}
	return answer{res.StatusCode, res.Header, raw}
}

func (w *world) pair() string {
	w.t.Helper()
	code, _, err := w.server.Pairing.Start(config.Allow{Print: true, Drawer: true, Card: true, Scan: true})
	if err != nil {
		w.t.Fatal(err)
	}
	a := w.do("POST", "/v1/pair", "", map[string]string{"code": code, "name": "RuamFlow Clinic"})
	var out struct{ Token string }
	a.json(w.t, &out)
	if a.status != 200 || out.Token == "" {
		w.t.Fatalf("pair: %d %s", a.status, a.body)
	}
	return out.Token
}

func (w *world) print(token, id string, job map[string]any) answer {
	w.t.Helper()
	page, err := printer.TestPage(config.Size{W: 80, H: 50}, 203)
	if err != nil {
		w.t.Fatal(err)
	}
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	raw, _ := json.Marshal(job)
	for _, p := range []struct {
		name, mime string
		data       []byte
	}{{"job", "application/json", raw}, {"page", "image/png", page}} {
		part, _ := m.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {`form-data; name="` + p.name + `"; filename="` + p.name + `"`}, "Content-Type": {p.mime}})
		part.Write(p.data)
	}
	m.Close()
	return w.send(w.request("PUT", "/v1/print-jobs/"+id, token, m.FormDataContentType(), b.Bytes()), b.Bytes())
}

var labelJob = map[string]any{"purpose": "drug-label", "title": "RX-1", "size": map[string]any{"w": 80, "h": 50}}

func TestEveryRouteFollowsTheContract(t *testing.T) {
	w := newWorld(t)
	if a := w.do("GET", "/v1/health", "", nil); a.status != 200 {
		t.Fatal(a.status)
	}
	token := w.pair()
	w.do("GET", "/v1/status", token, nil)
	w.do("GET", "/v1/printers", token, nil)

	purposes := []map[string]any{{"id": "drug-label", "name": map[string]string{"th": "ฉลากยา", "en": "Drug label"}, "size": map[string]any{"w": 80, "h": 50}}}
	if a := w.do("PUT", "/v1/purposes", token, purposes); !strings.Contains(string(a.body), `"printer":null`) {
		t.Fatalf("%s", a.body)
	}
	if a := w.print(token, jobID1, labelJob); a.code() != "no-printer" {
		t.Fatalf("before the user chose a printer: %s", a.body)
	}
	w.server.Store.Update(func(c *config.Config) error {
		c.Site(clinic).Purpose("drug-label").Printer = "Demo_Label"
		c.Drawer.Printer = "Demo_Receipt"
		return nil
	})
	if a := w.do("PUT", "/v1/purposes", token, purposes); !strings.Contains(string(a.body), `"printer":"Demo_Label"`) {
		t.Fatalf("sending the list again must keep the chosen printer: %s", a.body)
	}
	if a := w.print(token, jobID1, labelJob); a.status != 201 {
		t.Fatalf("%d %s", a.status, a.body)
	}
	a := w.do("GET", "/v1/print-jobs/"+jobID1+"?wait=10", token, nil)
	if !strings.Contains(string(a.body), `"state":"done"`) {
		t.Fatalf("%s", a.body)
	}
	if a := w.print(token, jobID1, labelJob); a.status != 200 || len(w.printer.Printed()) != 1 {
		t.Fatalf("again: %d, printed %d", a.status, len(w.printer.Printed()))
	}
	w.do("GET", "/v1/print-jobs?state=done,held", token, nil)
	if a := w.do("DELETE", "/v1/print-jobs/"+jobID1, token, nil); a.code() != "job-state" {
		t.Fatalf("%s", a.body)
	}
	if a := w.do("POST", "/v1/print-jobs/"+jobID1+"/resume", token, map[string]int{"fromCopy": 1}); a.code() != "job-state" {
		t.Fatalf("%s", a.body)
	}

	for range 2 {
		if a := w.do("PUT", "/v1/drawer-openings/"+jobID1, token, nil); a.status != 204 {
			t.Fatalf("%d %s", a.status, a.body)
		}
	}
	if n := len(w.printer.Pulses); n != 1 || !bytes.Equal(w.printer.Pulses[0], []byte{0x1b, 'p', 0, 25, 250}) {
		t.Fatalf("drawer pulses: %v", w.printer.Pulses)
	}
	w.printer.Set("Demo_Receipt", printer.PaperOut)
	if a := w.do("PUT", "/v1/drawer-openings/22222222-1111-4111-8111-111111111111", token, nil); a.code() != "printer-not-ready" {
		t.Fatalf("%s", a.body)
	}

	w.do("GET", "/v1/devices", token, nil)
	var scanned struct{ ID string }
	w.do("POST", "/v1/jobs", token, map[string]any{"device": "demo", "dpi": 300, "mode": "gray", "duplex": false}).json(t, &scanned)
	for n, want := range map[string]int{"1": 200, "2": 200} {
		if a := w.do("GET", "/v1/jobs/"+scanned.ID+"/pages/"+n, token, nil); a.status != want {
			t.Fatalf("page %s: %d", n, a.status)
		}
	}
	if a := w.do("GET", "/v1/jobs/"+scanned.ID+"/pages/3", token, nil); a.status != 204 {
		t.Fatalf("after the last page: %d", a.status)
	}
	if a := w.do("GET", "/v1/jobs/"+scanned.ID+"/pages/1", token, nil); a.status != 404 {
		t.Fatalf("a page is handed over once: %d", a.status)
	}
	w.do("DELETE", "/v1/jobs/"+scanned.ID, token, nil)

	if a := w.do("DELETE", "/v1/pair", token, nil); a.status != 204 {
		t.Fatal(a.status)
	}
	if a := w.do("GET", "/v1/status", token, nil); a.status != 401 {
		t.Fatalf("after unpairing: %d", a.status)
	}
}

// Every route but the two open ones must refuse a stranger.
func TestStrangersAreRefused(t *testing.T) {
	w := newWorld(t)
	token := w.pair()
	routes := []string{
		"DELETE /v1/pair", "GET /v1/status", "PUT /v1/purposes", "GET /v1/printers", "GET /v1/print-jobs",
		"PUT /v1/print-jobs/" + jobID1, "GET /v1/print-jobs/" + jobID1, "DELETE /v1/print-jobs/" + jobID1, "POST /v1/print-jobs/" + jobID1 + "/resume",
		"PUT /v1/drawer-openings/" + jobID1, "GET /v1/card-events?fields=cid", "GET /v1/devices", "POST /v1/jobs", "GET /v1/jobs/x/pages/1", "DELETE /v1/jobs/x",
	}
	for _, route := range routes {
		method, path, _ := strings.Cut(route, " ")
		for name, c := range map[string]struct {
			change func(*http.Request)
			want   int
		}{
			"no token":        {func(r *http.Request) { r.Header.Del("Authorization") }, 401},
			"wrong token":     {func(r *http.Request) { r.Header.Set("Authorization", "Bearer x") }, 401},
			"another site":    {func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }, 401},
			"plain http site": {func(r *http.Request) { r.Header.Set("Origin", "http://clinic.example") }, 403},
			"no origin":       {func(r *http.Request) { r.Header.Del("Origin") }, 403},
			"null origin":     {func(r *http.Request) { r.Header.Set("Origin", "null") }, 403},
			"rebound name":    {func(r *http.Request) { r.Host = "evil.example:18622" }, 403},
		} {
			r := w.request(method, path, token, "", nil)
			c.change(r)
			res, err := http.DefaultClient.Do(r)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != c.want {
				t.Errorf("%s with %s: %d, want %d", route, name, res.StatusCode, c.want)
			}
		}
	}
}

func TestSiteUsesOnlyWhatTheUserAllowed(t *testing.T) {
	w := newWorld(t)
	token := w.pair()
	w.server.Store.Update(func(c *config.Config) error { c.Site(clinic).Allow = config.Allow{}; return nil })
	for _, path := range []string{"/v1/printers", "/v1/devices", "/v1/card-events?fields=cid"} {
		if a := w.do("GET", path, token, nil); a.code() != "feature-off" {
			t.Errorf("%s: %s", path, a.body)
		}
	}
	w.server.Store.Update(func(c *config.Config) error { c.Site(clinic).Allow.Card = true; return nil })
	if a := w.do("GET", "/v1/card-events?fields=cid,photo", token, nil); a.code() != "feature-off" {
		t.Errorf("the photo is off by default: %s", a.body)
	}
}

func TestPairingCode(t *testing.T) {
	w := newWorld(t)
	if a := w.do("POST", "/v1/pair", "", map[string]string{"code": "000000"}); a.code() != "bad-code" {
		t.Fatalf("without a code on screen: %s", a.body)
	}
	code, _, _ := w.server.Pairing.Start(config.Allow{})
	wrong := "000000"
	if code == wrong {
		wrong = "000001"
	}
	for i := range 5 {
		w.do("POST", "/v1/pair", "", map[string]string{"code": wrong})
		_ = i
	}
	if a := w.do("POST", "/v1/pair", "", map[string]string{"code": code}); a.status != 429 {
		t.Fatalf("the right code after five wrong ones: %d", a.status)
	}
	code, _, _ = w.server.Pairing.Start(config.Allow{})
	w.server.Pairing.now = func() time.Time { return time.Now().Add(3 * time.Minute) }
	if a := w.do("POST", "/v1/pair", "", map[string]string{"code": code}); a.code() != "bad-code" {
		t.Fatalf("an old code: %s", a.body)
	}
	w.server.Pairing.now = time.Now
	first := w.pair()
	if a := w.do("POST", "/v1/pair", "", map[string]string{"code": code}); a.status == 200 {
		t.Fatal("a code works once")
	}
	w.pair()
	if a := w.do("GET", "/v1/status", first, nil); a.status != 401 {
		t.Fatalf("pairing again must end the old token: %d", a.status)
	}
}

func TestPaused(t *testing.T) {
	w := newWorld(t)
	token := w.pair()
	w.paused.Store(true)
	job := map[string]any{"printer": "Demo_Label", "title": "RX-1", "size": map[string]any{"w": 80, "h": 50}}
	if a := w.print(token, jobID1, job); a.status != 503 {
		t.Fatalf("%d %s", a.status, a.body)
	}
	w.paused.Store(false)
	if a := w.print(token, jobID1, job); a.status != 201 {
		t.Fatalf("%d %s", a.status, a.body)
	}
	w.paused.Store(true)
	if a := w.print(token, jobID1, job); a.status != 200 {
		t.Fatalf("an accepted job answers even while paused: %d", a.status)
	}
}

func TestJobIDCannotLeaveTheFolder(t *testing.T) {
	w := newWorld(t)
	token := w.pair()
	for _, id := range []string{"..%2f..%2fx", "x", "11111111111141118111111111111111"} {
		if a := w.do("GET", "/v1/print-jobs/"+id, token, nil); a.status != 400 {
			t.Errorf("%s: %d", id, a.status)
		}
	}
}

type events struct {
	t     *testing.T
	lines *bufio.Scanner
	close func()
}

func (w *world) listen(token, fields string) *events {
	w.t.Helper()
	res, err := http.DefaultClient.Do(w.request("GET", "/v1/card-events?fields="+fields, token, "", nil))
	if err != nil {
		w.t.Fatal(err)
	}
	if ct := res.Header.Get("Content-Type"); res.StatusCode != 200 || ct != "text/event-stream" {
		w.t.Fatalf("%d %s", res.StatusCode, ct)
	}
	return &events{w.t, bufio.NewScanner(res.Body), func() { res.Body.Close() }}
}

func (e *events) next() (kind, data string) {
	e.t.Helper()
	for e.lines.Scan() {
		if v, ok := strings.CutPrefix(e.lines.Text(), "event: "); ok {
			kind = v
		}
		if v, ok := strings.CutPrefix(e.lines.Text(), "data: "); ok {
			return kind, v
		}
	}
	e.t.Fatal("the stream ended")
	return "", ""
}

func (e *events) want(kinds ...string) (data string) {
	e.t.Helper()
	for _, want := range kinds {
		var got string
		if got, data = e.next(); got != want {
			e.t.Fatalf("event %s %s, want %s", got, data, want)
		}
	}
	return data
}

func TestCardArrivesAsItHappens(t *testing.T) {
	w := newWorld(t)
	token := w.pair()
	if n, _ := w.reader.Sessions(); n != 0 {
		t.Fatal("the reader was opened before anyone listened")
	}
	page := w.listen(token, "cid,nameTh,address,expireDate")
	page.want("waiting")
	w.inserted.Store(true)
	start := time.Now()
	data := page.want("reading", "card")
	if took := time.Since(start); took > time.Second {
		t.Errorf("the card took %s", took)
	}
	want := `{"cid":"0000000000001","nameTh":{"prefix":"นาย","first":"ทดสอบ","middle":"","last":"ระบบดี"},` +
		`"address":{"houseNo":"99/1","moo":"4","soi":"ตัวอย่าง","road":"ถนนทดสอบ","subdistrict":"ในเมือง","district":"เมือง","province":"ขอนแก่น"},"expireDate":"9999-12-31"}`
	if data != want {
		t.Errorf("card\n got %s\nwant %s", data, want)
	}

	late := w.listen(token, "cid") // the card is already in
	if data := late.want("card"); data != `{"cid":"0000000000001"}` {
		t.Errorf("only the fields asked for: %s", data)
	}
	w.inserted.Store(false)
	page.want("removed")
	late.want("removed")

	page.close()
	late.close()
	for range 100 {
		if opened, closed := w.reader.Sessions(); opened == closed {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("the reader is still in use after the last page closed")
}

// One open page follows card after card, with no new request.
func TestCardsOneAfterAnother(t *testing.T) {
	w := newWorld(t)
	token := w.pair()
	page := w.listen(token, "cid")
	defer page.close()
	page.want("waiting")
	for range 5 {
		w.inserted.Store(true)
		page.want("reading", "card")
		w.inserted.Store(false)
		page.want("removed")
	}
	if opened, _ := w.reader.Sessions(); opened != 1 {
		t.Errorf("the reader was opened %d times", opened)
	}
}

func TestPhoto(t *testing.T) {
	w := newWorld(t)
	token := w.pair()
	w.server.Store.Update(func(c *config.Config) error { c.CardFields = config.CardFields; return nil })
	w.inserted.Store(true)
	plain := w.listen(token, "cid")
	defer plain.close()
	plain.want("waiting", "reading", "card")
	withPhoto := w.listen(token, "photo") // joins after a read without the photo
	defer withPhoto.close()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if kind, data := withPhoto.next(); kind == "card" && strings.Contains(data, `"photo":"/9j/`) {
			return
		}
	}
	t.Error("no photo came")
}
