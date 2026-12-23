// Package radio contains the vendor-neutral CHIRP domain model.
package radio

import (
	"fmt"
	"math"
	"strings"
)

type Identity struct {
	Vendor  string
	Model   string
	Variant string
}

func (i Identity) Validate() error {
	if strings.TrimSpace(i.Vendor) == "" {
		return fmt.Errorf("radio vendor is required")
	}
	if strings.TrimSpace(i.Model) == "" {
		return fmt.Errorf("radio model is required")
	}
	return nil
}

func (i Identity) ID() string {
	parts := []string{i.Vendor, i.Model}
	if i.Variant != "" {
		parts = append(parts, i.Variant)
	}
	return strings.Join(parts, "_")
}

type Mode string

const (
	ModeWFM   Mode = "WFM"
	ModeFM    Mode = "FM"
	ModeNFM   Mode = "NFM"
	ModeAM    Mode = "AM"
	ModeNAM   Mode = "NAM"
	ModeDV    Mode = "DV"
	ModeUSB   Mode = "USB"
	ModeLSB   Mode = "LSB"
	ModeCW    Mode = "CW"
	ModeRTTY  Mode = "RTTY"
	ModeDIG   Mode = "DIG"
	ModePKT   Mode = "PKT"
	ModeNCW   Mode = "NCW"
	ModeNCWR  Mode = "NCWR"
	ModeCWR   Mode = "CWR"
	ModeP25   Mode = "P25"
	ModeAuto  Mode = "Auto"
	ModeRTTYR Mode = "RTTYR"
	ModeFSK   Mode = "FSK"
	ModeFSKR  Mode = "FSKR"
	ModeDMR   Mode = "DMR"
	ModeDN    Mode = "DN"
	ModeNXDN  Mode = "NXDN"
)

func (m Mode) Valid() bool {
	switch m {
	case ModeWFM, ModeFM, ModeNFM, ModeAM, ModeNAM, ModeDV, ModeUSB,
		ModeLSB, ModeCW, ModeRTTY, ModeDIG, ModePKT, ModeNCW, ModeNCWR,
		ModeCWR, ModeP25, ModeAuto, ModeRTTYR, ModeFSK, ModeFSKR, ModeDMR,
		ModeDN, ModeNXDN:
		return true
	default:
		return false
	}
}

type ToneMode string

const (
	ToneModeOff   ToneMode = ""
	ToneModeTone  ToneMode = "Tone"
	ToneModeTSQL  ToneMode = "TSQL"
	ToneModeDTCS  ToneMode = "DTCS"
	ToneModeDTCSR ToneMode = "DTCS-R"
	ToneModeTSQLR ToneMode = "TSQL-R"
	ToneModeCross ToneMode = "Cross"
)

func (m ToneMode) Valid() bool {
	switch m {
	case ToneModeOff, ToneModeTone, ToneModeTSQL, ToneModeDTCS,
		ToneModeDTCSR, ToneModeTSQLR, ToneModeCross:
		return true
	default:
		return false
	}
}

type Duplex string

const (
	DuplexNone  Duplex = ""
	DuplexPlus  Duplex = "+"
	DuplexMinus Duplex = "-"
	DuplexSplit Duplex = "split"
	DuplexOff   Duplex = "off"
)

type Skip string

const (
	SkipNone     Skip = ""
	SkipScan     Skip = "S"
	SkipPriority Skip = "P"
)

type Tone struct {
	FrequencyHz float64
}

func (t Tone) Validate() error {
	if math.IsNaN(t.FrequencyHz) || math.IsInf(t.FrequencyHz, 0) ||
		t.FrequencyHz <= 0 || t.FrequencyHz > 300 {
		return fmt.Errorf("tone frequency must be between 0 and 300 Hz")
	}
	return nil
}

type DTCSCode uint16

func (c DTCSCode) Validate() error {
	if c > 777 || c/100 > 7 || c/10%10 > 7 || c%10 > 7 {
		return fmt.Errorf("DTCS code %03d contains a digit outside 0-7", c)
	}
	return nil
}

type ToneSettings struct {
	Mode         ToneMode
	Encode       Tone
	Decode       Tone
	DTCS         DTCSCode
	RxDTCS       DTCSCode
	DTCSPolarity string
	CrossMode    string
}

type PowerLevel struct {
	Name  string
	Watts float64
}

func (p PowerLevel) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("power level name is required")
	}
	if p.Watts < 0 || math.IsNaN(p.Watts) || math.IsInf(p.Watts, 0) {
		return fmt.Errorf("power level watts must be non-negative")
	}
	return nil
}

type Band struct {
	LowHz  int64
	HighHz int64
}

func (b Band) Validate() error {
	if b.LowHz < 0 || b.HighHz < b.LowHz {
		return fmt.Errorf("invalid band %d-%d Hz", b.LowHz, b.HighHz)
	}
	return nil
}

