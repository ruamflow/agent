package scan

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ruamflow/agent/internal/fault"
)

// sane uses the scanimage program of SANE, the scanner system of Linux.
type sane struct{}

// System returns the backend for this operating system.
func System() Backend { return sane{} }

func (sane) List(ctx context.Context) ([]Device, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "scanimage", "-f", "%d\t%v %m%n").Output()
	if errors.Is(err, exec.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Device
	for line := range strings.Lines(string(out)) {
		id, name, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			continue
		}
		o := saneOptions(ctx, id)
		_, feeder := match(o["source"], "adf", "feeder")
		_, duplex := match(o["source"], "duplex")
		list = append(list, Device{ID: id, Name: name, Feeder: feeder, Duplex: duplex})
	}
	return list, nil
}

// saneOptions reads the choices of the options that are words, such as
// "--mode Lineart|Gray|Color [Gray]".
func saneOptions(ctx context.Context, device string) map[string][]string {
	out, _ := exec.CommandContext(ctx, "scanimage", "-d", device, "-A").Output()
	found := map[string][]string{}
	for line := range strings.Lines(string(out)) {
		line = strings.TrimSpace(line)
		for _, name := range []string{"mode", "source"} {
			if rest, ok := strings.CutPrefix(line, "--"+name+" "); ok {
				choices, _, _ := strings.Cut(rest, " [")
				found[name] = strings.Split(choices, "|")
			}
		}
	}
	return found
}

func match(choices []string, words ...string) (string, bool) {
	for _, w := range words {
		for _, c := range choices {
			if strings.Contains(strings.ToLower(c), w) {
				return c, true
			}
		}
	}
	return "", false
}

func (sane) Scan(ctx context.Context, device string, o Options, page func([]byte)) error {
	if strings.HasPrefix(device, "-") {
		return fault.ScannerMissing
	}
	dir, err := os.MkdirTemp("", "ruamflow-scan-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	args := []string{"-d", device, "--format=png", "--resolution=" + strconv.Itoa(o.DPI),
		"--batch=" + filepath.Join(dir, "%d.png"), "--batch-print"}
	has := saneOptions(ctx, device)
	words := map[string][]string{"bw": {"lineart", "black", "binary"}, "gray": {"gray", "grey"}, "colour": {"color", "colour"}}[o.Mode]
	if m, ok := match(has["mode"], words...); ok {
		args = append(args, "--mode="+m)
	}
	source, feeder := match(has["source"], "adf", "feeder")
	if o.Duplex {
		if d, ok := match(has["source"], "duplex"); ok {
			source = d
		}
	}
	if feeder {
		args = append(args, "--source="+source)
	} else {
		args = append(args, "--batch-count=1")
	}
	cmd := exec.CommandContext(ctx, "scanimage", args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	lines, pages := bufio.NewScanner(out), 0
	for lines.Scan() {
		if err := collect(lines.Text(), page); err == nil {
			pages++
		}
	}
	err = cmd.Wait()
	var exit *exec.ExitError
	const noMorePaper = 7
	if errors.As(err, &exit) && exit.ExitCode() == noMorePaper && pages > 0 {
		return nil
	}
	return err
}
