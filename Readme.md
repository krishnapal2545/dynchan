# DynChan

<p align="center">
  <img src="logo.png" alt="Dynchan Logo" width="200"/>
</p>

**DynChan** is a high-performance, dynamic Go channel library with unbounded buffer support. It adapts its internal capacity based on system RAM and type size, providing fast asynchronous communication between producers and consumers.  

---

## Features

- Dynamic, unbounded buffer for high-throughput use cases.  
- Automatic memory-aware **HighWatermark** calculation.  
- Optional **ThrottleDelay** to prevent excessive memory usage.  
- Safe for single or multiple producers/consumers.  
- Warnings for heavy value types; info for pointer usage.  
- Supports Linux, macOS, and Windows.  

---

## Installation

```bash
go get github.com/krishnapal2545/dynchan
```

## Usage

### Basic Example

```go
    package main

    import (
        "fmt"
        "github.com/krishnapal2545/dynchan"
    )

    func main() {
        dc := dynchan.New[int]()
        go func() {
            for i := 0; i < 5; i++ {
                dc.Send(i)
            }
            dc.Close()
        }()

        for {
            v, ok := dc.Recv()
            if !ok {
                break
            }
            fmt.Println("Recv:", v)
        }
    }
```

#### Heavy Structs

By Value (Warning)

```go
    type Heavy struct {
        Data [1024]byte
    }

    dc := dynchan.New[Heavy]() // Warning printed
```

By Pointer (Recommended)

```go
    dc := dynchan.New[*Heavy]() // Info printed
    h := &Heavy{}
    dc.Send(h)
    v, _ := dc.Recv()
    fmt.Println("Recv Heavy pointer:", v)
```

HighWatermark & ThrottleDelay Options

```go
    dc := dynchan.New[int](dynchan.Options{
        HighWatermark: 1_000_000,        // max items before throttling
        ThrottleDelay: 50 * time.Microsecond, // optional small delay
    })
```

### Multiple Consumers Example

```go
    numConsumers := 3
    totalItems := 100_000
    dc := dynchan.New[int]()

    var wg sync.WaitGroup
    wg.Add(numConsumers)

    // Producer
    go func() {
        for i := 0; i < totalItems; i++ {
            dc.Send(i)
        }
        dc.Close()
    }()

    // Consumers
    for i := 0; i < numConsumers; i++ {
        go func(id int) {
            defer wg.Done()
            for {
                v, ok := dc.Recv()
                if !ok {
                    return
                }
                fmt.Println("Consumer", id, "Recv:", v)
            }
        }(i)
    }

    wg.Wait()
```

## Benchmark Results

We tested **DynChan** against Go’s **native channels** under various scenarios.  

---

### 1️⃣ Pure Throughput

- **Setup**: Single producer and consumer, both running as fast as possible.  

| Implementation | ns/op       | B/op | allocs/op |
|----------------|------------|------|-----------|
| DynChan         | 53.77      | 52   | 0         |
| Native channel  | 61.50      | 0    | 0         |

**Observation**:  
- DynChan is slightly faster in raw throughput but allocates a few bytes for slice management.  
- Native channel uses preallocated buffers and incurs zero allocations.

---

### 2️⃣ One Fast Producer, One Slow Consumer

- **Setup**: Producer sends 1,000,000 items; consumer sleeps 10 µs per item.  

| Implementation | ns/op       | B/op | allocs/op |
|----------------|------------|------|-----------|
| DynChan         | 634,071    | 32   | 0         |
| Native channel  | 645,763    | 0    | 0         |

**Observation**:  
- DynChan handles dynamic buffering and prevents blocking efficiently.  
- Native channel has slightly lower memory usage but may block if buffer is full.

---

### 3️⃣ Alternate Slow Consumer Benchmark

| Implementation | ns/op       | B/op | allocs/op |
|----------------|------------|------|-----------|
| DynChan_1FastProd1SlowCons | 612,886  | 39   | 0         |
| NativeChan_1FastProd1SlowCons | 648,348  | 0    | 0         |

**Observation**:  
- DynChan maintains high throughput even with a slow consumer.  
- Small memory allocations come from slice management and GC zeroing.  

---

### ✅ Key Takeaways

1. **DynChan Advantages**  
   - Dynamic buffer grows automatically for fast-producer / slow-consumer scenarios.  
   - Warnings for heavy value types; pointers recommended.  
   - Safe for multiple producers and consumers.  

2. **Native Channel Advantages**  
   - Zero allocations for bounded buffers.  
   - Slightly lower latency in pure throughput scenarios.  

3. **Use DynChan** when:  
   - Producer speed is variable or can temporarily outpace consumer.  
   - You want memory-aware dynamic buffering.  

4. **Use native channels** when:  
   - Buffer size can be fixed.  
   - Producer/consumer speeds are roughly matched.  



### Notes

- Designed for fast producers / slow consumers scenarios.

- Internally uses slices and sync.Cond to safely handle dynamic growth.

- Logging warns for heavy value types (>64 bytes); pointers are recommended.

- Memory-aware defaults allow large buffers without crashing on small RAM systems.


# License

MIT License