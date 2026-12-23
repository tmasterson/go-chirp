// Command chirp-compare compares JSON snapshots emitted by Python and Go.
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"github.com/tmasterson/go-chirp/internal/compat"
)

type inputSnapshot struct {
	Raw    string            `json:"raw_hex"`
	Fields map[string]string `json:"fields"`
}

func readSnapshot(path string) (compat.Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return compat.Snapshot{}, err
	}
	var input inputSnapshot
	if err := json.Unmarshal(data, &input); err != nil {
		return compat.Snapshot{}, err
	}
	raw, err := hex.DecodeString(input.Raw)
	if err != nil {
		return compat.Snapshot{}, fmt.Errorf("%s raw_hex: %w", path, err)
	}
	return compat.Snapshot{Raw: raw, Fields: input.Fields}, nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: chirp-compare GO.json PYTHON.json")
		os.Exit(2)
	}
	goSnapshot, err := readSnapshot(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	pythonSnapshot, err := readSnapshot(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	report := compat.Compare(goSnapshot, pythonSnapshot)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := report.Error(); err != nil {
		os.Exit(1)
	}
}
