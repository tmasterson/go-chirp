package compat

import (
	"path/filepath"
	"testing"
)

func TestPilotFixtureManifest(t *testing.T) {
	path := filepath.Join("..", "..", "go-migration", "fixture-manifest.json")
	fixtures, err := LoadManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(fixtures) != 4 {
		t.Fatalf("fixture count = %d, want 4", len(fixtures))
	}
}
