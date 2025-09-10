package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/krishnapal2545/dynchan"
)

func main() {
	dc := dynchan.New[int]()
	numConsumers := 3
	totalItems := 100_000

	start := time.Now()
	fmt.Println("Start time:", start)

	var wg sync.WaitGroup
	wg.Add(numConsumers)

	// Producer: fast but with tiny delay
	go func() {
		for i := 1; i <= totalItems; i++ {
			dc.Send(i)
		}
		dc.Close()
		fmt.Println("Producer done sending")
	}()

	// Multiple consumers
	for c := 1; c <= numConsumers; c++ {
		go func(id int) {
			defer wg.Done()
			for {
				v, ok := dc.Recv()
				if !ok {
					fmt.Printf("Consumer %d finished\n", id)
					return
				}
				fmt.Printf("Consumer %d consumed: %d | Current DynChan length: %d | Current Buffer Length: %d\n", id, v, dc.Len(), dc.BufLen())
				time.Sleep(10 * time.Microsecond)
			}
		}(c)
	}

	// Wait for all consumers to finish
	wg.Wait()
	end := time.Now()
	fmt.Println("End time:", end)
	fmt.Println("Total processing time:", end.Sub(start))
}
