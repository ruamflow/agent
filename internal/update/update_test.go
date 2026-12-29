package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestOnlyASignedNewerReleaseIsFetched(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	_, stranger, _ := ed25519.GenerateKey(nil)
	installer := []byte("installer 1.2.0")
	sumsFor := func(version string, b []byte) string {
		sum := sha256.Sum256(b)
		return hex.EncodeToString(sum[:]) + "  " + Installer(version) + "\n"
	}
	for name, c := range map[string]struct {
		tag, sums string
		file      []byte
		key       ed25519.PrivateKey
		ok        bool
	}{
		"good":                  {"v1.2.0", sumsFor("1.2.0", installer), installer, priv, true},
		"one byte changed":      {"v1.2.0", sumsFor("1.2.0", installer), []byte("installer 1.2.1"), priv, false},
		"signed by a stranger":  {"v1.2.0", sumsFor("1.2.0", installer), installer, stranger, false},
		"old release, new name": {"v1.2.0", sumsFor("1.0.0", installer), installer, priv, false},
		"same version":          {"v1.1.0", sumsFor("1.1.0", installer), installer, priv, false},
		"older version":         {"v1.0.9", sumsFor("1.0.9", installer), installer, priv, false},
	} {
		t.Run(name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/latest":
					w.Write([]byte(`{"tag_name":"` + c.tag + `"}`))
				case strings.HasSuffix(r.URL.Path, "/SHA256SUMS"):
					w.Write([]byte(c.sums))
				case strings.HasSuffix(r.URL.Path, ".sig"):
					w.Write([]byte(base64.StdEncoding.EncodeToString(ed25519.Sign(c.key, []byte(c.sums)))))
				default:
					w.Write(c.file)
				}
			}))
			defer s.Close()
			u := New("1.1.0", t.TempDir())
			u.API, u.Files, u.Key = s.URL+"/latest", s.URL+"/", base64.StdEncoding.EncodeToString(pub)
			if err := u.Check(t.Context()); err != nil {
				t.Fatal(err)
			}
			path, err := u.Fetch(t.Context())
			if (err == nil) != c.ok {
				t.Fatalf("fetch: %v", err)
			}
			if c.ok {
				if b, _ := os.ReadFile(path); string(b) != string(installer) {
					t.Fatalf("got %q", b)
				}
			}
		})
	}
}

func TestCheckTellsNothingPublishedFromAProblem(t *testing.T) {
	for name, c := range map[string]struct {
		status       int
		ok, answered bool
	}{
		"nothing published": {http.StatusNotFound, true, false},
		"too many requests": {http.StatusForbidden, false, true},
		"server is broken":  {http.StatusBadGateway, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(c.status) }))
			defer s.Close()
			u := New("1.1.0", t.TempDir())
			u.API, u.newest = s.URL, "1.2.0"
			err := u.Check(t.Context())
			if (err == nil) != c.ok || Answered(err) != c.answered {
				t.Fatalf("check: %v", err)
			}
			if c.ok && u.Newest() != "" {
				t.Fatal("a release that is gone is still offered")
			}
		})
	}
	t.Run("no internet", func(t *testing.T) {
		s := httptest.NewServer(nil)
		s.Close()
		u := New("1.1.0", t.TempDir())
		u.API = s.URL
		if err := u.Check(t.Context()); err == nil || Answered(err) {
			t.Fatalf("check: %v", err)
		}
	})
}
