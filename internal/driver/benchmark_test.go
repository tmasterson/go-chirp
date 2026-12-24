package driver

import (
	"os"
	"testing"
)

func BenchmarkCSVDecode(b *testing.B) {
	data, err := os.ReadFile("../../tests/images/Generic_CSV.csv")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportMetric(float64(len(data)), "bytes/input")
	b.ResetTimer()
	for range b.N {
		if _, err := parseCSV(data); err != nil {
			b.Fatal(err)
		}
	}
}
