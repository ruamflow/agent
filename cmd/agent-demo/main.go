// Command agent-demo runs the agent with made-up devices, for building a web app
// without a printer or card reader:
//
//	go run ./cmd/agent-demo tmp/demo
//
// It opens the example pages, which have buttons for putting a card in and show
// what came out of the printer. It has no tray icon. Its files stay in one folder,
// and a file named "card" there is the card, with the 13 digits in it.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ruamflow/agent/internal/app"
	"github.com/ruamflow/agent/internal/card"
	"github.com/ruamflow/agent/internal/demo"
	"github.com/ruamflow/agent/internal/desktop"
	"github.com/ruamflow/agent/internal/printer"
	"github.com/ruamflow/agent/internal/scan"
)

func main() {
	port := flag.Int("port", 8080, "port of the example pages")
	quiet := flag.Bool("no-open", false, "do not open a browser")
	flag.Parse()
	home := "tmp/demo"
	if flag.NArg() > 0 {
		home = flag.Arg(0)
	}
	if err := run(home, *port, !*quiet); err != nil {
		fmt.Fprintln(os.Stderr, "agent-demo:", err)
		os.Exit(1)
	}
}

func run(home string, port int, open bool) error {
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
			return demo.First
		},
	}
	printers := &demo.Printer{Before: func(context.Context, printer.Doc) error {
		time.Sleep(time.Second) // long enough to see it print
		return nil
	}}
	s := newSite(slot, printers)
	url, err := s.listen(port)
	if err != nil {
		return err
	}
	fmt.Printf("\n  Example pages: %s\n  Press Ctrl-C to stop.\n\n", url)
	if open {
		if err := desktop.OpenURL(url); err != nil {
			fmt.Fprintln(os.Stderr, "open the address above yourself:", err)
		}
	}
	return app.Serve("0.0.0-demo", home, filepath.Join(home, "log"), false, app.Devices{
		Printers: printers,
		Cards:    card.NewWith(reader.Open),
		Scans:    scan.New(demo.Scanner{}),
	}, s.orders, s)
}
