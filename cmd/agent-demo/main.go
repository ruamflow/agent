// Command agent-demo runs the agent with made-up devices, for building a web app
// without a printer or card reader. It keeps its files in one folder:
//
//	go run ./cmd/agent-demo tmp/demo
//
// Put a card in with "touch tmp/demo/card" and take it out by removing the file.
// Write 13 digits into the file for another person's card.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ruamflow/agent/internal/app"
	"github.com/ruamflow/agent/internal/card"
	"github.com/ruamflow/agent/internal/demo"
	"github.com/ruamflow/agent/internal/printer"
	"github.com/ruamflow/agent/internal/scan"
)

func main() {
	home := "tmp/demo"
	if len(os.Args) > 1 {
		home = os.Args[1]
	}
	if err := run(home); err != nil {
		fmt.Fprintln(os.Stderr, "agent-demo:", err)
		os.Exit(1)
	}
}

func run(home string) error {
	if err := os.MkdirAll(filepath.Join(home, "log"), 0o700); err != nil {
		return err
	}
	os.Setenv("RUAMFLOW_AGENT_HOME", home)
	slot := filepath.Join(home, "card")
	reader := &demo.CardReader{
		Present: func() bool { _, err := os.Stat(slot); return err == nil },
		CID: func() string {
			if b, err := os.ReadFile(slot); err == nil && len(b) >= 13 {
				return string(b[:13])
			}
			return "0000000000001"
		},
	}
	// Orders are JSON lines, such as {"do":"open","page":"sites"}. Ctrl-D ends it.
	return app.Serve("0.0.0-demo", home, filepath.Join(home, "log"), false, app.Devices{
		Printers: &demo.Printer{Before: func(context.Context, printer.Doc) error {
			time.Sleep(time.Second) // long enough to see it print
			return nil
		}},
		Cards: card.NewWith(reader.Open),
		Scans: scan.New(demo.Scanner{}),
	}, os.Stdin, os.Stdout)
}
