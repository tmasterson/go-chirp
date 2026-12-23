// Package compat compares Python and Go driver snapshots during migration.
package compat

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"sort"
)

type Snapshot struct {
	Raw    []byte
	Fields map[string]string
}

type FieldDifference struct {
	Field  string `json:"field"`
	Go     string `json:"go"`
	Python string `json:"python"`
}

type ByteDifference struct {
	Start  int    `json:"start"`
	End    int    `json:"end"`
	Go     string `json:"go"`
	Python string `json:"python"`
}

type Report struct {
	Equal      bool              `json:"equal"`
	FieldDiffs []FieldDifference `json:"field_differences,omitempty"`
	ByteDiffs  []ByteDifference  `json:"byte_differences,omitempty"`
}

func Compare(goSnapshot, pythonSnapshot Snapshot) Report {
	report := Report{}
	keys := make(map[string]struct{}, len(goSnapshot.Fields)+len(pythonSnapshot.Fields))
	for key := range goSnapshot.Fields {
		keys[key] = struct{}{}
	}
	for key := range pythonSnapshot.Fields {
		keys[key] = struct{}{}
	}
	sortedKeys := make([]string, 0, len(keys))
	for key := range keys {
		sortedKeys = append(sortedKeys, key)
	}
	sort.Strings(sortedKeys)
	for _, key := range sortedKeys {
		goValue, pythonValue := goSnapshot.Fields[key], pythonSnapshot.Fields[key]
		if goValue != pythonValue {
			report.FieldDiffs = append(report.FieldDiffs, FieldDifference{
				Field: key, Go: goValue, Python: pythonValue})
		}
	}

	maxLen := len(goSnapshot.Raw)
	if len(pythonSnapshot.Raw) > maxLen {
		maxLen = len(pythonSnapshot.Raw)
	}
	for index := 0; index < maxLen; {
		var goByte, pythonByte byte
		if index < len(goSnapshot.Raw) {
			goByte = goSnapshot.Raw[index]
		}
		if index < len(pythonSnapshot.Raw) {
			pythonByte = pythonSnapshot.Raw[index]
		}
		if index < len(goSnapshot.Raw) && index < len(pythonSnapshot.Raw) &&
			goByte == pythonByte {
			index++
			continue
		}
		start := index
		for index < maxLen {
			if index < len(goSnapshot.Raw) && index < len(pythonSnapshot.Raw) &&
				goSnapshot.Raw[index] == pythonSnapshot.Raw[index] {
				break
			}
			index++
		}
		report.ByteDiffs = append(report.ByteDiffs, ByteDifference{
			Start: start, End: index,
			Go:     hex.EncodeToString(byteRange(goSnapshot.Raw, start, index)),
			Python: hex.EncodeToString(byteRange(pythonSnapshot.Raw, start, index)),
		})
	}
	report.Equal = len(report.FieldDiffs) == 0 && len(report.ByteDiffs) == 0
	return report
}

func (r Report) Error() error {
	if r.Equal {
		return nil
	}
	return fmt.Errorf("compatibility mismatch: %d field differences, %d byte ranges",
		len(r.FieldDiffs), len(r.ByteDiffs))
}

func byteRange(data []byte, start, end int) []byte {
	if start >= len(data) {
		return nil
	}
	if end > len(data) {
		end = len(data)
	}
	return data[start:end]
}

func EqualBytes(left, right []byte) bool {
	return bytes.Equal(left, right)
}
