// Package ui contains the GTK client and its display-independent models.
package ui

import (
	"context"
	"errors"
	"sync"

	"github.com/tmasterson/go-chirp/internal/app"
	"github.com/tmasterson/go-chirp/internal/radio"
)

type Focus int

const (
	FocusMemoryList Focus = iota
	FocusName
)

// EditorModel owns keyboard selection and editable memory state independently
// of GTK widgets, making focus behavior deterministic and testable.
type EditorModel struct {
	mu       sync.RWMutex
	memories []radio.Memory
	selected int
	focus    Focus
}

func NewEditorModel(memories []radio.Memory) *EditorModel {
	return &EditorModel{memories: append([]radio.Memory(nil), memories...)}
}

func (m *EditorModel) Memories() []radio.Memory {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]radio.Memory(nil), m.memories...)
}

func (m *EditorModel) Selected() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.selected
}

func (m *EditorModel) Focus() Focus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.focus
}

func (m *EditorModel) Move(delta int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.memories) == 0 {
		m.selected = 0
		return
	}
	m.selected += delta
	if m.selected < 0 {
		m.selected = 0
	}
	if m.selected >= len(m.memories) {
		m.selected = len(m.memories) - 1
	}
}

func (m *EditorModel) SetFocus(focus Focus) {
	m.mu.Lock()
	m.focus = focus
	m.mu.Unlock()
}

func (m *EditorModel) SetName(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.selected < 0 || m.selected >= len(m.memories) {
		return errors.New("no memory selected")
	}
	m.memories[m.selected].Name = name
	return nil
}

func (m *EditorModel) SelectedMemory() (radio.Memory, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.selected < 0 || m.selected >= len(m.memories) {
		return radio.Memory{}, false
	}
	return m.memories[m.selected], true
}

type Workflow struct {
	Service *app.Service
}

func (w Workflow) Open(ctx context.Context, path string) (app.Document, error) {
	if w.Service == nil {
		return app.Document{}, errors.New("application service is required")
	}
	return w.Service.Open(ctx, path)
}

func (w Workflow) Validate(ctx context.Context, document app.Document) []radio.ValidationMessage {
	if w.Service == nil {
		return []radio.ValidationMessage{radio.Error("service.missing", "application service is required", "")}
	}
	return w.Service.Validate(ctx, document)
}

func (w Workflow) Save(ctx context.Context, document *app.Document, path string) error {
	if w.Service == nil {
		return errors.New("application service is required")
	}
	return w.Service.Save(ctx, document, path, true)
}
