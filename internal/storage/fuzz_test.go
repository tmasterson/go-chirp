package storage

import "testing"

func FuzzImageDecoder(f *testing.F) {
	encoded, err := EncodeImage(Image{
		DriverID: "Generic_CSV", Metadata: []byte("fixture"), Payload: []byte("data"),
	})
	if err != nil {
		f.Fatal(err)
	}
	f.Add(encoded)
	f.Add([]byte("legacy image"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeImage(data)
	})
}
