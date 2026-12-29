package printer

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/fault"
)

// These need the two printers that .github/workflows/ci.yml adds.
func realSpooler(t *testing.T) *Spooler {
	t.Helper()
	if os.Getenv("RUAMFLOW_TEST_WINDOWS") == "" {
		t.Skip("needs the printers of the CI job")
	}
	return System().(*Spooler)
}

func waitFile(t *testing.T, path string) []byte {
	t.Helper()
	for range 100 {
		if b, err := os.ReadFile(path); err == nil && len(b) > 0 {
			return b
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("%s was not written", path)
	return nil
}

func TestSpoolerPrintsAtRealSize(t *testing.T) {
	s := realSpooler(t)
	list, err := s.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%+v", list)
	size := config.Size{W: 210, H: 297}
	page, err := TestPage(size, 150)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	if err := s.Print(ctx, "CI PDF", Doc{Title: "B-1", Size: size, Pages: [][]byte{page, page}, Copies: 1}); err != nil {
		t.Fatal(err)
	}
	pdf := waitFile(t, `C:\ruamflow\out.pdf`)
	if !bytes.HasPrefix(pdf, []byte("%PDF")) || !bytes.Contains(pdf, []byte("/Count 2")) {
		t.Errorf("not a two-page PDF: %d bytes", len(pdf))
	}
	if !bytes.Contains(pdf, []byte("595")) || !bytes.Contains(pdf, []byte("841")) {
		t.Error("the page is not A4")
	}
}

func TestSpoolerRefusesAnUnknownSize(t *testing.T) {
	s := realSpooler(t)
	size := config.Size{W: 80, H: 50}
	page, err := TestPage(size, 203)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Print(t.Context(), "CI PDF", Doc{Size: size, Pages: [][]byte{page}, Copies: 1}); !errors.Is(err, fault.SizeUnsupported) {
		t.Errorf("a label on a driver without that size: %v", err)
	}
	if err := s.Print(t.Context(), "Nothing", Doc{Size: size, Pages: [][]byte{page}, Copies: 1}); !errors.Is(err, fault.PrinterMissing) {
		t.Errorf("%v", err)
	}
}

func TestSpoolerDrawerPulse(t *testing.T) {
	s := realSpooler(t)
	pulse := []byte{0x1b, 'p', 0, 25, 250}
	if err := s.Raw(t.Context(), "CI Receipt", pulse); err != nil {
		t.Fatal(err)
	}
	if got := waitFile(t, `C:\ruamflow\receipt.bin`); !bytes.Equal(got, pulse) {
		t.Errorf("%q", got)
	}
	ps := func(script string) string {
		out, err := exec.Command("powershell", "-NoProfile", "-Command", script).CombinedOutput()
		if err != nil {
			t.Fatalf("%s", out)
		}
		return string(bytes.TrimSpace(out))
	}
	ps(`(Get-CimInstance Win32_Printer -Filter "Name='CI Receipt'" | Invoke-CimMethod -MethodName Pause).ReturnValue`)
	defer ps(`(Get-CimInstance Win32_Printer -Filter "Name='CI Receipt'" | Invoke-CimMethod -MethodName Resume).ReturnValue`)
	if err := s.Raw(t.Context(), "CI Receipt", pulse); !errors.Is(err, fault.PrinterNotReady) {
		t.Errorf("a paused printer: %v", err)
	}
	if n := ps(`@(Get-PrintJob -PrinterName 'CI Receipt').Count`); n != "0" {
		t.Errorf("%s pulses are left for later", n)
	}
}
