// Package diagnostics provides user-facing failure reports for client entrypoints.
package diagnostics

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func WritePanicReport(application string, recovered any) (string, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "state")
	}
	directory := filepath.Join(base, "chirp", "crashes")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%s-%s.log", application,
		time.Now().UTC().Format("20060102T150405.000000000Z"))
	path := filepath.Join(directory, name)
	report := fmt.Sprintf("application: %s\ntime: %s\npanic: %v\n\n%s",
		application, time.Now().UTC().Format(time.RFC3339Nano), recovered,
		strings.TrimSpace(string(stack())))
	if err := os.WriteFile(path, []byte(report+"\n"), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func stack() []byte {
	buffer := make([]byte, 64*1024)
	return buffer[:runtime.Stack(buffer, false)]
}
