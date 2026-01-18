package main

// Have a goroutine producer and a goroutine consumer
// Stop if context timeout or close channel
// Use goroutine, context cancel, select, channel

import (
	"context"
	"fmt"
	"time"
)

func producer(ctx context.Context, ch chan<- int) {
	defer close(ch)
	i := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Producer stopped")
			return
		case ch <- i:
			fmt.Println("Produced", i)
			i++
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func consumer(ctx context.Context, ch <-chan int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Consumer stopped")
			return
		case v, ok := <-ch:
			if !ok {
				fmt.Println("Channel closed, consumer exiting")
				return
			}
			fmt.Println("Consumed", v)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	ch := make(chan int)
	go producer(ctx, ch)
	go consumer(ctx, ch)
	// Wait for context to be done
	<-ctx.Done()
	fmt.Println("Context done")
}
