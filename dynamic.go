package dynchan

import "sync"

// DynChan is a dynamically growing, goroutine-safe channel-like queue.
type DynChan[T any] struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	buf      []T
	offset   int
	closed   bool
}

// New creates a new DynChan.
func New[T any]() *DynChan[T] {
	dc := &DynChan[T]{buf: make([]T, 0)}
	dc.notEmpty = sync.NewCond(&dc.mu)
	return dc
}

// Send appends a value into the channel.
// Panics if called after Close.
func (dc *DynChan[T]) Send(v T) {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	if dc.closed {
		panic("send on closed DynChan")
	}
	dc.buf = append(dc.buf, v)
	dc.notEmpty.Signal() // wake one waiting Recv
}

// Recv retrieves the next value, blocking if empty.
// Returns (zero, false) if the DynChan is closed and drained.
func (dc *DynChan[T]) Recv() (T, bool) {
	dc.mu.Lock()
	defer dc.mu.Unlock()

	for {
		if dc.offset < len(dc.buf) {
			v := dc.buf[dc.offset]
			var zero T
			dc.buf[dc.offset] = zero // clear for GC
			dc.offset++

			// Compact slice if offset grows too large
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

		dc.notEmpty.Wait()
	}
}

// Close marks the channel as closed and wakes all waiting Recv calls.
func (dc *DynChan[T]) Close() {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	if !dc.closed {
		dc.closed = true
		dc.notEmpty.Broadcast() // wake all waiters
	}
}

// Len returns the number of buffered elements.
func (dc *DynChan[T]) Len() int {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	return len(dc.buf) - dc.offset
}

func (dc *DynChan[T]) BufLen() int {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	return len(dc.buf)
}
