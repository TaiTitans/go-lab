package main

// Implement a fan-in fan-out pattern
// One input -> multiple workers -> to result channel

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int, result chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(time.Second)
		// Worker calculates the result and sends it to the result channel
		result <- job * 2
	}
}

func main() {
	numWorkers := 3
	numJobs := 50
	jobs := make(chan int, numJobs)
	result := make(chan int, numJobs)
	var wg sync.WaitGroup

	// Fan-out: Start workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(i, jobs, result, &wg)
	}

	// Producer: Send jobs to the jobs channel
	go func() {
		for i := 0; i < numJobs; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	// Wait for all workers to finish their jobs, then close the result channel
	go func() {
		for i := 0; i < numJobs; i++ {
			result <- i * 2
		}
		wg.Wait()
		close(result)
	}()

	wg.Wait()
	// Fan-in: Collect all results from the result channel
	fmt.Println("Collecting results...")
	for res := range result {
		fmt.Printf("Got result: %d\n", res)
	}
	fmt.Println("All jobs completed.")
}
