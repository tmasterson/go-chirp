package driver

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"strings"

	"github.com/tmasterson/go-chirp/internal/radio"
	"github.com/tmasterson/go-chirp/internal/serial"
)

const (
	uv5rID       = "Baofeng_UV-5R"
	uv5rImageMin = 0x1808
)

var uv5rMagic = []byte{0x50, 0xbb, 0xff, 0x20, 0x12, 0x07, 0x25}

type uv5rCodec struct{}

func (uv5rCodec) Decode(ctx context.Context, data []byte) (Image, error) {
	if err := ctx.Err(); err != nil {
		return Image{}, err
	}
	if len(data) < uv5rImageMin {
		return Image{}, fmt.Errorf("UV-5R image is truncated: %d bytes", len(data))
	}
	return Image{DriverID: uv5rID, Payload: append([]byte(nil), data...)}, nil
}

func (uv5rCodec) Encode(ctx context.Context, image Image) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if image.DriverID != "" && image.DriverID != uv5rID {
		return nil, fmt.Errorf("UV-5R image belongs to %s", image.DriverID)
	}
	if len(image.Payload) < uv5rImageMin {
		return nil, fmt.Errorf("UV-5R image is truncated: %d bytes", len(image.Payload))
	}
	return append([]byte(nil), image.Payload...), nil
}

type uv5rAdapter struct{}

func (uv5rAdapter) DecodeMemories(image Image) ([]radio.Memory, error) {
	if len(image.Payload) < uv5rImageMin {
		return nil, fmt.Errorf("UV-5R image is truncated")
	}
	memories := make([]radio.Memory, 128)
	for number := range memories {
		memories[number] = decodeUV5RMemory(image.Payload, number)
	}
	return memories, nil
}

func (uv5rAdapter) EncodeMemories(image Image, memories []radio.Memory) (Image, error) {
	if len(image.Payload) < uv5rImageMin {
		return Image{}, fmt.Errorf("UV-5R image is truncated")
	}
	payload := append([]byte(nil), image.Payload...)
	for _, memory := range memories {
		if memory.Number < 0 || memory.Number >= 128 {
			return Image{}, fmt.Errorf("memory number %d is outside 0-127", memory.Number)
		}
		encodeUV5RMemory(payload, memory)
	}
	return Image{DriverID: uv5rID, Metadata: image.Metadata, Payload: payload}, nil
}

func (uv5rAdapter) DecodeSettings(Image) ([]radio.Setting, error) {
	return nil, nil
}

func (uv5rAdapter) EncodeSettings(image Image, _ []radio.Setting) (Image, error) {
	return image, nil
}

type uv5rProtocol struct{}

func (uv5rProtocol) Download(ctx context.Context, transport serial.Transport) (Image, error) {
	if err := writeAll(ctx, transport, uv5rMagic); err != nil {
		return Image{}, err
	}
	if err := expectByte(ctx, transport, 0x06); err != nil {
		return Image{}, err
	}
	if err := writeAll(ctx, transport, []byte{0x02}); err != nil {
		return Image{}, err
	}
	ident, err := readUntil(ctx, transport, 0xdd, 12)
	if err != nil {
		return Image{}, err
	}
	if err := writeAll(ctx, transport, []byte{0x06}); err != nil {
		return Image{}, err
	}
	if err := expectByte(ctx, transport, 0x06); err != nil {
		return Image{}, err
	}

	payload := append([]byte(nil), ident...)
	for address := 0x0008; address < uv5rImageMin; address += 0x40 {
		block, err := readBlock(ctx, transport, address, 0x40, address != 0x0008)
		if err != nil {
			return Image{}, err
		}
		payload = append(payload, block...)
	}
	return Image{DriverID: uv5rID, Payload: payload}, nil
}

