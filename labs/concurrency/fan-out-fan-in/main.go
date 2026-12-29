package main

import (
	"fmt"
	"sync"
	"time"
)

// Generate input data
func generate(numbers ...int) <-chan int {

	out := make(chan int)

	go func() {

		defer close(out)

		for _, number := range numbers {
			out <- number
		}
	}()

	return out
}

// Worker function - Fan-out
func square(
	workerID int,
	input <-chan int,
) <-chan int {

	out := make(chan int)

	go func() {

		defer close(out)

		for number := range input {

			fmt.Printf(
				"Worker %d processing %d\n",
				workerID,
				number,
			)

			time.Sleep(time.Second)

			out <- number * number
		}
	}()

	return out
}

// Merge multiple channels - Fan-in
func merge(channels ...<-chan int) <-chan int {

	var wg sync.WaitGroup

	out := make(chan int)

	forward := func(ch <-chan int) {

		defer wg.Done()

		for value := range ch {
			out <- value
		}
	}

	wg.Add(len(channels))

	for _, ch := range channels {
		go forward(ch)
	}

	// Close merged channel after all
	// forwarding goroutines finish
	go func() {

		wg.Wait()

		close(out)
	}()

	return out
}

func main() {

	startTime := time.Now()

	input := generate(
		1, 2, 3, 4, 5,
		6, 7, 8, 9, 10,
	)

	// Fan-out
	worker1 := square(1, input)
	worker2 := square(2, input)
	worker3 := square(3, input)

	// Fan-in
	results := merge(
		worker1,
		worker2,
		worker3,
	)

	// Consume merged results
	for result := range results {

		fmt.Println("Result:", result)
	}

	fmt.Println(
		"Total execution time:",
		time.Since(startTime),
	)
}
