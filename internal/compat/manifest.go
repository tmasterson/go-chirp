package compat

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Fixture struct {
	DriverID        string   `json:"driver_id"`
	Path            string   `json:"path"`
	SourceFormat    string   `json:"source_format"`
	ExpectedFields  []string `json:"expected_fields"`
	RoundTripPolicy string   `json:"round_trip_policy"`
}

func LoadManifest(path string) ([]Fixture, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fixtures []Fixture
	if err := json.Unmarshal(data, &fixtures); err != nil {
		return nil, err
	}
	base := filepath.Dir(path)
	for _, fixture := range fixtures {
		if fixture.DriverID == "" || fixture.Path == "" ||
			fixture.SourceFormat == "" || fixture.RoundTripPolicy == "" {
			return nil, fmt.Errorf("fixture %q is incomplete", fixture.DriverID)
		}
		if _, err := os.Stat(filepath.Join(base, "..", fixture.Path)); err != nil {
			return nil, fmt.Errorf("fixture %s: %w", fixture.Path, err)
		}
	}
	return fixtures, nil
}