func (uv5rProtocol) Upload(ctx context.Context, transport serial.Transport, image Image) error {
	if len(image.Payload) < uv5rImageMin {
		return fmt.Errorf("UV-5R image is truncated")
	}
	if err := writeAll(ctx, transport, uv5rMagic); err != nil {
		return err
	}
	if err := expectByte(ctx, transport, 0x06); err != nil {
		return err
	}
	if err := writeAll(ctx, transport, []byte{0x02}); err != nil {
		return err
	}
	if _, err := readUntil(ctx, transport, 0xdd, 12); err != nil {
		return err
	}
	if err := writeAll(ctx, transport, []byte{0x06}); err != nil {
		return err
	}
	if err := expectByte(ctx, transport, 0x06); err != nil {
		return err
	}
	for address := 0x0008; address < uv5rImageMin; address += 0x40 {
		start := address
		if err := writeBlock(ctx, transport, address, image.Payload[start:start+0x40]); err != nil {
			return err
		}
	}
	return nil
}

func readBlock(ctx context.Context, transport serial.Transport, address, size int,
	needAck bool) ([]byte, error) {
	request := []byte{'S', byte(address >> 8), byte(address), byte(size)}
	if err := writeAll(ctx, transport, request); err != nil {
		return nil, err
	}
	if needAck {
		if err := expectByte(ctx, transport, 0x06); err != nil {
			return nil, err
		}
	}
	header, err := readExact(ctx, transport, 4)
	if err != nil {
		return nil, err
	}
	if header[0] != 'X' ||
		int(binary.BigEndian.Uint16(header[1:3])) != address ||
		int(header[3]) != size {
		return nil, fmt.Errorf("invalid UV-5R block header at 0x%04x", address)
	}
	data, err := readExact(ctx, transport, size)
	if err != nil {
		return nil, err
	}
	if err := writeAll(ctx, transport, []byte{0x06}); err != nil {
		return nil, err
	}
	return data, nil
}

func writeBlock(ctx context.Context, transport serial.Transport, address int, data []byte) error {
	request := []byte{'X', byte(address >> 8), byte(address), byte(len(data))}
	if err := writeAll(ctx, transport, append(request, data...)); err != nil {
		return err
	}
	return expectByte(ctx, transport, 0x06)
}

func readExact(ctx context.Context, transport serial.Transport, size int) ([]byte, error) {
	data := make([]byte, size)
	offset := 0
	for offset < size {
		n, err := transport.Read(ctx, data[offset:])
		offset += n
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, io.ErrNoProgress
		}
	}
	return data, nil
}

func readUntil(ctx context.Context, transport serial.Transport, terminator byte, limit int) ([]byte, error) {
	var data []byte
	for len(data) < limit {
		byteValue, err := readExact(ctx, transport, 1)
		if err != nil {
			return nil, err
		}
		data = append(data, byteValue[0])
		if byteValue[0] == terminator {
			return data, nil
		}
	}
	return nil, fmt.Errorf("UV-5R identification exceeds %d bytes", limit)
}

func expectByte(ctx context.Context, transport serial.Transport, expected byte) error {
	actual, err := readExact(ctx, transport, 1)
	if err != nil {
		return err
	}
	if actual[0] != expected {
		return fmt.Errorf("expected 0x%02x, got 0x%02x", expected, actual[0])
	}
	return nil
}

