package compat

import "testing"

func TestCompareReportsFieldsAndContiguousByteRanges(t *testing.T) {
	report := Compare(
		Snapshot{Raw: []byte{1, 2, 9, 9, 5},
			Fields: map[string]string{"mode": "FM", "name": "GO"}},
		Snapshot{Raw: []byte{1, 2, 8, 8, 5},
			Fields: map[string]string{"mode": "AM", "name": "GO"}},
	)
	if report.Equal || len(report.FieldDiffs) != 1 || len(report.ByteDiffs) != 1 {
		t.Fatalf("report = %#v", report)
	}
	if report.ByteDiffs[0].Start != 2 || report.ByteDiffs[0].End != 4 ||
		report.ByteDiffs[0].Go != "0909" || report.ByteDiffs[0].Python != "0808" {
		t.Fatalf("byte difference = %#v", report.ByteDiffs[0])
	}
}

func TestCompareEqual(t *testing.T) {
	report := Compare(
		Snapshot{Raw: []byte{1}, Fields: map[string]string{"mode": "FM"}},
		Snapshot{Raw: []byte{1}, Fields: map[string]string{"mode": "FM"}},
	)
	if err := report.Error(); err != nil {
		t.Fatal(err)
	}
}
