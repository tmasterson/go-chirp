package driver

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/tmasterson/go-chirp/internal/radio"
)

const genericCSVID = "Generic_CSV"

var genericCSVHeader = []string{
	"Location", "Name", "Frequency", "Duplex", "Offset", "Tone",
	"rToneFreq", "cToneFreq", "DtcsCode", "DtcsPolarity", "RxDtcsCode",
	"CrossMode", "Mode", "TStep", "Skip", "Power", "Comment", "URCALL",
	"RPT1CALL", "RPT2CALL", "DVCODE",
}

type csvCodec struct{}

func (csvCodec) Decode(ctx context.Context, data []byte) (Image, error) {
	if err := ctx.Err(); err != nil {
		return Image{}, err
	}
	if _, err := parseCSV(data); err != nil {
		return Image{}, err
	}
	return Image{DriverID: genericCSVID, Payload: append([]byte(nil), data...)}, nil
}

func (csvCodec) Encode(ctx context.Context, image Image) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if image.DriverID != "" && image.DriverID != genericCSVID {
		return nil, fmt.Errorf("CSV image belongs to %s", image.DriverID)
	}
	if _, err := parseCSV(image.Payload); err != nil {
		return nil, err
	}
	return append([]byte(nil), image.Payload...), nil
}

type csvAdapter struct{}

func (csvAdapter) DecodeMemories(image Image) ([]radio.Memory, error) {
	if image.DriverID != "" && image.DriverID != genericCSVID {
		return nil, fmt.Errorf("CSV image belongs to %s", image.DriverID)
	}
	return parseCSV(image.Payload)
}

func (csvAdapter) EncodeMemories(image Image, memories []radio.Memory) (Image, error) {
	if image.DriverID != "" && image.DriverID != genericCSVID {
		return Image{}, fmt.Errorf("CSV image belongs to %s", image.DriverID)
	}
	payload, err := encodeCSV(memories)
	if err != nil {
		return Image{}, err
	}
	return Image{DriverID: genericCSVID, Metadata: image.Metadata, Payload: payload}, nil
}

func (csvAdapter) DecodeSettings(Image) ([]radio.Setting, error) {
	return nil, nil
}

func (csvAdapter) EncodeSettings(image Image, _ []radio.Setting) (Image, error) {
	return image, nil
}

