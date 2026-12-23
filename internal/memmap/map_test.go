package memmap

import (
	"errors"
	"testing"
)

func TestMapBoundsAndIsolation(t *testing.T) {
	m := FromBytes([]byte{1, 2, 3, 4})
	data, err := m.Read(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	data[0] = 9
	if got := m.Bytes()[1]; got != 2 {
		t.Fatalf("read returned an alias: got %d", got)
	}
	if err := m.Write(3, []byte{5, 6}); !errors.Is(err, ErrBounds) {
		t.Fatalf("write error = %v, want ErrBounds", err)
	}
	if _, err := m.Read(-1, 1); !errors.Is(err, ErrBounds) {
		t.Fatalf("read error = %v, want ErrBounds", err)
	}
}
