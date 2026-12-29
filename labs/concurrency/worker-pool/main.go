package main

import (
	"fmt"
	"sync"
	"time"
)

type Result struct {
	WorkerID int
	JobID    int
	Value    int
}

func worker(
	id int,
	jobs <-chan int,
	results chan<- Result,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for job := range jobs {

		fmt.Printf(
			"Worker %d processing job %d\n",
			id, job,
		)

		time.Sleep(time.Second)

		results <- Result{
			WorkerID: id,
			JobID:    job,
			Value:    job * job,
		}
	}
}

func main() {

	const totalJobs = 10
	const totalWorkers = 3

	jobs := make(chan int, 3)
	results := make(chan Result)

	var wg sync.WaitGroup

	startTime := time.Now()

	// Start workers
	for i := 1; i <= totalWorkers; i++ {

		wg.Add(1)

		go worker(i, jobs, results, &wg)
	}

	// Submit jobs in a separate goroutine
	go func() {

		defer close(jobs)

		for j := 1; j <= totalJobs; j++ {

			jobs <- j
		}
	}()

	// Close results after all workers finish
	go func() {

		wg.Wait()

		close(results)
	}()

	// Collect results concurrently
	for result := range results {

		fmt.Printf(
			"Worker: %d | Job: %d | Result: %d\n",
			result.WorkerID,
			result.JobID,
			result.Value,
		)
	}

	fmt.Println(
		"Total execution time:",
		time.Since(startTime),
	)
}
