// Package config stores the user's settings.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ruamflow/agent/internal/fault"
)

// Size is a paper size in millimetres. Roll marks continuous paper, where the
// driver may offer a longer page than the document.
type Size struct {
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	Roll bool    `json:"roll,omitempty"`
}

// Purpose is a kind of document a site prints.
type Purpose struct {
	ID      string     `json:"id"`
	Name    fault.Text `json:"name"`
	Size    *Size      `json:"size,omitempty"`
	Printer string     `json:"printer,omitempty"`
}

// Allow says which devices a site may use.
type Allow struct {
	Print  bool `json:"print"`
	Drawer bool `json:"drawer"`
	Card   bool `json:"card"`
	Scan   bool `json:"scan"`
}

// Site is a paired web app. Only the hash of its token is kept.
type Site struct {
	Origin    string    `json:"origin"`
	Name      string    `json:"name"`
	TokenHash string    `json:"tokenHash"`
	PairedAt  time.Time `json:"pairedAt"`
	LastUsed  time.Time `json:"lastUsed"`
	Allow     Allow     `json:"allow"`
	Purposes  []Purpose `json:"purposes"`
}

// Offset moves the printed image, in millimetres.
type Offset struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Drawer is the cash drawer behind a receipt printer. Pin is 2 or 5.
type Drawer struct {
	Printer string `json:"printer"`
	Pin     int    `json:"pin"`
}

// Config is everything the user can set.
type Config struct {
	Language     string            `json:"language"` // "", "th" or "en"
	Autostart    bool              `json:"autostart"`
	CheckUpdates bool              `json:"checkUpdates"`
	Offsets      map[string]Offset `json:"offsets"`
	Drawer       Drawer            `json:"drawer"`
	CardFields   []string          `json:"cardFields"`
	Sites        []Site            `json:"sites"`
}

// CardFields lists every field a card read can return.
var CardFields = []string{"cid", "nameTh", "nameEn", "birthDate", "sex", "address", "issueDate", "expireDate", "photo"}

func defaults() Config {
	return Config{
		Autostart: true, CheckUpdates: true,
		Offsets:    map[string]Offset{},
		Drawer:     Drawer{Pin: 2},
		CardFields: CardFields[:len(CardFields)-1], // the photo is off until the user turns it on
		Sites:      []Site{},
	}
}

// Store reads and writes the config file.
type Store struct {
	mu   sync.RWMutex
	path string
	cfg  Config
}

// Open loads the file. A damaged file is set aside and replaced by defaults.
func Open(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "config.json"), cfg: defaults()}
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &s.cfg); err != nil {
		s.cfg = defaults()
		aside := filepath.Join(dir, fmt.Sprintf("config.broken-%d.json", time.Now().Unix()))
		return s, os.Rename(s.path, aside)
	}
	if s.cfg.Offsets == nil {
		s.cfg.Offsets = map[string]Offset{}
	}
	return s, nil
}

// Get returns a copy the caller may keep.
func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return clone(s.cfg)
}

// Update changes the config and saves it. Nothing changes if fn or the save fails.
func (s *Store) Update(fn func(*Config) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := clone(s.cfg)
	if err := fn(&next); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := WriteFile(s.path, raw); err != nil {
		return err
	}
	s.cfg = next
	return nil
}

func clone(c Config) Config {
	raw, err := json.Marshal(c)
	if err != nil {
		panic(err) // plain data always encodes
	}
	var out Config
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(err)
	}
	return out
}

// Site returns the paired site for an origin.
func (c *Config) Site(origin string) *Site {
	for i := range c.Sites {
		if c.Sites[i].Origin == origin {
			return &c.Sites[i]
		}
	}
	return nil
}

// Purpose returns a purpose of the site.
func (s *Site) Purpose(id string) *Purpose {
	for i := range s.Purposes {
		if s.Purposes[i].ID == id {
			return &s.Purposes[i]
		}
	}
	return nil
}

// WriteFile replaces a file in one step, readable by this user only.
func WriteFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
