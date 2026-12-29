// Package update finds a newer release and, when the user asks, installs it.
package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// PublicKey verifies releases. It is set at build time, as base64. Without it
// the agent only links to the release page and installs nothing itself.
var PublicKey = ""

const (
	api      = "https://api.github.com/repos/ruamflow/agent/releases/latest"
	download = "https://github.com/ruamflow/agent/releases/download/"
	Page     = "https://github.com/ruamflow/agent/releases/latest"
)

// Service remembers the last answer.
type Service struct {
	Current string
	Dir     string
	HTTP    *http.Client
	API     string
	Files   string
	Key     string

	mu     sync.Mutex
	newest string
}

func New(current, dir string) *Service {
	return &Service{Current: current, Dir: dir, HTTP: &http.Client{Timeout: 5 * time.Minute}, API: api, Files: download, Key: PublicKey}
}

// Newest returns a version newer than this one, or "".
func (s *Service) Newest() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.newest
}

// CanInstall reports whether this build can verify a download.
func (s *Service) CanInstall() bool { return s.Key != "" }

// statusError is an answer from the server that is not the file asked for.
type statusError int

func (e statusError) Error() string { return fmt.Sprintf("update: status %d", int(e)) }

// Answered reports whether err came from a server that was reached, so the
// internet connection is not the problem.
func Answered(err error) bool {
	var status statusError
	return errors.As(err, &status)
}

// Check asks GitHub for the latest release. It sends nothing about the user.
// Nothing published yet (404) means there is nothing newer, not a failure.
func (s *Service) Check(ctx context.Context) error {
	raw, err := s.get(ctx, s.API, 1<<20)
	if errors.Is(err, statusError(http.StatusNotFound)) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.newest = ""
		return nil
	}
	if err != nil {
		return err
	}
	var out struct {
		Tag string `json:"tag_name"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return err
	}
	v := strings.TrimPrefix(out.Tag, "v")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.newest = ""
	if newer(v, s.Current) {
		s.newest = v
	}
	return nil
}

// newer compares plain x.y.z versions. Anything else is never newer.
func newer(a, b string) bool {
	x, ok := parse(a)
	y, ok2 := parse(b)
	if !ok || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

func parse(v string) (n [3]int, ok bool) {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return n, false
	}
	for i, p := range parts {
		var err error
		if n[i], err = strconv.Atoi(p); err != nil || n[i] < 0 {
			return n, false
		}
	}
	return n, true
}

// Installer is the file name of a release for this system.
func Installer(version string) string {
	switch runtime.GOOS {
	case "windows":
		return "ruamflow-agent-setup-" + version + ".exe"
	case "darwin":
		return "ruamflow-agent-" + version + ".pkg"
	}
	return "ruamflow-agent_" + version + "_" + runtime.GOARCH + ".deb"
}

// Fetch downloads the installer and returns its path once the signature and the
// checksum match. The version is part of the signed file name, so an old signed
// release cannot pass as a new one.
func (s *Service) Fetch(ctx context.Context) (string, error) {
	version := s.Newest()
	key, err := base64.StdEncoding.DecodeString(s.Key)
	if version == "" || err != nil || len(key) != ed25519.PublicKeySize {
		return "", errors.New("update: nothing to install or no key")
	}
	base := s.Files + "v" + version + "/"
	sums, err := s.get(ctx, base+"SHA256SUMS", 1<<20)
	if err != nil {
		return "", err
	}
	sig, err := s.get(ctx, base+"SHA256SUMS.sig", 1<<10)
	if err != nil {
		return "", err
	}
	sig, err = base64.StdEncoding.DecodeString(string(bytes.TrimSpace(sig)))
	if err != nil || !ed25519.Verify(key, sums, sig) {
		return "", errors.New("update: the signature does not match")
	}
	name := Installer(version)
	want := ""
	for line := range strings.Lines(string(sums)) {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = f[0]
		}
	}
	if want == "" {
		return "", fmt.Errorf("update: %s is not in the release", name)
	}
	file, err := s.get(ctx, base+name, 200<<20)
	if err != nil {
		return "", err
	}
	if sum := sha256.Sum256(file); hex.EncodeToString(sum[:]) != want {
		return "", errors.New("update: the checksum does not match")
	}
	dir := filepath.Join(s.Dir, "update")
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	return path, os.WriteFile(path, file, 0o700)
}

func (s *Service) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ruamflow-agent")
	res, err := s.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, statusError(res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = errors.New("update: the file is too large")
	}
	return b, err
}
