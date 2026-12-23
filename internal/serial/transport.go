// Package serial defines the protocol-facing transport boundary.
package serial

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"
)

type Direction string

const (
	DirectionRead  Direction = "read"
	DirectionWrite Direction = "write"
)

type TraceEvent struct {
	Sequence  int
	Direction Direction
	Data      []byte
	Err       error
}

type Tracer func(TraceEvent)

// Transport is deliberately context-based: context deadlines provide
// operation deadlines and cancellation without exposing a platform serial API
// to drivers.
type Transport interface {
	Read(context.Context, []byte) (int, error)
	Write(context.Context, []byte) (int, error)
	Close() error
}

type FakeTransport struct {
	mu       sync.Mutex
	reads    [][]byte
	writes   [][]byte
	latency  time.Duration
	tracer   Tracer
	sequence int
	closed   bool
}

func NewFakeTransport(reads ...[]byte) *FakeTransport {
	queued := make([][]byte, len(reads))
	for i, data := range reads {
		queued[i] = append([]byte(nil), data...)
	}
	return &FakeTransport{reads: queued}
}

func (f *FakeTransport) SetLatency(latency time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.latency = latency
}

func (f *FakeTransport) SetTracer(tracer Tracer) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tracer = tracer
}

func (f *FakeTransport) Read(ctx context.Context, dst []byte) (int, error) {
	if err := f.wait(ctx); err != nil {
		return 0, f.trace(DirectionRead, nil, err)
	}
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()
		return 0, f.trace(DirectionRead, nil, errors.New("transport is closed"))
	}
	if len(f.reads) == 0 {
		f.mu.Unlock()
		return 0, f.trace(DirectionRead, nil, io.EOF)
	}
	data := f.reads[0]
	f.reads = f.reads[1:]
	n := copy(dst, data)
	if n < len(data) {
		f.reads = append([][]byte{data[n:]}, f.reads...)
	}
	f.mu.Unlock()
	return n, f.trace(DirectionRead, data[:n], nil)
}

func (f *FakeTransport) Write(ctx context.Context, src []byte) (int, error) {
	if err := f.wait(ctx); err != nil {
		return 0, f.trace(DirectionWrite, nil, err)
	}
	f.mu.Lock()
	if f.closed {
		f.mu.Unlock()
		return 0, f.trace(DirectionWrite, nil, errors.New("transport is closed"))
	}
	data := append([]byte(nil), src...)
	f.writes = append(f.writes, data)
	f.mu.Unlock()
	return len(src), f.trace(DirectionWrite, data, nil)
}

func (f *FakeTransport) Writes() [][]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]byte, len(f.writes))
	for i := range f.writes {
		out[i] = append([]byte(nil), f.writes[i]...)
	}
	return out
}

func (f *FakeTransport) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func (f *FakeTransport) wait(ctx context.Context) error {
	f.mu.Lock()
	latency := f.latency
	f.mu.Unlock()
	if latency == 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	}
	timer := time.NewTimer(latency)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (f *FakeTransport) trace(direction Direction, data []byte, err error) error {
	f.mu.Lock()
	f.sequence++
	event := TraceEvent{Sequence: f.sequence, Direction: direction,
		Data: append([]byte(nil), data...), Err: err}
	tracer := f.tracer
	f.mu.Unlock()
	if tracer != nil {
		tracer(event)
	}
	return err
}
