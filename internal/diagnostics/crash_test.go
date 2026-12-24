package diagnostics

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWritePanicReport(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	path, err := WritePanicReport("test-client", "boom")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "panic: boom") ||
		filepath.Dir(path) != filepath.Join(state, "chirp", "crashes") {
		t.Fatalf("unexpected report %q: %s", path, data)
	}
}
