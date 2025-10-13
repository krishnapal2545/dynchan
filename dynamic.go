package dynchan

import (
	"fmt"
	"os"
	"reflect"
	"sync"
	"time"
	"unsafe"
)

// DynChan is a dynamically growing channel-like structure.
type DynChan[T any] struct {
	mu       sync.Mutex
	cond     *sync.Cond
	buf      []T
	offset   int
	closed   bool
	hwm      int           // HighWatermark (max length before throttling)
	throttle time.Duration // Throttle delay when HighWatermark is hit
}

// Options allows customization of DynChan.
type Options struct {
	HighWatermark int
	ThrottleDelay time.Duration
}

const (
	defaultThrottleDelay = 1 * time.Millisecond
	heavyTypeThreshold   = 64 // bytes
)

// New creates a new DynChan with optional options.
func New[T any](opts ...Options) *DynChan[T] {
	d := &DynChan[T]{}
	d.cond = sync.NewCond(&d.mu)

	// size of element
	itemSize := int(unsafe.Sizeof(*new(T)))
	if itemSize == 0 {
		itemSize = int(unsafe.Sizeof(uintptr(0))) // fallback
	}

	// warn if type is heavy and not a pointer
	t := reflect.TypeOf(*new(T))
	if t.Kind() != reflect.Pointer && itemSize > heavyTypeThreshold {
		_, _ = fmt.Fprintln(os.Stderr,
			"[DynChan] Warning: Type", t.String(),
			"has size", itemSize, "bytes. Consider using *"+t.String()+" for efficiency.")
	}

	// system RAM
	totalRAM := detectSystemRAM()

	// default HWM: 1% of RAM or at least 1M items
	defaultHWM := int(totalRAM / uint64(itemSize*100))

	// apply options if given
	d.hwm = defaultHWM
	d.throttle = defaultThrottleDelay
	for _, o := range opts {
		if o.HighWatermark > 0 {
			d.hwm = o.HighWatermark
		}
		if o.ThrottleDelay > 0 {
			d.throttle = o.ThrottleDelay
		}
	}

	return d
}

// Send pushes data into the buffer. Blocks if closed.
// If high watermark is exceeded, it throttles briefly.
func (d *DynChan[T]) Send(v T) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return false
	}

	// throttle if memory pressure
	if len(d.buf)-d.offset >= d.hwm {
		d.cond.Wait()
		time.Sleep(d.throttle)
	}

	d.buf = append(d.buf, v)
	d.cond.Signal()
	return true
}

// Recv pops one item from buffer. Waits if empty.
// Returns false if closed and empty.
func (d *DynChan[T]) Recv() (T, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	for len(d.buf) == d.offset && !d.closed {
		d.cond.Wait()
	}

	if d.offset >= len(d.buf) {
		var zero T
		return zero, false
	}

	v := d.buf[d.offset]
	var zero T
	d.buf[d.offset] = zero // clear for GC
	d.offset++

	// compact slice if offset is large
	if d.offset > 1024 && d.offset*2 >= len(d.buf) {
		d.buf = append([]T(nil), d.buf[d.offset:]...)
		d.offset = 0
	}

	return v, true
}

// RecvBatch returns all buffered items at once and clears the buffer.
// If the channel is closed and no data left, it returns nil, false.
func (d *DynChan[T]) RecvBatch() ([]T, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	for len(d.buf)-d.offset == 0 && !d.closed {
		d.cond.Wait()
	}

	// if closed and buffer is empty
	if len(d.buf)-d.offset == 0 && d.closed {
		return nil, false
	}

	// Take the remaining buffer
	batch := append([]T(nil), d.buf[d.offset:]...)

	// Reset the buffer
	d.buf = d.buf[:0]
	d.offset = 0

	return batch, true
}


// Close marks the channel as closed.
func (d *DynChan[T]) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	d.cond.Broadcast()
}

// Len returns current unread items.
func (d *DynChan[T]) Len() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.buf) - d.offset
}

// BufLen returns total allocated buffer length.
func (d *DynChan[T]) BufLen() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.buf)
}

func (d *DynChan[T]) HighWatermark() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.hwm
}
