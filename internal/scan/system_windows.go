package scan

import (
	"bufio"
	"context"
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ruamflow/agent/internal/desktop"
	"github.com/ruamflow/agent/internal/fault"
)

//go:embed wia.ps1
var script []byte

// wia uses Windows Image Acquisition, which only offers a COM interface. A
// separate process also keeps a scanner driver that crashes away from the agent.
type wia struct{}

// System returns the backend for this operating system.
func System() Backend { return wia{} }

func command(ctx context.Context, dir string, args ...string) (*exec.Cmd, error) {
	file := filepath.Join(dir, "wia.ps1")
	if err := os.WriteFile(file, script, 0o600); err != nil {
		return nil, err
	}
	shell := filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)
	cmd := exec.CommandContext(ctx, shell, append([]string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", file}, args...)...)
	desktop.Hide(cmd)
	return cmd, nil
}

func (wia) List(ctx context.Context) ([]Device, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp("", "ruamflow-scan-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	cmd, err := command(ctx, dir)
	if err != nil {
		return nil, err
	}
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var list []Device
	for line := range strings.Lines(string(out)) {
		f := strings.SplitN(strings.TrimRight(line, "\r\n"), "\t", 3)
		if len(f) != 3 {
			continue
		}
		can, _ := strconv.Atoi(f[1])
		list = append(list, Device{ID: f[0], Name: f[2], Feeder: can&1 != 0, Duplex: can&4 != 0})
	}
	return list, nil
}

func (wia) Scan(ctx context.Context, device string, o Options, page func([]byte)) error {
	dir, err := os.MkdirTemp("", "ruamflow-scan-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	args := []string{"-Device", device, "-Dpi", strconv.Itoa(o.DPI), "-Mode", o.Mode, "-Dir", dir}
	if o.Duplex {
		args = append(args, "-Duplex")
	}
	cmd, err := command(ctx, dir, args...)
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	lines := bufio.NewScanner(out)
	for lines.Scan() {
		if err := collect(strings.TrimSpace(lines.Text()), page); err != nil {
			return err
		}
	}
	err = cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if exit.ExitCode() == 3 {
			return fault.ScannerMissing
		}
		return fault.ScanFailed
	}
	return err
}