func writeAll(ctx context.Context, transport serial.Transport, data []byte) error {
	for len(data) > 0 {
		n, err := transport.Write(ctx, data)
		if n > 0 {
			data = data[n:]
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

func decodeUV5RMemory(data []byte, number int) radio.Memory {
	offset := 8 + number*16
	memory := radio.Memory{Number: number, Mode: radio.ModeNFM}
	block := data[offset : offset+16]
	if block[0] == 0xff {
		memory.Empty = true
		return memory
	}
	memory.FrequencyHz = decodeBCD(block[0:4]) * 10
	txFrequency := decodeBCD(block[4:8]) * 10
	switch {
	case txFrequency == 0 || txFrequency == 0xffffffff:
		memory.Duplex = radio.DuplexOff
	case txFrequency == memory.FrequencyHz:
		memory.Duplex = radio.DuplexNone
	case txFrequency > memory.FrequencyHz:
		memory.Duplex = radio.DuplexPlus
		memory.OffsetHz = txFrequency - memory.FrequencyHz
	default:
		memory.Duplex = radio.DuplexMinus
		memory.OffsetHz = memory.FrequencyHz - txFrequency
	}
	nameOffset := 0x1008 + number*16
	memory.Name = strings.TrimRight(string(data[nameOffset:nameOffset+7]), "\xff ")
	switch {
	case block[10] >= 0x58:
		memory.Tone.Mode = radio.ToneModeTone
		memory.Tone.Encode.FrequencyHz = float64(binary.LittleEndian.Uint16(block[10:12])) / 10
	case block[10] > 0:
		memory.Tone.Mode = radio.ToneModeDTCS
		memory.Tone.DTCS = radio.DTCSCode(block[10])
	}
	switch {
	case block[8] >= 0x58:
		memory.Tone.Decode.FrequencyHz = float64(binary.LittleEndian.Uint16(block[8:10])) / 10
	case block[8] > 0:
		memory.Tone.RxDTCS = radio.DTCSCode(block[8])
	}
	if memory.Tone.Mode == radio.ToneModeDTCS && memory.Tone.RxDTCS != 0 {
		memory.Tone.Mode = radio.ToneModeDTCS
	}
	if block[15]&0x20 == 0 {
		memory.Skip = radio.SkipScan
	}
	if block[15]&0x02 != 0 {
		memory.Mode = radio.ModeFM
	}
	levels := []radio.PowerLevel{{Name: "High", Watts: 4}, {Name: "Low", Watts: 1}}
	level := int((block[14] >> 6) & 0x03)
	if level >= len(levels) {
		level = 0
	}
	memory.Power = &levels[level]
	return memory
}

func encodeUV5RMemory(data []byte, memory radio.Memory) {
	offset := 8 + memory.Number*16
	nameOffset := 0x1008 + memory.Number*16
	if memory.Empty {
		for i := 0; i < 16; i++ {
			data[offset+i] = 0xff
			data[nameOffset+i] = 0xff
		}
		return
	}
	for i := 0; i < 16; i++ {
		data[offset+i] = 0
	}
	for i := 0; i < 16; i++ {
		data[nameOffset+i] = 0xff
	}
	copy(data[nameOffset:nameOffset+7], []byte(memory.Name))
	encodeBCD(data[offset:offset+4], memory.FrequencyHz/10)
	txFrequency := memory.FrequencyHz
	switch memory.Duplex {
	case radio.DuplexOff:
		txFrequency = 0xffffffff
	case radio.DuplexPlus:
		txFrequency += memory.OffsetHz
	case radio.DuplexMinus:
		txFrequency -= memory.OffsetHz
	case radio.DuplexSplit:
		txFrequency = memory.OffsetHz
	}
	encodeBCD(data[offset+4:offset+8], txFrequency/10)
	if memory.Tone.Mode == radio.ToneModeTone {
		binary.LittleEndian.PutUint16(data[offset+10:offset+12],
			uint16(memory.Tone.Encode.FrequencyHz*10))
	}
	if memory.Tone.Mode == radio.ToneModeTSQL {
		tone := uint16(memory.Tone.Decode.FrequencyHz * 10)
		binary.LittleEndian.PutUint16(data[offset+8:offset+10], tone)
		binary.LittleEndian.PutUint16(data[offset+10:offset+12], tone)
	}
	data[offset+15] |= 0x20
	if memory.Mode == radio.ModeFM {
		data[offset+15] |= 0x02
	}
}

func decodeBCD(data []byte) int64 {
	var value int64
	for index := len(data) - 1; index >= 0; index-- {
		value = value*100 + int64(data[index]>>4)*10 + int64(data[index]&0x0f)
	}
	return value
}

func encodeBCD(dst []byte, value int64) {
	for index := range dst {
		dst[index] = byte(value%10) | byte((value/10)%10)<<4
		value /= 100
	}
}
