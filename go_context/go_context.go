package main

// Implement example using context for cancellation and timeout

import (
	"context"
	"fmt"
	"time"
)

func main() {
	timeout := 4 * time.Second
	// Create a context with a timeout of 2 seconds
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	fmt.Printf("Context will timeout in %v\n", timeout)

	go func() {
		select {
		case <-ctx.Done():
			fmt.Println("Goroutine: Context timed out or cancelled:", ctx.Err())
			return
		case <-time.After(3 * time.Second):
			fmt.Println("Goroutine: Completed work")
		}

	}()
	ctx.Done()
	timeCancel := 5 * time.Second
	time.Sleep(timeCancel)
	fmt.Printf("Main: Slept for %v\n", timeCancel)
	fmt.Println("Main: Exiting")
}
