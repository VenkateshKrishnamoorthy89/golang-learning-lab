package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"time"
)

// Incorrect implementation
func leakyHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	ctx, cancel := context.WithTimeout(
		r.Context(),
		time.Second,
	)

	defer cancel()

	result := make(chan string)

	go func() {

		fmt.Println("Leaky worker: Started")

		time.Sleep(3 * time.Second)

		fmt.Println("Leaky worker: Sending result")

		// Blocks if the handler has already returned
		result <- "Employee: John"

		fmt.Println("Leaky worker: Completed")
	}()

	select {

	case data := <-result:

		fmt.Fprintln(w, data)

	case <-ctx.Done():

		http.Error(
			w,
			"Request timed out",
			http.StatusGatewayTimeout,
		)
	}
}

// Correct implementation
func safeHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	ctx, cancel := context.WithTimeout(
		r.Context(),
		time.Second,
	)

	defer cancel()

	result := make(chan string)

	go func() {

		defer fmt.Println("Safe worker: Terminated")

		fmt.Println("Safe worker: Started")

		timer := time.NewTimer(3 * time.Second)

		defer timer.Stop()

		select {

		case <-ctx.Done():

			fmt.Println("Safe worker: Cancelled")

			return

		case <-timer.C:
		}

		select {

		case <-ctx.Done():

			return

		case result <- "Employee: John":
		}
	}()

	select {

	case data := <-result:

		fmt.Fprintln(w, data)

	case <-ctx.Done():

		http.Error(
			w,
			"Request timed out",
			http.StatusGatewayTimeout,
		)
	}
}

// Monitoring endpoint
func statsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	response := map[string]int{
		"goroutines": runtime.NumGoroutine(),
	}

	json.NewEncoder(w).Encode(response)
}

func main() {

	http.HandleFunc("GET /leaky", leakyHandler)

	http.HandleFunc("GET /safe", safeHandler)

	http.HandleFunc("GET /stats", statsHandler)

	fmt.Println("Server started on port 8080")

	log.Fatal(
		http.ListenAndServe("127.0.0.1:8080", nil),
	)
}
