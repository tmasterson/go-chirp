// Package driver defines the driver SDK without UI or command-line
// dependencies.
package driver

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tmasterson/go-chirp/internal/radio"
	"github.com/tmasterson/go-chirp/internal/serial"
)

var (
	ErrNoMatch   = errors.New("no driver matched input")
	ErrAmbiguous = errors.New("driver detection is ambiguous")
)

type Descriptor struct {
	Identity     radio.Identity
	Aliases      []string
	Formats      []string
	Capabilities []string
}

func (d Descriptor) ID() string {
	return d.Identity.ID()
}

func (d Descriptor) Validate() error {
	if err := d.Identity.Validate(); err != nil {
		return err
	}
	if len(d.Formats) == 0 {
		return fmt.Errorf("driver %s has no supported formats", d.ID())
	}
	return nil
}

type ProbeInput struct {
	Name string
	Data []byte
}

type ProbeResult struct {
	Match  bool
	Score  int
	Reason string
}

type Probe interface {
	Probe(context.Context, ProbeInput) (ProbeResult, error)
}

type Image struct {
	DriverID string
	Metadata []byte
	Payload  []byte
}

type ImageCodec interface {
	Decode(context.Context, []byte) (Image, error)
	Encode(context.Context, Image) ([]byte, error)
}

type LiveProtocol interface {
	Download(context.Context, serial.Transport) (Image, error)
	Upload(context.Context, serial.Transport, Image) error
}

type ModelAdapter interface {
	DecodeMemories(Image) ([]radio.Memory, error)
	EncodeMemories(Image, []radio.Memory) (Image, error)
	DecodeSettings(Image) ([]radio.Setting, error)
	EncodeSettings(Image, []radio.Setting) (Image, error)
}

type Implementation struct {
	Descriptor Descriptor
	Probe      Probe
	ImageCodec ImageCodec
	Protocol   LiveProtocol
	Adapter    ModelAdapter
}

func (i Implementation) Validate() error {
	if err := i.Descriptor.Validate(); err != nil {
		return err
	}
	if i.Probe == nil {
		return fmt.Errorf("driver %s has no probe", i.Descriptor.ID())
	}
	return nil
}

type Registry struct {
	drivers map[string]Implementation
}

func NewRegistry() *Registry {
	return &Registry{drivers: make(map[string]Implementation)}
}

func (r *Registry) Register(implementation Implementation) error {
	if err := implementation.Validate(); err != nil {
		return err
	}
	id := implementation.Descriptor.ID()
	if _, exists := r.drivers[id]; exists {
		return fmt.Errorf("driver %s is already registered", id)
	}
	r.drivers[id] = implementation
	return nil
}

func (r *Registry) List() []Descriptor {
	descriptors := make([]Descriptor, 0, len(r.drivers))
	for _, implementation := range r.drivers {
		descriptors = append(descriptors, implementation.Descriptor)
	}
	sort.Slice(descriptors, func(i, j int) bool {
		return descriptors[i].ID() < descriptors[j].ID()
	})
	return descriptors
}

func (r *Registry) Get(id string) (Implementation, bool) {
	implementation, ok := r.drivers[id]
	return implementation, ok
}

type Candidate struct {
	DriverID string `json:"driver_id"`
	Score    int    `json:"score"`
	Reason   string `json:"reason"`
}

type Detection struct {
	Candidates []Candidate `json:"candidates"`
}

func (d Detection) Best() Candidate {
	if len(d.Candidates) == 0 {
		return Candidate{}
	}
	return d.Candidates[0]
}

func (r *Registry) Detect(ctx context.Context, input ProbeInput) (Detection, error) {
	candidates := make([]Candidate, 0)
	for id, implementation := range r.drivers {
		result, err := implementation.Probe.Probe(ctx, input)
		if err != nil {
			return Detection{}, fmt.Errorf("probe %s: %w", id, err)
		}
		if result.Match {
			candidates = append(candidates, Candidate{
				DriverID: id, Score: result.Score, Reason: result.Reason})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Score != candidates[j].Score {
			return candidates[i].Score > candidates[j].Score
		}
		return candidates[i].DriverID < candidates[j].DriverID
	})
	detection := Detection{Candidates: candidates}
	if len(candidates) == 0 {
		return detection, ErrNoMatch
	}
	if len(candidates) > 1 && candidates[0].Score == candidates[1].Score {
		return detection, ErrAmbiguous
	}
	return detection, nil
}

type filenameProbe struct {
	extension string
	basename  string
}

func (p filenameProbe) Probe(_ context.Context, input ProbeInput) (ProbeResult, error) {
	name := filepath.Base(input.Name)
	if p.basename != "" && strings.EqualFold(name, p.basename) {
		return ProbeResult{Match: true, Score: 100, Reason: "exact fixture name"}, nil
	}
	if p.extension != "" && strings.EqualFold(filepath.Ext(name), p.extension) {
		return ProbeResult{Match: true, Score: 10, Reason: "matching file extension"}, nil
	}
	return ProbeResult{}, nil
}

func NewBuiltinRegistry() *Registry {
	registry := NewRegistry()
	builtins := []Implementation{
		{Descriptor: Descriptor{
			Identity: radio.Identity{Vendor: "Generic", Model: "CSV"},
			Formats:  []string{"csv"},
		}, Probe: filenameProbe{extension: ".csv", basename: "Generic_CSV.csv"},
			ImageCodec: csvCodec{}, Adapter: csvAdapter{}},
		{Descriptor: Descriptor{
			Identity: radio.Identity{Vendor: "Baofeng", Model: "UV-5R"},
			Formats:  []string{"img"},
		}, Probe: filenameProbe{extension: ".img", basename: "Baofeng_UV-5R.img"},
			ImageCodec: uv5rCodec{}, Protocol: uv5rProtocol{}, Adapter: uv5rAdapter{}},
		{Descriptor: Descriptor{
			Identity: radio.Identity{Vendor: "Baofeng", Model: "UV-6"},
			Formats:  []string{"img"},
		}, Probe: filenameProbe{extension: ".img", basename: "Baofeng_UV-6.img"},
			ImageCodec: uv6Codec{}, Protocol: uv6Protocol{}, Adapter: uv6Adapter{}},
		{Descriptor: Descriptor{
			Identity: radio.Identity{Vendor: "Yaesu", Model: "FTM-300DR"},
			Formats:  []string{"img"},
		}, Probe: filenameProbe{extension: ".img", basename: "Yaesu_FTM-300DR.img"},
			ImageCodec: opaquePilotCodec{driverID: ftm300ID, minSize: 0x18000},
			Adapter:    opaquePilotAdapter{driverID: ftm300ID}},
		{Descriptor: Descriptor{
			Identity: radio.Identity{Vendor: "Yaesu", Model: "FTM-350"},
			Formats:  []string{"img"},
		}, Probe: filenameProbe{extension: ".img", basename: "Yaesu_FTM-350.img"},
			ImageCodec: opaquePilotCodec{driverID: ftm350ID, minSize: 0x10080},
			Adapter:    opaquePilotAdapter{driverID: ftm350ID, subDevices: true}},
	}
	for _, implementation := range builtins {
		if err := registry.Register(implementation); err != nil {
			panic(err)
		}
	}
	return registry
}
