// Command chirpc is the Go command-line client.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"

	"github.com/tmasterson/go-chirp/internal/app"
	"github.com/tmasterson/go-chirp/internal/diagnostics"
	"github.com/tmasterson/go-chirp/internal/driver"
	"github.com/tmasterson/go-chirp/internal/radio"
	"github.com/tmasterson/go-chirp/internal/tui"
)

func main() {
	defer func() {
		if recovered := recover(); recovered != nil {
			path, err := diagnostics.WritePanicReport("chirpc", recovered)
			if err != nil {
				fmt.Fprintf(os.Stderr, "CHIRP crashed: %v (report unavailable: %v)\n",
					recovered, err)
			} else {
				fmt.Fprintf(os.Stderr, "CHIRP crashed; report written to %s\n", path)
			}
			os.Exit(1)
		}
	}()
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	service := &app.Service{Registry: driver.NewBuiltinRegistry()}
	if os.Args[1] == "--client=tui" {
		runTUI(service, os.Args[2:])
		return
	}
	switch os.Args[1] {
	case "list":
		list(service)
	case "inspect":
		inspect(service, os.Args[2:])
	case "set-name":
		setName(service, os.Args[2:])
	case "tui":
		runTUI(service, os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}

}

func runTUI(service *app.Service, args []string) {
	flags := flag.NewFlagSet("tui", flag.ExitOnError)
	noColor := flags.Bool("no-color", false, "disable terminal colors")
	flags.Usage = func() { fmt.Fprintln(os.Stderr, "usage: chirpc tui [--no-color] FILE") }
	_ = flags.Parse(args)
	if flags.NArg() != 1 {
		flags.Usage()
		os.Exit(2)
	}
	document, err := service.Open(context.Background(), flags.Arg(0))
	if err != nil {
		fatal(err)
	}
	screen, err := tcell.NewScreen()
	if err != nil {
		fatal(err)
	}
	client := &tui.Client{
		Screen:  screen,
		Model:   tui.NewModel(document.DriverID, document.Memories),
		NoColor: *noColor || os.Getenv("NO_COLOR") != "",
	}
	if err := client.Run(context.Background()); err != nil {
		fatal(err)
	}
}

func list(service *app.Service) {
	for _, descriptor := range service.Registry.List() {
		fmt.Println(descriptor.ID())
	}
}

func inspect(service *app.Service, args []string) {
	flags := flag.NewFlagSet("inspect", flag.ExitOnError)
	flags.Usage = func() { fmt.Fprintln(os.Stderr, "usage: chirpc inspect FILE") }
	_ = flags.Parse(args)
	if flags.NArg() != 1 {
		flags.Usage()
		os.Exit(2)
	}
	document, err := service.Open(context.Background(), flags.Arg(0))
	if err != nil {
		fatal(err)
	}
	fmt.Printf("driver=%s\nmemories=%d\nsettings=%d\n",
		document.DriverID, len(document.Memories), len(document.Settings))
}

func setName(service *app.Service, args []string) {
	flags := flag.NewFlagSet("set-name", flag.ExitOnError)
	number := flags.Int("number", 0, "memory number")
	name := flags.String("name", "", "memory name")
	output := flags.String("out", "", "output path")
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: chirpc set-name --number N --name NAME --out FILE INPUT")
	}
	_ = flags.Parse(args)
	if flags.NArg() != 1 || *name == "" || *output == "" {
		flags.Usage()
		os.Exit(2)
	}
	document, err := service.Open(context.Background(), flags.Arg(0))
	if err != nil {
		fatal(err)
	}
	var edited radio.Memory
	found := false
	for _, memory := range document.Memories {
		if memory.Number == *number {
			edited = memory
			edited.Name = *name
			found = true
			break
		}
	}
	if !found {
		fatal(fmt.Errorf("memory %d not found", *number))
	}
	if err := service.EditMemory(context.Background(), &document, edited); err != nil {
		fatal(err)
	}
	if err := service.Save(context.Background(), &document, *output, true); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: chirpc {list|inspect|set-name|tui} ...")
	fmt.Fprintln(os.Stderr, "       chirpc --client=tui FILE")
}
