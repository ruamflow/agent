package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDamagedFileIsSetAside(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"sites": [`), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir)
	if err != nil || !s.Get().Autostart {
		t.Fatalf("must start with defaults: %v", err)
	}
	if kept, _ := filepath.Glob(filepath.Join(dir, "config.broken-*.json")); len(kept) != 1 {
		t.Fatalf("the damaged file must be kept: %v", kept)
	}
}

func TestFailedUpdateChangesNothing(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	if err := s.Update(func(c *Config) error { c.Language = "en"; return errors.New("no") }); err == nil || s.Get().Language != "" {
		t.Fatal("changed")
	}
	if err := s.Update(func(c *Config) error { c.Offsets["P"] = Offset{X: 1.5}; return nil }); err != nil {
		t.Fatal(err)
	}
	c := s.Get()
	c.Offsets["P"] = Offset{} // a copy, so the store keeps its own
	again, err := Open(dir)
	if err != nil || s.Get().Offsets["P"].X != 1.5 || again.Get().Offsets["P"].X != 1.5 {
		t.Fatalf("%v %v %v", err, s.Get().Offsets, again.Get().Offsets)
	}
}
