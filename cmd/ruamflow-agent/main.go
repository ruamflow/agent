// Command ruamflow-agent lets paired web apps use this computer's printers, cash
// drawer, card reader and scanners.
package main

import (
	"fmt"
	"os"

	"github.com/ruamflow/agent/internal/app"
)

var version = "0.0.0"

func main() {
	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	flag := func(name string) bool {
		for _, a := range os.Args[1:] {
			if a == name {
				return true
			}
		}
		return false
	}
	var err error
	switch command {
	case "", "--quiet":
		err = app.Tray(version, flag("--quiet"))
	case "worker": // started by the tray only
		err = app.Worker(version, flag("--resume"))
	case "quit":
		err = app.Quit()
	case "version":
		fmt.Println(version)
	default:
		err = fmt.Errorf("unknown command %q: use quit or version, or nothing to start", command)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ruamflow-agent:", err)
		os.Exit(1)
	}
}
