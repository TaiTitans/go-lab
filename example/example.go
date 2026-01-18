package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int, result chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(500 * time.Millisecond)
		result <- job * job
	}
}

func main() {
	const numJobs = 10
	const numWorkers = 3

	jobs := make(chan int, numJobs)
	result := make(chan int, numJobs)
	var wg sync.WaitGroup
	start := time.Now()
	// TODO: khởi động 3 worker
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(i, jobs, result, &wg)
	}

	// TODO: gửi 10 job vào channel
	for i := 0; i < numJobs; i++ {
		jobs <- i
	}
	close(jobs)
	go func() {
		wg.Wait()
		close(result)
	}()

	for r := range result {
		fmt.Println("Result:", r)
	}

	fmt.Println("All jobs completed in", time.Since(start))
}
