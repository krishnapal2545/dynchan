package dynchan

import (
	"context"
	"time"
)

// TryRecv attempts to get a value without blocking.
func (dc *DynChan[T]) TryRecv() (T, bool) {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	if dc.offset < len(dc.buf) {
		v := dc.buf[dc.offset]
		var zero T
		dc.buf[dc.offset] = zero
		dc.offset++
		if dc.offset > len(dc.buf)/2 {
			dc.buf = append([]T(nil), dc.buf[dc.offset:]...)
			dc.offset = 0
		}
		return v, true
	}
	if dc.closed {
		var zero T
		return zero, false
	}
	var zero T
	return zero, false
}

// RecvWithTimeout waits until a value arrives or timeout occurs.
func (dc *DynChan[T]) RecvWithTimeout(d time.Duration) (T, bool) {
	timer := time.NewTimer(d)
	defer timer.Stop()

	done := make(chan struct{})
	var v T
	var ok bool

	go func() {
		v, ok = dc.Recv()
		close(done)
	}()

	select {
	case <-done:
		return v, ok
	case <-timer.C:
		var zero T
		return zero, false
	}
}

// RecvWithContext waits until a value arrives or context is cancelled.
func (dc *DynChan[T]) RecvWithContext(ctx context.Context) (T, bool) {
	done := make(chan struct{})
	var v T
	var ok bool

	go func() {
		v, ok = dc.Recv()
		close(done)
	}()

	select {
	case <-done:
		return v, ok
	case <-ctx.Done():
		var zero T
		return zero, false
	}
}

// Range returns a channel for iterating over all values until closed.
func (dc *DynChan[T]) Range() <-chan T {
	ch := make(chan T)
	go func() {
		defer close(ch)
		for {
			v, ok := dc.Recv()
			if !ok {
				return
			}
			ch <- v
		}
	}()
	return ch
}
