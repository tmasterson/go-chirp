// Command chirp launches the GTK4 client.
package main

import (
	"flag"
	"os"

	"github.com/tmasterson/go-chirp/internal/app"
	"github.com/tmasterson/go-chirp/internal/driver"
	"github.com/tmasterson/go-chirp/internal/ui"
)

func main() {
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
