package api

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"slices"
	"sync"
	"time"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
)

const (
	codeLife  = 2 * time.Minute
	codeTries = 5
)

// Pairing holds the one code that can be valid at a time.
type Pairing struct {
	mu      sync.Mutex
	store   *config.Store
	code    string
	expires time.Time
	wrong   int
	allow   config.Allow
	paired  string // the site that used the latest code
	now     func() time.Time
}

func NewPairing(store *config.Store) *Pairing { return &Pairing{store: store, now: time.Now} }

// Start makes a new code. The site that uses it may use the given devices.
func (p *Pairing) Start(allow config.Allow) (code string, expires time.Time, err error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", time.Time{}, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.code, p.expires = fmt.Sprintf("%06d", n), p.now().Add(codeLife)
	p.wrong, p.allow, p.paired = 0, allow, ""
	return p.code, p.expires, nil
}

// Stop drops the code.
func (p *Pairing) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.code, p.paired = "", ""
}

// PairingState is what the settings page shows while it waits.
type PairingState struct {
	Code    string    `json:"code"`
	Expires time.Time `json:"expires"`
	Paired  string    `json:"paired"`
	TooMany bool      `json:"tooMany"`
}

func (p *Pairing) State() PairingState {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.code != "" && !p.now().Before(p.expires) {
		p.code = ""
	}
	return PairingState{Code: p.code, Expires: p.expires, Paired: p.paired, TooMany: p.wrong >= codeTries}
}

// Use trades the code for a token that only works from this origin.
func (p *Pairing) Use(origin, name, code string) (token string, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.wrong >= codeTries {
		return "", fault.TooMany
	}
	if p.code == "" || !p.now().Before(p.expires) {
		return "", fault.BadCode
	}
	if subtle.ConstantTimeCompare([]byte(code), []byte(p.code)) != 1 {
		if p.wrong++; p.wrong >= codeTries {
			p.code = ""
			return "", fault.TooMany
		}
		return "", fault.BadCode
	}
	token = rand.Text() + rand.Text()
	err = p.store.Update(func(c *config.Config) error {
		site := config.Site{Origin: origin, Name: name, TokenHash: hash(token), PairedAt: p.now(), LastUsed: p.now(), Allow: p.allow}
		if old := c.Site(origin); old != nil {
			site.Purposes = old.Purposes // pairing again keeps the chosen printers
			*old = site
			return nil
		}
		c.Sites = append(c.Sites, site)
		return nil
	})
	if err != nil {
		return "", err
	}
	p.code, p.paired = "", origin
	slog.Info("paired", "site", origin)
	return token, nil
}

// Unpair forgets a site.
func Unpair(store *config.Store, origin string) error {
	slog.Info("unpaired", "site", origin)
	return store.Update(func(c *config.Config) error {
		c.Sites = slices.DeleteFunc(c.Sites, func(s config.Site) bool { return s.Origin == origin })
		return nil
	})
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token)) // the token is random, so it needs no slow hash
	return hex.EncodeToString(sum[:])
}

func (s *Server) site(origin, token string) *config.Site {
	c := s.Store.Get()
	site := c.Site(origin)
	if site == nil || token == "" || subtle.ConstantTimeCompare([]byte(site.TokenHash), []byte(hash(token))) != 1 {
		return nil
	}
	if time.Since(site.LastUsed) > time.Hour {
		_ = s.Store.Update(func(c *config.Config) error { // only shown to the user, so a failed save does no harm
			if live := c.Site(origin); live != nil {
				live.LastUsed = time.Now()
			}
			return nil
		})
	}
	return site
}
