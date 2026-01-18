package main

// Create counter run with many goroutines safely

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type SafeCounter struct {
	mu   sync.RWMutex
	data map[string]int
}

func (c *SafeCounter) Inc(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key]++
	return c.data[key]
}

func (c *SafeCounter) Value(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data[key]
}

func RandomString(n int) string {
	var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func main() {
	// Seed the random number generator to get different random numbers on each run.
	rand.Seed(time.Now().UnixNano())

	counter := SafeCounter{data: make(map[string]int)}
	numGoroutines := 1000
	keyToInc := "somekey"

	var wg sync.WaitGroup
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			newValue := counter.Inc(keyToInc)
			fmt.Printf("Incremented key '%s', new value is now: %d\n", keyToInc, newValue)
		}()
	}
	wg.Wait()

	// Using fmt.Println for synchronized output.
	fmt.Printf("Final Counter for '%s': %d\n", keyToInc, counter.Value(keyToInc))
}
