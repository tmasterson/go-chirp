// Command chirp launches the GTK4 client.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tmasterson/go-chirp/internal/app"
	"github.com/tmasterson/go-chirp/internal/diagnostics"
	"github.com/tmasterson/go-chirp/internal/driver"
	"github.com/tmasterson/go-chirp/internal/ui"
)

func main() {
	defer func() {
		if recovered := recover(); recovered != nil {
			path, err := diagnostics.WritePanicReport("chirp", recovered)
			if err != nil {
				fmt.Fprintf(os.Stderr, "CHIRP crashed: %v (report unavailable: %v)\n",
					recovered, err)
			} else {
				fmt.Fprintf(os.Stderr, "CHIRP crashed; report written to %s\n", path)
			}
			os.Exit(1)
		}
	}()
	flags := flag.NewFlagSet("chirp", flag.ExitOnError)
	flags.Parse(os.Args[1:])
	var path string
	if flags.NArg() == 1 {
		path = flags.Arg(0)
	}
	service := &app.Service{Registry: driver.NewBuiltinRegistry()}
	shell := ui.NewShell(service, path)
	os.Exit(shell.Run())
}
