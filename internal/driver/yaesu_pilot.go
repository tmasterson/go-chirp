package driver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tmasterson/go-chirp/internal/radio"
)

const (
	ftm300ID = "Yaesu_FTM-300DR"
	ftm350ID = "Yaesu_FTM-350"
)

type opaquePilotCodec struct {
	driverID string
	minSize  int
}

func (c opaquePilotCodec) Decode(ctx context.Context, data []byte) (Image, error) {
	if err := ctx.Err(); err != nil {
		return Image{}, err
	}
	if len(data) < c.minSize {
		return Image{}, fmt.Errorf("%s image is truncated: %d bytes", c.driverID, len(data))
	}
	metadata := map[string]any{"decode_status": "raw-preservation"}
	if c.driverID == ftm350ID {
		metadata["sub_devices"] = []string{"Left", "Right"}
	}
	metadataBytes, err := json.Marshal(metadata)
	if err != nil {
		return Image{}, err
	}
	return Image{DriverID: c.driverID, Metadata: metadataBytes,
		Payload: append([]byte(nil), data...)}, nil
}

func (c opaquePilotCodec) Encode(ctx context.Context, image Image) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if image.DriverID != "" && image.DriverID != c.driverID {
		return nil, fmt.Errorf("image belongs to %s", image.DriverID)
	}
	if len(image.Payload) < c.minSize {
		return nil, fmt.Errorf("%s image is truncated", c.driverID)
	}
	return append([]byte(nil), image.Payload...), nil
}

type opaquePilotAdapter struct {
	driverID   string
	subDevices bool
}

func (a opaquePilotAdapter) DecodeMemories(image Image) ([]radio.Memory, error) {
	if image.DriverID != "" && image.DriverID != a.driverID {
		return nil, fmt.Errorf("image belongs to %s", image.DriverID)
	}
	return nil, nil
}

func (a opaquePilotAdapter) EncodeMemories(image Image, _ []radio.Memory) (Image, error) {
	return image, nil
}

func (a opaquePilotAdapter) DecodeSettings(image Image) ([]radio.Setting, error) {
	settings := []radio.Setting{
		{Name: "raw_image_bytes", Kind: radio.SettingInteger,
			Value: radio.IntegerValue(len(image.Payload))},
	}
	if a.subDevices {
		settings = append(settings, radio.Setting{
			Name: "sub_devices", Kind: radio.SettingString,
			Value: radio.StringValue("Left,Right"),
		})
	}
	return settings, nil
}

func (a opaquePilotAdapter) EncodeSettings(image Image, _ []radio.Setting) (Image, error) {
	return image, nil
}
