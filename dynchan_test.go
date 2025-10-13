package dynchan

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// ---------- Unit Tests ----------

func TestSendRecv(t *testing.T) {
	dc := New[int]()
	go func() {
		for i := 1; i <= 3; i++ {
			dc.Send(i)
		}
		dc.Close()
	}()

	expected := []int{1, 2, 3}
	var got []int
	for {
		v, ok := dc.Recv()
		if !ok {
			break
		}
		got = append(got, v)
	}

	if len(got) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
	for i := range expected {
		if expected[i] != got[i] {
			t.Fatalf("expected %v, got %v", expected, got)
		}
	}
}

func TestTryRecv(t *testing.T) {
	dc := New[int]()
	if _, ok := dc.TryRecv(); ok {
		t.Fatal("expected empty TryRecv")
	}
	dc.Send(42)
	if v, ok := dc.TryRecv(); !ok || v != 42 {
		t.Fatalf("expected 42, got %v", v)
	}
}

func TestRecvWithTimeout(t *testing.T) {
	dc := New[int]()
	_, ok := dc.RecvWithTimeout(50 * time.Millisecond)
	if ok {
		t.Fatal("expected timeout false")
	}
}

func TestRecvWithContext(t *testing.T) {
	dc := New[int]()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, ok := dc.RecvWithContext(ctx)
	if ok {
		t.Fatal("expected context cancel false")
	}
}

func TestRange(t *testing.T) {
	dc := New[int]()
	go func() {
		for i := 0; i < 3; i++ {
			dc.Send(i)
		}
		dc.Close()
	}()

	count := 0
	for v := range dc.Range() {
		if v < 0 || v > 2 {
			t.Fatalf("unexpected value: %v", v)
		}
		count++
	}
	if count != 3 {
		t.Fatalf("expected 3 values, got %d", count)
	}
}

func TestRecvBatch(t *testing.T) {
	dc := New[int]()

	go func() {
		for i := range 100 {
			dc.Send(i)
			time.Sleep(1 * time.Millisecond)
		}
		dc.Close()
	}()

	total := 0
	for {
		batch, ok := dc.RecvBatch()
		if !ok {
			break
		}
		fmt.Printf("Received batch: %v\n", batch)
		total += len(batch)
		time.Sleep(10 * time.Millisecond) // simulate processing time
	}

	if total != 100 {
		t.Fatalf("Expected to receive 100 items, got %d", total)
	}
}

// ---------- Benchmarks ----------

func BenchmarkDynChan(b *testing.B) {
	dc := New[int]()
	go func() {
		b.ResetTimer()
		for i := 0; b.Loop(); i++ {
			dc.Send(i)
		}
		dc.Close()
	}()

	for {
		_, ok := dc.Recv()
		if !ok {
			break
		}
	}
}

func BenchmarkNativeChan(b *testing.B) {
	ch := make(chan int, 1024)
	go func() {
		b.ResetTimer()
		for i := 0; b.Loop(); i++ {
			ch <- i
		}
		close(ch)
	}()

	for range ch {
	}
}

func BenchmarkDynChan_OneFastProducerOneSlowConsumer(b *testing.B) {
	dc := New[int]()

	// Slow consumer goroutine
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			_, ok := dc.Recv()
			if !ok {
				break
			}
			time.Sleep(10 * time.Microsecond) // simulate slow processing
		}
	}()

	b.ResetTimer()
	// Fast producer
	for i := 0; b.Loop(); i++ {
		dc.Send(i)
	}

	dc.Close()
	<-done
}

func BenchmarkNativeChan_OneFastProducerOneSlowConsumer(b *testing.B) {
	ch := make(chan int, 1024)

	// Slow consumer goroutine
	done := make(chan struct{})
	go func() {
		for v := range ch {
			_ = v
			time.Sleep(10 * time.Microsecond) // simulate slow processing
		}
		close(done)
	}()

	b.ResetTimer()
	// Fast producer
	for i := 0; b.Loop(); i++ {
		ch <- i
	}

	close(ch)
	<-done
}

// Benchmark: 1 fast producer, 1 slow consumer for DynChan
func BenchmarkDynChan_1FastProd1SlowCons(b *testing.B) {
	dc := New[int]()

	// Slow consumer goroutine
	done := make(chan struct{})
	go func() {
		for {
			v, ok := dc.Recv()
			if !ok {
				break
			}
			_ = v
			time.Sleep(10 * time.Microsecond) // simulate slow consumer
		}
		close(done)
	}()

	b.ResetTimer()
	// Fast producer
	for i := 0; i < b.N; i++ {
		dc.Send(i)
	}

	dc.Close()
	<-done
}

// Benchmark: 1 fast producer, 1 slow consumer for native channel
func BenchmarkNativeChan_1FastProd1SlowCons(b *testing.B) {
	ch := make(chan int, 1024) // buffered channel

	// Slow consumer goroutine
	done := make(chan struct{})
	go func() {
		for v := range ch {
			_ = v
			time.Sleep(10 * time.Microsecond) // simulate slow consumer
		}
		close(done)
	}()

	b.ResetTimer()
	// Fast producer
	for i := 0; i < b.N; i++ {
		ch <- i
	}

	close(ch)
	<-done
}

func BenchmarkDynChan_RecvBatch(b *testing.B) {
	dc := New[int]()

	// Slow consumer goroutine
	done := make(chan struct{})
	go func() {
		for {
			v, ok := dc.RecvBatch()
			if !ok {
				break
			}
			fmt.Println(v)
			time.Sleep(10000 * time.Microsecond) // simulate slow consumer
		}
		close(done)
	}()

	// Fast producer
	for i := 0; b.Loop(); i++ {
		dc.Send(i)
		time.Sleep(1 * time.Microsecond) // simulate fast producer
	}

	dc.Close()
	<-done
}
