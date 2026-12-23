// Package memmap provides bounded access to vendor memory-map bytes.
package memmap

import (
	"errors"
	"fmt"
)

var ErrBounds = errors.New("memory-map access is out of bounds")

type Map struct {
	data []byte
}

func New(size int) (*Map, error) {
	if size < 0 {
		return nil, fmt.Errorf("memory-map size cannot be negative")
	}
	return &Map{data: make([]byte, size)}, nil
}

func FromBytes(data []byte) *Map {
	copyData := make([]byte, len(data))
	copy(copyData, data)
	return &Map{data: copyData}
}

func (m *Map) Len() int {
	return len(m.data)
}

func (m *Map) Read(offset, size int) ([]byte, error) {
	if !m.validRange(offset, size) {
		return nil, fmt.Errorf("%w: offset %d size %d length %d",
			ErrBounds, offset, size, len(m.data))
	}
	out := make([]byte, size)
	copy(out, m.data[offset:offset+size])
	return out, nil
}

func (m *Map) Write(offset int, data []byte) error {
	if !m.validRange(offset, len(data)) {
		return fmt.Errorf("%w: offset %d size %d length %d",
			ErrBounds, offset, len(data), len(m.data))
	}
	copy(m.data[offset:], data)
	return nil
}

func (m *Map) Slice(offset, size int) (*Map, error) {
	data, err := m.Read(offset, size)
	if err != nil {
		return nil, err
	}
	return FromBytes(data), nil
}

func (m *Map) Fill(value byte) {
	for index := range m.data {
		m.data[index] = value
	}
}

func (m *Map) Bytes() []byte {
	out := make([]byte, len(m.data))
	copy(out, m.data)
	return out
}

func (m *Map) validRange(offset, size int) bool {
	return offset >= 0 && size >= 0 && offset <= len(m.data) &&
		size <= len(m.data)-offset
}