func parseCSV(data []byte) ([]radio.Memory, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err == io.EOF {
		return nil, fmt.Errorf("CSV is empty")
	}
	if err != nil {
		return nil, fmt.Errorf("CSV header: %w", err)
	}
	if len(header) > 0 {
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}
	columns := make(map[string]int, len(header))
	for index, name := range header {
		columns[name] = index
	}
	for _, required := range []string{"Location", "Frequency", "Mode"} {
		if _, ok := columns[required]; !ok {
			return nil, fmt.Errorf("CSV header is missing %q", required)
		}
	}

	var memories []radio.Memory
	line := 1
	for {
		line++
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("CSV line %d: %w", line, err)
		}
		if len(row) == 0 || (len(row) == 1 && strings.TrimSpace(row[0]) == "") ||
			strings.HasPrefix(strings.TrimSpace(row[0]), "#") {
			continue
		}
		get := func(name string) string {
			index, ok := columns[name]
			if !ok || index >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[index])
		}
		number, err := strconv.Atoi(get("Location"))
		if err != nil {
			return nil, fmt.Errorf("CSV line %d location: %w", line, err)
		}
		frequency, err := parseMHz(get("Frequency"))
		if err != nil {
			return nil, fmt.Errorf("CSV line %d frequency: %w", line, err)
		}
		memory := radio.Memory{
			Number: number, Name: get("Name"), FrequencyHz: frequency,
			Mode: radio.Mode(get("Mode")), Duplex: radio.Duplex(get("Duplex")),
			Skip: radio.Skip(get("Skip")), Comment: get("Comment"),
			Tone: radio.ToneSettings{
				Mode:         radio.ToneMode(get("Tone")),
				DTCSPolarity: get("DtcsPolarity"),
				CrossMode:    get("CrossMode"),
			},
		}
		if value := get("Offset"); value != "" {
			memory.OffsetHz, err = parseMHz(value)
			if err != nil {
				return nil, fmt.Errorf("CSV line %d offset: %w", line, err)
			}
		}
		if value := get("rToneFreq"); value != "" {
			memory.Tone.Encode.FrequencyHz, err = strconv.ParseFloat(value, 64)
			if err != nil {
				return nil, fmt.Errorf("CSV line %d transmit tone: %w", line, err)
			}
		}
		if value := get("cToneFreq"); value != "" {
			memory.Tone.Decode.FrequencyHz, err = strconv.ParseFloat(value, 64)
			if err != nil {
				return nil, fmt.Errorf("CSV line %d receive tone: %w", line, err)
			}
		}
		if value := get("DtcsCode"); value != "" {
			code, parseErr := strconv.ParseUint(value, 10, 16)
			if parseErr != nil {
				return nil, fmt.Errorf("CSV line %d DTCS: %w", line, parseErr)
			}
			memory.Tone.DTCS = radio.DTCSCode(code)
		}
		if value := get("RxDtcsCode"); value != "" {
			code, parseErr := strconv.ParseUint(value, 10, 16)
			if parseErr != nil {
				return nil, fmt.Errorf("CSV line %d RX DTCS: %w", line, parseErr)
			}
			memory.Tone.RxDTCS = radio.DTCSCode(code)
		}
		if value := get("TStep"); value != "" {
			step, parseErr := strconv.ParseFloat(value, 64)
			if parseErr != nil {
				return nil, fmt.Errorf("CSV line %d tuning step: %w", line, parseErr)
			}
			memory.TuningStepHz = int64(math.Round(step * 1000))
		}
		if value := get("Power"); value != "" {
			watts, parseErr := strconv.ParseFloat(strings.TrimSuffix(value, "W"), 64)
			if parseErr != nil {
				return nil, fmt.Errorf("CSV line %d power: %w", line, parseErr)
			}
			memory.Power = &radio.PowerLevel{Name: value, Watts: watts}
		}
		if !memory.Mode.Valid() {
			return nil, fmt.Errorf("CSV line %d mode %q is invalid", line, memory.Mode)
		}
		memories = append(memories, memory)
	}
	sort.Slice(memories, func(i, j int) bool {
		return memories[i].Number < memories[j].Number
	})
	return memories, nil
}

func encodeCSV(memories []radio.Memory) ([]byte, error) {
	sorted := append([]radio.Memory(nil), memories...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Number < sorted[j].Number
	})
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write(genericCSVHeader); err != nil {
		return nil, err
	}
	for _, memory := range sorted {
		if memory.Empty {
			continue
		}
		if memory.FrequencyHz <= 0 {
			return nil, fmt.Errorf("memory %d has invalid frequency", memory.Number)
		}
		if !memory.Mode.Valid() {
			return nil, fmt.Errorf("memory %d has invalid mode %q", memory.Number, memory.Mode)
		}
		power := ""
		if memory.Power != nil {
			power = memory.Power.Name
		}
		row := []string{
			strconv.Itoa(memory.Number), memory.Name,
			formatMHz(memory.FrequencyHz), string(memory.Duplex),
			formatMHz(memory.OffsetHz), string(memory.Tone.Mode),
			formatFloat(memory.Tone.Encode.FrequencyHz),
			formatFloat(memory.Tone.Decode.FrequencyHz),
			fmt.Sprintf("%03d", memory.Tone.DTCS), memory.Tone.DTCSPolarity,
			fmt.Sprintf("%03d", memory.Tone.RxDTCS), memory.Tone.CrossMode,
			string(memory.Mode), formatFloat(float64(memory.TuningStepHz) / 1000),
			string(memory.Skip), power, memory.Comment, "", "", "", "",
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func parseMHz(value string) (int64, error) {
	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}
	return int64(math.Round(number * 1_000_000)), nil
}

func formatMHz(value int64) string {
	return fmt.Sprintf("%.6f", float64(value)/1_000_000)
}

func formatFloat(value float64) string {
	if value == 0 {
		return ""
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}
