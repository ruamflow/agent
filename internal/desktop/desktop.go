// Package desktop holds what differs between Windows, macOS and Linux outside
// of the devices themselves.
package desktop

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ruamflow/agent/internal/config"
)

// DataDir returns the folder for settings, queue and logs, and creates it.
// RUAMFLOW_AGENT_HOME moves it, for tests.
func DataDir() (string, error) {
	dir := os.Getenv("RUAMFLOW_AGENT_HOME")
	if dir == "" {
		var err error
		if dir, err = dataDir(); err != nil {
			return "", err
		}
	}
	return dir, os.MkdirAll(dir, 0o700)
}

// Language returns "th" or "en" from the system language.
func Language() string {
	if strings.HasPrefix(strings.ToLower(systemLanguage()), "th") {
		return "th"
	}
	return "en"
}

// Installed reports whether this program runs from where an installer put it. A
// build from source must not register itself to start at login.
func Installed() (exe string, ok bool) {
	if os.Getenv("RUAMFLOW_AGENT_HOME") != "" {
		return "", false
	}
	exe, err := os.Executable()
	if err != nil {
		return "", false
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return exe, installedAt(exe)
}

// Vault seals data with a key that belongs to this user.
type Vault struct{ aead cipher.AEAD }

// OpenVault loads the key, or makes one. Windows wraps the key with the user's
// login (DPAPI). Elsewhere it is a file only this user can read.
func OpenVault(dir string) (*Vault, error) {
	path := filepath.Join(dir, "queue.key")
	key, err := os.ReadFile(path)
	if err == nil {
		key, err = unprotect(key)
	}
	if err != nil || len(key) != 32 {
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			_ = os.Remove(path) // unreadable, for example after a password reset
		}
		key = make([]byte, 32)
		rand.Read(key)
		wrapped, err := protect(key)
		if err != nil {
			return nil, err
		}
		if err := config.WriteFile(path, wrapped); err != nil {
			return nil, err
		}
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Vault{aead}, nil
}

func (v *Vault) Seal(b []byte) ([]byte, error) { return v.aead.Seal(nil, nil, b, nil), nil }
func (v *Vault) Open(b []byte) ([]byte, error) { return v.aead.Open(nil, nil, b, nil) }

// QuitChoice is the answer when jobs are still on their way.
type QuitChoice int

const (
	QuitCancel QuitChoice = iota
	QuitWait
	QuitNow
)
