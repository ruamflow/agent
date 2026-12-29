// Command licences prints the licence of every module a program contains.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

func main() {
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "licences:", err)
		os.Exit(1)
	}
}

func run(pkg string) error {
	cmd := exec.Command("go", "list", "-deps", "-json=Module", pkg)
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	dirs := map[string]string{}
	for d := json.NewDecoder(out); ; {
		var p struct {
			Module *struct {
				Path, Version, Dir string
				Main               bool
			}
		}
		if err := d.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return err
		}
		if p.Module != nil && !p.Module.Main {
			dirs[p.Module.Path+" "+p.Module.Version] = p.Module.Dir
		}
	}
	if err := cmd.Wait(); err != nil {
		return err
	}
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	dirs["Go standard library"] = string(root[:len(root)-1])
	dirs["IBM Plex Sans Thai fonts"] = "internal/settings/web/ds/fonts"
	dirs["Lucide icons"] = "internal/settings/web/ds/icons"
	names := make([]string, 0, len(dirs))
	for n := range dirs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Printf("%s\n%s\n\n", n, "================================================================")
		found := false
		for _, f := range []string{"LICENSE", "LICENSE.txt", "LICENSE.md", "COPYING", "NOTICE"} {
			if b, err := os.ReadFile(filepath.Join(dirs[n], f)); err == nil {
				fmt.Printf("%s\n\n", b)
				found = true
			}
		}
		if !found {
			return fmt.Errorf("%s has no licence file", n)
		}
	}
	return nil
}
