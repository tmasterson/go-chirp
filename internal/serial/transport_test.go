package serial

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFakeTransportReadWriteAndTrace(t *testing.T) {
	fake := NewFakeTransport([]byte{1, 2, 3})
	var trace []TraceEvent
	fake.SetTracer(func(event TraceEvent) { trace = append(trace, event) })

	buffer := make([]byte, 2)
	n, err := fake.Read(context.Background(), buffer)
	if err != nil || n != 2 || string(buffer) != string([]byte{1, 2}) {
		t.Fatalf("read = %d, %v, %#v", n, err, buffer)
	}
	n, err = fake.Write(context.Background(), []byte{9, 8})
	if err != nil || n != 2 {
		t.Fatalf("write = %d, %v", n, err)
	}
	if got := fake.Writes(); len(got) != 1 || string(got[0]) != string([]byte{9, 8}) {
		t.Fatalf("writes = %#v", got)
	}
	if len(trace) != 2 || trace[0].Sequence != 1 ||
		trace[1].Direction != DirectionWrite {
		t.Fatalf("trace = %#v", trace)
	}
}

func TestFakeTransportHonorsCancellation(t *testing.T) {
	fake := NewFakeTransport()
	fake.SetLatency(time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := fake.Write(ctx, []byte{1})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("write error = %v, want deadline exceeded", err)
	}
}
