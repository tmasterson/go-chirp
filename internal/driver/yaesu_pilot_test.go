package driver

import (
	"context"
	"os"
	"testing"
)

func TestRemainingPilotImagesPreserveBytesAndExposeBoundaries(t *testing.T) {
	tests := []struct {
		id       string
		path     string
		settings int
	}{
		{ftm300ID, "../../tests/images/Yaesu_FTM-300DR.img", 1},
		{ftm350ID, "../../tests/images/Yaesu_FTM-350.img", 2},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			data, err := os.ReadFile(test.path)
			if err != nil {
				t.Fatal(err)
			}
			implementation := NewBuiltinRegistry().drivers[test.id]
			image, err := implementation.ImageCodec.Decode(context.Background(), data)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := implementation.ImageCodec.Encode(context.Background(), image)
			if err != nil {
				t.Fatal(err)
			}
			if string(encoded) != string(data) {
				t.Fatal("image bytes changed")
			}
			settings, err := implementation.Adapter.DecodeSettings(image)
			if err != nil {
				t.Fatal(err)
			}
			if len(settings) != test.settings {
				t.Fatalf("settings = %d, want %d", len(settings), test.settings)
			}
		})
	}
}
