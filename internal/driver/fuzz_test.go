package driver

import "testing"

func FuzzCSVParser(f *testing.F) {
	f.Add([]byte("Location,Name,Frequency,Mode\n1,Test,146.520000,FM\n"))
	f.Add([]byte("Location,Frequency,Mode\n0,,0,NFM\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = parseCSV(data)
	})
}
