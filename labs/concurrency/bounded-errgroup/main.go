//Limiting concurrency using SetLimit()

package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {

	startTime := time.Now()

	var g errgroup.Group
	g.SetLimit(3)

	var activeWorkers atomic.Int32

	for i := 1; i <= 10; i++ {

		g.Go(func() error {

			active := activeWorkers.Add(1)

			defer activeWorkers.Add(-1)

			fmt.Printf(
				"Task %d started | Active workers: %d\n",
				i,
				active,
			)

			time.Sleep(time.Second)

			fmt.Printf(
				"Task %d completed\n",
				i,
			)

			return nil
		})
	}

	if err := g.Wait(); err != nil {

		fmt.Println("Error:", err)

	} else {

		fmt.Println("All tasks completed successfully")
	}

	fmt.Println(
		"Total execution time:",
		time.Since(startTime),
	)
}
