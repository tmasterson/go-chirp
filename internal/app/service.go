// Package app contains client-independent application services.
package app

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/tmasterson/go-chirp/internal/driver"
	"github.com/tmasterson/go-chirp/internal/radio"
	"github.com/tmasterson/go-chirp/internal/serial"
	"github.com/tmasterson/go-chirp/internal/storage"
)

type ProgressEvent struct {
	Operation string
	Progress  float64
	Message   string
}

type Progress func(ProgressEvent)

type Service struct {
	Registry *driver.Registry
	Progress Progress
}

type Document struct {
	Path     string
	DriverID string
	Image    driver.Image
	Memories []radio.Memory
	Settings []radio.Setting
	Dirty    bool
}

type OperationError struct {
	Operation string
	Path      string
	Err       error
}

func (e *OperationError) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("%s: %v", e.Operation, e.Err)
	}
	return fmt.Sprintf("%s %s: %v", e.Operation, e.Path, e.Err)
}

func (e *OperationError) Unwrap() error { return e.Err }

func (s *Service) emit(event ProgressEvent) {
	if s.Progress != nil {
		s.Progress(event)
	}
}

func (s *Service) Open(ctx context.Context, path string) (Document, error) {
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, &OperationError{"open", path, err}
	}
	implementation, detection, err := s.detect(ctx, path, data)
	if err != nil {
		return Document{}, &OperationError{"detect", path, err}
	}
	image, err := implementation.ImageCodec.Decode(ctx, data)
	if err != nil {
		return Document{}, &OperationError{"decode", path, err}
	}
	document := Document{Path: path, DriverID: detection.Best().DriverID, Image: image}
	if implementation.Adapter != nil {
		document.Memories, err = implementation.Adapter.DecodeMemories(image)
		if err != nil {
			return Document{}, &OperationError{"decode memories", path, err}
		}
		document.Settings, err = implementation.Adapter.DecodeSettings(image)
		if err != nil {
			return Document{}, &OperationError{"decode settings", path, err}
		}
	}
	s.emit(ProgressEvent{"open", 1, "opened " + document.DriverID})
	return document, nil
}

func (s *Service) Detect(ctx context.Context, path string) (driver.Detection, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return driver.Detection{}, &OperationError{"read", path, err}
	}
	_, detection, err := s.detect(ctx, path, data)
	return detection, err
}

func (s *Service) detect(ctx context.Context, path string, data []byte) (
	driver.Implementation, driver.Detection, error) {
	if s.Registry == nil {
		return driver.Implementation{}, driver.Detection{}, errors.New("driver registry is nil")
	}
	detection, err := s.Registry.Detect(ctx, driver.ProbeInput{Name: path, Data: data})
	if err != nil {
		return driver.Implementation{}, detection, err
	}
	implementation, ok := s.Registry.Get(detection.Best().DriverID)
	if !ok {
		return driver.Implementation{}, detection,
			fmt.Errorf("detected driver %s is not registered", detection.Best().DriverID)
	}
	return implementation, detection, nil
}

func (s *Service) EditMemory(ctx context.Context, document *Document,
	memory radio.Memory) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for index := range document.Memories {
		if document.Memories[index].Number == memory.Number {
			document.Memories[index] = memory
			document.Dirty = true
			return nil
		}
	}
	document.Memories = append(document.Memories, memory)
	document.Dirty = true
	return nil
}

func (s *Service) Validate(ctx context.Context, document Document) []radio.ValidationMessage {
	if ctx.Err() != nil {
		return []radio.ValidationMessage{radio.Error("operation.cancelled",
			ctx.Err().Error(), "")}
	}
	features := radio.Features{
		MemoryBounds: [2]int{0, 999},
		ValidModes: []radio.Mode{radio.ModeWFM, radio.ModeFM, radio.ModeNFM,
			radio.ModeAM, radio.ModeNAM, radio.ModeDV, radio.ModeUSB, radio.ModeLSB,
			radio.ModeCW, radio.ModeRTTY, radio.ModeDIG, radio.ModePKT, radio.ModeNCW,
			radio.ModeNCWR, radio.ModeCWR, radio.ModeP25, radio.ModeAuto, radio.ModeRTTYR,
			radio.ModeFSK, radio.ModeFSKR, radio.ModeDMR, radio.ModeDN, radio.ModeNXDN},
	}
	var messages []radio.ValidationMessage
	for _, memory := range document.Memories {
		messages = append(messages, features.ValidateMemory(memory)...)
	}
	return messages
}

func (s *Service) Save(ctx context.Context, document *Document, path string,
	backup bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	implementation, ok := s.Registry.Get(document.DriverID)
	if !ok || implementation.ImageCodec == nil || implementation.Adapter == nil {
		return &OperationError{"save", path, errors.New("driver cannot save images")}
	}
	image, err := implementation.Adapter.EncodeMemories(document.Image, document.Memories)
	if err != nil {
		return &OperationError{"encode memories", path, err}
	}
	image, err = implementation.Adapter.EncodeSettings(image, document.Settings)
	if err != nil {
		return &OperationError{"encode settings", path, err}
	}
	data, err := implementation.ImageCodec.Encode(ctx, image)
	if err != nil {
		return &OperationError{"encode", path, err}
	}
	s.emit(ProgressEvent{"save", 0.5, "writing " + path})
	if err := storage.AtomicWrite(path, data, backup); err != nil {
		return &OperationError{"save", path, err}
	}
	document.Path, document.Image, document.Dirty = path, image, false
	s.emit(ProgressEvent{"save", 1, "saved " + path})
	return nil
}

func (s *Service) Download(ctx context.Context, driverID string,
	transport serial.Transport) (Document, error) {
	implementation, ok := s.Registry.Get(driverID)
	if !ok || implementation.Protocol == nil {
		return Document{}, fmt.Errorf("driver %s has no live protocol", driverID)
	}
	s.emit(ProgressEvent{"download", 0, "starting " + driverID})
	image, err := implementation.Protocol.Download(ctx, transport)
	if err != nil {
		return Document{}, &OperationError{"download", driverID, err}
	}
	memories, err := implementation.Adapter.DecodeMemories(image)
	if err != nil {
		return Document{}, &OperationError{"decode download", driverID, err}
	}
	settings, err := implementation.Adapter.DecodeSettings(image)
	if err != nil {
		return Document{}, &OperationError{"decode settings", driverID, err}
	}
	s.emit(ProgressEvent{"download", 1, "downloaded " + driverID})
	return Document{DriverID: driverID, Image: image, Memories: memories,
		Settings: settings}, nil
}

func (s *Service) Upload(ctx context.Context, document Document,
	transport serial.Transport) error {
	implementation, ok := s.Registry.Get(document.DriverID)
	if !ok || implementation.Protocol == nil {
		return fmt.Errorf("driver %s has no live protocol", document.DriverID)
	}
	image, err := implementation.Adapter.EncodeMemories(document.Image, document.Memories)
	if err != nil {
		return &OperationError{"encode upload", document.DriverID, err}
	}
	s.emit(ProgressEvent{"upload", 0, "starting " + document.DriverID})
	if err := implementation.Protocol.Upload(ctx, transport, image); err != nil {
		return &OperationError{"upload", document.DriverID, err}
	}
	s.emit(ProgressEvent{"upload", 1, "uploaded " + document.DriverID})
	return nil
}
