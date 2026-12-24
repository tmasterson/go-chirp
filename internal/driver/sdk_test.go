package driver

import (
	"context"
	"errors"
	"testing"
)

func TestBuiltinRegistryIsStableAndRanksExactMatches(t *testing.T) {
	registry := NewBuiltinRegistry()
	descriptors := registry.List()
	for i := 1; i < len(descriptors); i++ {
		if descriptors[i-1].ID() > descriptors[i].ID() {
			t.Fatalf("registry order is not stable: %#v", descriptors)
		}
	}
	detection, err := registry.Detect(context.Background(), ProbeInput{
		Name: "tests/images/Baofeng_UV-5R.img",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := detection.Best().DriverID; got != "Baofeng_UV-5R" {
		t.Fatalf("best driver = %q", got)
	}
	if detection.Best().Score != 100 {
		t.Fatalf("exact match score = %d", detection.Best().Score)
	}
}

func TestRegistryReportsAmbiguityAndNoMatch(t *testing.T) {
	registry := NewBuiltinRegistry()
	detection, err := registry.Detect(context.Background(), ProbeInput{Name: "image.img"})
	if !errors.Is(err, ErrAmbiguous) || len(detection.Candidates) != 4 {
		t.Fatalf("detection = %#v, error = %v", detection, err)
	}
	_, err = registry.Detect(context.Background(), ProbeInput{Name: "image.bin"})
	if !errors.Is(err, ErrNoMatch) {
		t.Fatalf("no-match error = %v", err)
	}
}
