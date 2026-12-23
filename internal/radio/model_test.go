package radio

import "testing"

func TestIdentityID(t *testing.T) {
	tests := []struct {
		name string
		in   Identity
		want string
	}{
		{"base", Identity{Vendor: "Baofeng", Model: "UV-6"}, "Baofeng_UV-6"},
		{"variant", Identity{Vendor: "Yaesu", Model: "FTM-350", Variant: "A"},
			"Yaesu_FTM-350_A"},
	}
	for _, test := range tests {
		if got := test.in.ID(); got != test.want {
			t.Errorf("%s: ID() = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestIdentityValidation(t *testing.T) {
	if err := (Identity{Model: "UV-6"}).Validate(); err == nil {
		t.Fatal("expected missing vendor to fail")
	}
	if err := (Identity{Vendor: "Baofeng"}).Validate(); err == nil {
		t.Fatal("expected missing model to fail")
	}
}

func TestDomainValidation(t *testing.T) {
	if !ModeFM.Valid() || Mode("invalid").Valid() {
		t.Fatal("mode validation is incorrect")
	}
	if err := (Tone{FrequencyHz: 88.5}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Tone{FrequencyHz: 301}).Validate(); err == nil {
		t.Fatal("expected out-of-range tone to fail")
	}
	if err := DTCSCode(23).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := DTCSCode(789).Validate(); err == nil {
		t.Fatal("expected invalid DTCS code to fail")
	}
}

func TestFeaturesValidateMemory(t *testing.T) {
	features := Features{
		MemoryBounds:    [2]int{0, 127},
		ValidModes:      []Mode{ModeFM, ModeNFM},
		ValidToneModes:  []ToneMode{ToneModeOff, ToneModeTone},
		ValidNameLength: 6,
	}
	messages := features.ValidateMemory(Memory{
		Number:      128,
		Name:        "TOO-LONG",
		Mode:        ModeAM,
		FrequencyHz: 146520000,
		Tone:        ToneSettings{Mode: ToneModeDTCS},
	})
	if len(messages) != 4 {
		t.Fatalf("got %d validation messages, want 4: %#v", len(messages), messages)
	}
	if messages[0].Severity != SeverityWarning {
		t.Fatalf("first message = %#v, want warning", messages[0])
	}
}

func TestSettingTypeValidation(t *testing.T) {
	valid := Setting{Name: "power-save", Kind: SettingBool, Value: BoolValue(true)}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	invalid := Setting{Name: "power-save", Kind: SettingBool, Value: StringValue("yes")}
	if err := invalid.Validate(); err == nil {
		t.Fatal("expected setting type mismatch to fail")
	}
}

func FuzzModeValidation(f *testing.F) {
	f.Add("FM")
	f.Add("invalid")
	f.Fuzz(func(t *testing.T, value string) {
		_ = Mode(value).Valid()
	})
}
