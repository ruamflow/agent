package scan

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ruamflow/agent/internal/fault"
)

func TestESCL(t *testing.T) {
	left, busy, settings, deleted := 2, 1, "", false
	mux := http.NewServeMux()
	mux.HandleFunc("POST /eSCL/ScanJobs", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		settings = string(b)
		w.Header().Set("Location", "http://scanner.invalid/eSCL/ScanJobs/7") // a name we cannot resolve
		w.WriteHeader(201)
	})
	mux.HandleFunc("GET /eSCL/ScanJobs/7/NextDocument", func(w http.ResponseWriter, _ *http.Request) {
		switch {
		case busy > 0:
			busy--
			w.WriteHeader(503)
		case left > 0:
			left--
			w.Write([]byte("\xff\xd8\xff page"))
		default:
			w.WriteHeader(404)
		}
	})
	mux.HandleFunc("DELETE /eSCL/ScanJobs/7", func(http.ResponseWriter, *http.Request) { deleted = true })
	s := httptest.NewServer(mux)
	defer s.Close()
	device := s.URL + "/eSCL"
	e := &escl{client: s.Client(), find: func(context.Context) ([]Device, error) {
		return []Device{{ID: device, Feeder: true, Duplex: true}}, nil
	}}
	pages := 0
	err := e.Scan(t.Context(), device, Options{DPI: 300, Mode: "gray", Duplex: true}, func(b []byte) {
		if MIME(b) == "image/jpeg" {
			pages++
		}
	})
	if err != nil || pages != 2 || !deleted {
		t.Fatalf("pages=%d deleted=%v err=%v", pages, deleted, err)
	}
	for _, want := range []string{"Feeder", "Grayscale8", "<scan:XResolution>300<", "<scan:Duplex>true<"} {
		if !strings.Contains(settings, want) {
			t.Errorf("settings lack %s", want)
		}
	}
	if err := e.Scan(t.Context(), "http://10.0.0.1/admin", Options{}, nil); !errors.Is(err, fault.ScannerMissing) {
		t.Errorf("a site must not choose the address: %v", err)
	}
}
