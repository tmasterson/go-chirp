package storage

import (
	"bytes"
	"errors"
	"testing"
)

func TestImageEnvelopeRoundTripAndLegacyRead(t *testing.T) {
	input := Image{
		DriverID: "Baofeng_UV-5R",
		Metadata: []byte(`{"source":"fixture"}`),
		Payload:  []byte{1, 2, 3, 4},
	}
	encoded, err := EncodeImage(input)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeImage(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Version != 1 || decoded.Legacy || decoded.DriverID != input.DriverID ||
		!bytes.Equal(decoded.Metadata, input.Metadata) ||
		!bytes.Equal(decoded.Payload, input.Payload) {
		t.Fatalf("decoded = %#v", decoded)
	}

	legacy, err := DecodeImage([]byte{9, 8, 7})
	if err != nil {
		t.Fatal(err)
	}
	if !legacy.Legacy || legacy.Version != 0 || !bytes.Equal(legacy.Payload, []byte{9, 8, 7}) {
		t.Fatalf("legacy = %#v", legacy)
	}
}

func TestImageEnvelopeRejectsCorruptionAndMalformedInput(t *testing.T) {
	encoded, err := EncodeImage(Image{DriverID: "test", Payload: []byte{1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	encoded[len(encoded)-1] ^= 0xff
	if _, err := DecodeImage(encoded); !errors.Is(err, ErrChecksum) {
		t.Fatalf("corruption error = %v, want checksum error", err)
	}
	if _, err := DecodeImage([]byte("CHIRPIMG")); err == nil {
		t.Fatal("expected truncated envelope error")
	}
}
