// Command sign makes the key for releases and signs SHA256SUMS. Only the owner of
// the project runs it, on their own computer. The key never goes to CI.
//
//	go run ./tools/sign keygen ~/ruamflow-release.key
//	go run ./tools/sign sums ~/ruamflow-release.key dist/*
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var err error
	switch {
	case len(os.Args) == 3 && os.Args[1] == "keygen":
		err = keygen(os.Args[2])
	case len(os.Args) > 3 && os.Args[1] == "sums":
		err = sums(os.Args[2], os.Args[3:])
	default:
		err = errors.New("use: keygen <key file>, or sums <key file> <installers>")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sign:", err)
		os.Exit(1)
	}
}

func keygen(path string) error {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) // never replaces a key
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(base64.StdEncoding.EncodeToString(priv.Seed())); err != nil {
		return err
	}
	fmt.Println("public key, for the UPDATE_PUBLIC_KEY variable of the repository:")
	fmt.Println(base64.StdEncoding.EncodeToString(pub))
	return nil
}

func sums(key string, files []string) error {
	raw, err := os.ReadFile(key)
	if err != nil {
		return err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return errors.New("not a key made by keygen")
	}
	var b strings.Builder
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(sum[:]), filepath.Base(f))
	}
	dir := filepath.Dir(files[0])
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(b.String()), 0o644); err != nil {
		return err
	}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(ed25519.NewKeyFromSeed(seed), []byte(b.String())))
	return os.WriteFile(filepath.Join(dir, "SHA256SUMS.sig"), []byte(sig), 0o644)
}
