// Package codec provides bounded binary readers and writers for radio formats.
package codec

import (
	"encoding/binary"
	"errors"
	"fmt"
)

var (
	ErrTruncated = errors.New("input is truncated")
	ErrOverflow  = errors.New("output buffer is full")
)

type Reader struct {
	data []byte
	pos  int
}

func NewReader(data []byte) *Reader {
	return &Reader{data: data}
}

func (r *Reader) Offset() int    { return r.pos }
func (r *Reader) Remaining() int { return len(r.data) - r.pos }

func (r *Reader) Read(size int) ([]byte, error) {
	if size < 0 || size > r.Remaining() {
		return nil, fmt.Errorf("%w: need %d bytes at offset %d, have %d",
			ErrTruncated, size, r.pos, r.Remaining())
	}
	start := r.pos
	r.pos += size
	return r.data[start:r.pos], nil
}

func (r *Reader) U8() (byte, error) {
	data, err := r.Read(1)
	if err != nil {
		return 0, err
	}
	return data[0], nil
}

func (r *Reader) U16LE() (uint16, error) {
	data, err := r.Read(2)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(data), nil
}

func (r *Reader) U16BE() (uint16, error) {
	data, err := r.Read(2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(data), nil
}

func (r *Reader) U32LE() (uint32, error) {
	data, err := r.Read(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(data), nil
}

func (r *Reader) U32BE() (uint32, error) {
	data, err := r.Read(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(data), nil
}

type Writer struct {
	data []byte
	pos  int
}

func NewWriter(size int) (*Writer, error) {
	if size < 0 {
		return nil, fmt.Errorf("writer size cannot be negative")
	}
	return &Writer{data: make([]byte, size)}, nil
}

func (w *Writer) Offset() int    { return w.pos }
func (w *Writer) Remaining() int { return len(w.data) - w.pos }

func (w *Writer) Write(data []byte) error {
	if len(data) > w.Remaining() {
		return fmt.Errorf("%w: need %d bytes at offset %d, have %d",
			ErrOverflow, len(data), w.pos, w.Remaining())
	}
	copy(w.data[w.pos:], data)
	w.pos += len(data)
	return nil
}

func (w *Writer) U8(value byte) error {
	return w.Write([]byte{value})
}

func (w *Writer) U16LE(value uint16) error {
	data := make([]byte, 2)
	binary.LittleEndian.PutUint16(data, value)
	return w.Write(data)
}

func (w *Writer) U16BE(value uint16) error {
	data := make([]byte, 2)
	binary.BigEndian.PutUint16(data, value)
	return w.Write(data)
}

func (w *Writer) U32LE(value uint32) error {
	data := make([]byte, 4)
	binary.LittleEndian.PutUint32(data, value)
	return w.Write(data)
}

func (w *Writer) U32BE(value uint32) error {
	data := make([]byte, 4)
	binary.BigEndian.PutUint32(data, value)
	return w.Write(data)
}

func (w *Writer) Bytes() []byte {
	out := make([]byte, w.pos)
	copy(out, w.data[:w.pos])
	return out
}

func (w *Writer) Buffer() []byte {
	return w.data
}