type Features struct {
	MemoryBounds       [2]int
	ValidBands         []Band
	ValidModes         []Mode
	ValidToneModes     []ToneMode
	ValidDuplexes      []Duplex
	ValidTuningStepsHz []int64
	ValidPowerLevels   []PowerLevel
	ValidSpecialChans  []string
	ValidNameLength    int
	HasName            bool
	HasSettings        bool
	HasVariablePower   bool
	HasSubDevices      bool
	CanOddSplit        bool
	CanDelete          bool
}

func (f Features) ValidateMemory(m Memory) []ValidationMessage {
	var messages []ValidationMessage
	if !m.Empty && (m.Number < f.MemoryBounds[0] || m.Number > f.MemoryBounds[1]) &&
		!contains(f.ValidSpecialChans, m.ExtdNumber) {
		messages = append(messages, Warning("memory.number.range",
			fmt.Sprintf("memory number %d is outside %d-%d", m.Number,
				f.MemoryBounds[0], f.MemoryBounds[1]), "number"))
	}
	if !m.Empty && len(f.ValidModes) > 0 && !contains(f.ValidModes, m.Mode) {
		messages = append(messages, Error("memory.mode.unsupported",
			fmt.Sprintf("mode %q is not supported", m.Mode), "mode"))
	}
	if m.Tone.Mode != "" && len(f.ValidToneModes) > 0 &&
		!contains(f.ValidToneModes, m.Tone.Mode) {
		messages = append(messages, Error("memory.tone-mode.unsupported",
			fmt.Sprintf("tone mode %q is not supported", m.Tone.Mode), "tone.mode"))
	}
	if f.ValidNameLength > 0 && len(m.Name) > f.ValidNameLength {
		messages = append(messages, Error("memory.name.too-long",
			fmt.Sprintf("name exceeds the %d-character limit", f.ValidNameLength), "name"))
	}
	if m.FrequencyHz < 0 {
		messages = append(messages, Error("memory.frequency.invalid",
			"frequency must not be negative", "frequency_hz"))
	}
	return messages
}

type Memory struct {
	Number       int
	ExtdNumber   string
	Name         string
	FrequencyHz  int64
	OffsetHz     int64
	Mode         Mode
	Tone         ToneSettings
	Duplex       Duplex
	Skip         Skip
	Power        *PowerLevel
	TuningStepHz int64
	Comment      string
	Empty        bool
}

type SettingKind uint8

const (
	SettingBool SettingKind = iota
	SettingInteger
	SettingFloat
	SettingString
	SettingEnum
)

type SettingValue interface {
	isSettingValue()
}

type BoolValue bool
type IntegerValue int64
type FloatValue float64
type StringValue string
type EnumValue string

func (BoolValue) isSettingValue()    {}
func (IntegerValue) isSettingValue() {}
func (FloatValue) isSettingValue()   {}
func (StringValue) isSettingValue()  {}
func (EnumValue) isSettingValue()    {}

type Setting struct {
	Name  string
	Kind  SettingKind
	Value SettingValue
}

func (s Setting) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("setting name is required")
	}
	if s.Value == nil {
		return fmt.Errorf("setting %q has no value", s.Name)
	}
	switch s.Kind {
	case SettingBool:
		if _, ok := s.Value.(BoolValue); !ok {
			return fmt.Errorf("setting %q requires a boolean value", s.Name)
		}
	case SettingInteger:
		if _, ok := s.Value.(IntegerValue); !ok {
			return fmt.Errorf("setting %q requires an integer value", s.Name)
		}
	case SettingFloat:
		if _, ok := s.Value.(FloatValue); !ok {
			return fmt.Errorf("setting %q requires a float value", s.Name)
		}
	case SettingString:
		if _, ok := s.Value.(StringValue); !ok {
			return fmt.Errorf("setting %q requires a string value", s.Name)
		}
	case SettingEnum:
		if _, ok := s.Value.(EnumValue); !ok {
			return fmt.Errorf("setting %q requires an enum value", s.Name)
		}
	default:
		return fmt.Errorf("setting %q has unknown kind %d", s.Name, s.Kind)
	}
	return nil
}

type MessageSeverity uint8

const (
	SeverityWarning MessageSeverity = iota
	SeverityError
)

type ValidationMessage struct {
	Code     string
	Message  string
	Field    string
	Severity MessageSeverity
}

func Warning(code, message, field string) ValidationMessage {
	return ValidationMessage{Code: code, Message: message, Field: field,
		Severity: SeverityWarning}
}

func Error(code, message, field string) ValidationMessage {
	return ValidationMessage{Code: code, Message: message, Field: field,
		Severity: SeverityError}
}

func contains[T comparable](values []T, value T) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
