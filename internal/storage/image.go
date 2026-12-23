// Package storage defines the versioned image envelope and legacy image path.
package storage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
)

const (
	envelopeVersion uint16 = 1
	magic                  = "CHIRPIMG"
	headerSize             = 26
	maxSectionSize         = 64 << 20
)

var (
	ErrInvalidEnvelope = errors.New("invalid CHIRP image envelope")
	ErrChecksum        = errors.New("image checksum mismatch")
)

type Image struct {
	Version  uint16
	DriverID string
	Metadata []byte
	Payload  []byte
	Legacy   bool
}

func EncodeImage(image Image) ([]byte, error) {
	if image.DriverID == "" {
		return nil, fmt.Errorf("%w: driver ID is required", ErrInvalidEnvelope)
	}
	if len(image.DriverID) > 0xffff || len(image.Metadata) > maxSectionSize ||
		len(image.Payload) > maxSectionSize {
		return nil, fmt.Errorf("%w: section is too large", ErrInvalidEnvelope)
	}
	header := make([]byte, headerSize)
	copy(header[:8], magic)
	binary.BigEndian.PutUint16(header[8:10], envelopeVersion)
	binary.BigEndian.PutUint16(header[10:12], headerSize)
	binary.BigEndian.PutUint16(header[12:14], uint16(len(image.DriverID)))
	binary.BigEndian.PutUint32(header[14:18], uint32(len(image.Metadata)))
	binary.BigEndian.PutUint32(header[18:22], uint32(len(image.Payload)))
	checksumData := make([]byte, 0, 22+len(image.DriverID)+len(image.Metadata)+len(image.Payload))
	checksumData = append(checksumData, header[:22]...)
	checksumData = append(checksumData, image.DriverID...)
	checksumData = append(checksumData, image.Metadata...)
	checksumData = append(checksumData, image.Payload...)
	checksum := crc32.ChecksumIEEE(checksumData)
	binary.BigEndian.PutUint32(header[22:26], checksum)
	out := bytes.NewBuffer(make([]byte, 0, len(header)+len(image.DriverID)+
		len(image.Metadata)+len(image.Payload)))
	out.Write(header)
	out.WriteString(image.DriverID)
	out.Write(image.Metadata)
	out.Write(image.Payload)
	return out.Bytes(), nil
}

func DecodeImage(data []byte) (Image, error) {
	if len(data) < len(magic) || string(data[:len(magic)]) != magic {
		return Image{Version: 0, Payload: append([]byte(nil), data...), Legacy: true}, nil
	}
	if len(data) < headerSize {
		return Image{}, fmt.Errorf("%w: truncated header", ErrInvalidEnvelope)
	}
	version := binary.BigEndian.Uint16(data[8:10])
	headerLength := int(binary.BigEndian.Uint16(data[10:12]))
	driverLength := int(binary.BigEndian.Uint16(data[12:14]))
	metadataLength := int(binary.BigEndian.Uint32(data[14:18]))
	payloadLength := int(binary.BigEndian.Uint32(data[18:22]))
	if version != envelopeVersion || headerLength != headerSize {
		return Image{}, fmt.Errorf("%w: unsupported version or header", ErrInvalidEnvelope)
	}
	if metadataLength > maxSectionSize || payloadLength > maxSectionSize {
		return Image{}, fmt.Errorf("%w: section is too large", ErrInvalidEnvelope)
	}
	total := headerLength + driverLength + metadataLength + payloadLength
	if total != len(data) {
		return Image{}, fmt.Errorf("%w: expected %d bytes, got %d",
			ErrInvalidEnvelope, total, len(data))
	}
	expected := binary.BigEndian.Uint32(data[22:26])
	checksumData := make([]byte, 0, 22+driverLength+metadataLength+payloadLength)
	checksumData = append(checksumData, data[:22]...)
	checksumData = append(checksumData, data[headerLength:]...)
	actual := crc32.ChecksumIEEE(checksumData)
	if actual != expected {
		return Image{}, ErrChecksum
	}
	driverStart := headerLength
	metadataStart := driverStart + driverLength
	payloadStart := metadataStart + metadataLength
	return Image{
		Version:  version,
		DriverID: string(data[driverStart:metadataStart]),
		Metadata: append([]byte(nil), data[metadataStart:payloadStart]...),
		Payload:  append([]byte(nil), data[payloadStart:]...),
	}, nil
}
