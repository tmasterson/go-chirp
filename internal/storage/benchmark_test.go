package storage

import "testing"

func BenchmarkImageDecode(b *testing.B) {
	data, err := EncodeImage(Image{
		DriverID: "Baofeng_UV-6",
		Metadata: make([]byte, 128),
		Payload:  make([]byte, 0x1808),
	})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportMetric(float64(len(data)), "bytes/input")
	b.ResetTimer()
	for range b.N {
		if _, err := DecodeImage(data); err != nil {
			b.Fatal(err)
		}
	}
}
