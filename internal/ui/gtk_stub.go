//go:build !gtk

package ui

import "fmt"

// Shell is a buildable placeholder when GTK4 introspection development
// packages are not installed. Build with -tags gtk for the native client.
type Shell struct {
	Path string
}

func NewShell(_ any, path string) *Shell {
	return &Shell{Path: path}
}

func (s *Shell) Run() int {
	fmt.Println("GTK4 client unavailable: build with -tags gtk and install GTK4 development packages")
	return 1
}
