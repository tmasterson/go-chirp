package codec

import (
	"errors"
	"testing"
)

func TestReaderWriterEndiannessAndBounds(t *testing.T) {
	writer, err := NewWriter(15)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.U16LE(0x1234); err != nil {
		t.Fatal(err)
	}
	if err := writer.U16BE(0x5678); err != nil {
		t.Fatal(err)
	}
	if err := writer.U32LE(0x12345678); err != nil {
		t.Fatal(err)
	}
	if err := writer.U32BE(0x90abcdef); err != nil {
		t.Fatal(err)
	}
	if err := writer.U8(1); err != nil {
		t.Fatal(err)
	}
	if err := writer.Write([]byte{2, 3}); err != nil {
		t.Fatal(err)
	}

	reader := NewReader(writer.Bytes())
	if value, _ := reader.U16LE(); value != 0x1234 {
		t.Fatalf("little-endian value = %#x", value)
	}
	if value, _ := reader.U16BE(); value != 0x5678 {
		t.Fatalf("big-endian value = %#x", value)
	}
	if value, _ := reader.U32LE(); value != 0x12345678 {
		t.Fatalf("little-endian value = %#x", value)
	}
	if value, _ := reader.U32BE(); value != 0x90abcdef {
		t.Fatalf("big-endian value = %#x", value)
	}
	if _, err := reader.Read(2); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.U8(); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.U8(); !errors.Is(err, ErrTruncated) {
		t.Fatalf("read error = %v, want ErrTruncated", err)
	}

	writer, err = NewWriter(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Write([]byte{1, 2}); !errors.Is(err, ErrOverflow) {
		t.Fatalf("write error = %v, want ErrOverflow", err)
	}
}

func TestChecksums(t *testing.T) {
	data := []byte("123456789")
	if got := CRC16CCITT(data); got != 0x29b1 {
		t.Fatalf("CRC16 = %#x, want 0x29b1", got)
	}
	if err := VerifySum8([]byte{1, 2, 3}, 6); err != nil {
		t.Fatal(err)
	}
	if err := VerifySum8([]byte{1, 2, 3}, 7); err == nil {
		t.Fatal("expected checksum mismatch")
	}
}
