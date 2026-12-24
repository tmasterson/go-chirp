package driver

import (
	"context"
	"fmt"

	"github.com/tmasterson/go-chirp/internal/radio"
	"github.com/tmasterson/go-chirp/internal/serial"
)

const uv6ID = "Baofeng_UV-6"

var uv6Magic = []byte{0x50, 0xbb, 0xff, 0x20, 0x12, 0x08, 0x23}

type uv6Codec struct{}

func (uv6Codec) Decode(ctx context.Context, data []byte) (Image, error) {
	if err := ctx.Err(); err != nil {
		return Image{}, err
	}
	if len(data) < uv5rImageMin {
		return Image{}, fmt.Errorf("UV-6 image is truncated: %d bytes", len(data))
	}
	return Image{DriverID: uv6ID, Payload: append([]byte(nil), data...)}, nil
}

func (uv6Codec) Encode(ctx context.Context, image Image) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if image.DriverID != "" && image.DriverID != uv6ID {
		return nil, fmt.Errorf("UV-6 image belongs to %s", image.DriverID)
	}
	if len(image.Payload) < uv5rImageMin {
		return nil, fmt.Errorf("UV-6 image is truncated: %d bytes", len(image.Payload))
	}
	return append([]byte(nil), image.Payload...), nil
}

type uv6Adapter struct{}

func (uv6Adapter) DecodeMemories(image Image) ([]radio.Memory, error) {
	return (uv5rAdapter{}).DecodeMemories(Image{
		DriverID: uv5rID, Metadata: image.Metadata, Payload: image.Payload,
	})
}

func (uv6Adapter) EncodeMemories(image Image, memories []radio.Memory) (Image, error) {
	edited, err := (uv5rAdapter{}).EncodeMemories(Image{
		DriverID: uv5rID, Metadata: image.Metadata, Payload: image.Payload,
	}, memories)
	if err != nil {
		return Image{}, err
	}
	edited.DriverID = uv6ID
	return edited, nil
}

func (uv6Adapter) DecodeSettings(image Image) ([]radio.Setting, error) {
	return (uv5rAdapter{}).DecodeSettings(image)
}

func (uv6Adapter) EncodeSettings(image Image, settings []radio.Setting) (Image, error) {
	image.DriverID = uv6ID
	return (uv5rAdapter{}).EncodeSettings(image, settings)
}

type uv6Protocol struct{}

func (uv6Protocol) Download(ctx context.Context, transport serial.Transport) (Image, error) {
	if err := writeAll(ctx, transport, uv6Magic); err != nil {
		return Image{}, err
	}
	if err := expectByte(ctx, transport, 0x06); err != nil {
		return Image{}, err
	}
	if err := writeAll(ctx, transport, []byte{0x02}); err != nil {
		return Image{}, err
	}
	ident, err := readUV6Ident(ctx, transport)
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
	return Image{DriverID: uv6ID, Payload: payload}, nil
}

func (uv6Protocol) Upload(ctx context.Context, transport serial.Transport, image Image) error {
	if len(image.Payload) < uv5rImageMin {
		return fmt.Errorf("UV-6 image is truncated")
	}
	if err := writeAll(ctx, transport, uv6Magic); err != nil {
		return err
	}
	if err := expectByte(ctx, transport, 0x06); err != nil {
		return err
	}
	if err := writeAll(ctx, transport, []byte{0x02}); err != nil {
		return err
	}
	if _, err := readUV6Ident(ctx, transport); err != nil {
		return err
	}
	if err := writeAll(ctx, transport, []byte{0x06}); err != nil {
		return err
	}
	if err := expectByte(ctx, transport, 0x06); err != nil {
		return err
	}
	for address := 0x0008; address < uv5rImageMin; address += 0x40 {
		if err := writeBlock(ctx, transport, address,
			image.Payload[address:address+0x40]); err != nil {
			return err
		}
	}
	return nil
}

func readUV6Ident(ctx context.Context, transport serial.Transport) ([]byte, error) {
	ident, err := readUntil(ctx, transport, 0xdd, 12)
	if err != nil {
		return nil, err
	}
	if len(ident) == 12 {
		ident = append([]byte{ident[0], ident[3], ident[5]}, ident[7:]...)
	}
	if len(ident) != 8 {
		return nil, fmt.Errorf("UV-6 identification has length %d", len(ident))
	}
	return ident, nil
}
