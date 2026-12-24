package compat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type coverageRow struct {
	DriverID string `json:"driver_id"`
	Fixture  string `json:"fixture"`
}

func TestM2CoverageMatrixIsComplete(t *testing.T) {
	path := filepath.Join("..", "..", "go-migration", "M2_COVERAGE_MATRIX.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []coverageRow
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 {
		t.Fatalf("coverage rows = %d, want 4", len(rows))
	}
	for _, row := range rows {
		if row.DriverID == "" || row.Fixture == "" {
			t.Fatalf("incomplete coverage row: %#v", row)
		}
		if _, err := os.Stat(filepath.Join("..", "..", row.Fixture)); err != nil {
			t.Fatalf("%s fixture: %v", row.DriverID, err)
		}
	}
}
