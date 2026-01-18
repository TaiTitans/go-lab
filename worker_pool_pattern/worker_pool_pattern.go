package main

import (
	"fmt"
	"sync"
	"time"
)

// Give a 100 tasks to a pool of 5 workers to process them concurrently
func worker(id int, tasks <-chan int, wg *sync.WaitGroup, result chan<- int) {
	defer wg.Done()
	for i := range tasks {
		fmt.Printf("Worker %d processing task %d\n", id, i)
		time.Sleep(time.Second)
		result <- i * 2
	}
}

func main() {
	numWorkers := 5
	numTasks := 100
	tasks := make(chan int, numTasks)
	result := make(chan int, numTasks)
	var wg sync.WaitGroup
	// Start workers
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, tasks, &wg, result)
	}
	// Start producing tasks
	go func() {
		for i := 1; i <= numTasks; i++ {
			tasks <- i
		}
		close(tasks)
	}()
	// Wait for all workers to finish
	wg.Wait()
	close(result)
	// Collect results
	for res := range result {
		fmt.Println("Result:", res)
	}
}
