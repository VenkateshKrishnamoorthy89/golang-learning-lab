package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Repository layer
func findEmployee(
	ctx context.Context,
	delay time.Duration,
) (string, error) {

	fmt.Println("Repository: Fetching employee...")

	timer := time.NewTimer(delay)

	defer timer.Stop()

	select {

	case <-ctx.Done():

		fmt.Println(
			"Repository: Operation stopped:",
			ctx.Err(),
		)

		return "", ctx.Err()

	case <-timer.C:

		return "Employee: John", nil
	}
}

// Service layer
func getEmployee(
	ctx context.Context,
	delay time.Duration,
) (string, error) {

	fmt.Println("Service: Processing request")

	return findEmployee(ctx, delay)
}

// Handler layer
func employeeHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	fmt.Println("\nHandler: Request received")

	// Default processing delay
	delaySeconds := 5

	// Read optional query parameter
	delayParam := r.URL.Query().Get("delay")

	if delayParam != "" {

		value, err := strconv.Atoi(delayParam)

		if err != nil || value < 0 || value > 60 {

			http.Error(
				w,
				"Delay must be between 0 and 60 seconds",
				http.StatusBadRequest,
			)

			return
		}

		delaySeconds = value
	}

	// Server-controlled request timeout
	ctx, cancel := context.WithTimeout(
		r.Context(),
		3*time.Second,
	)

	defer cancel()

	employee, err := getEmployee(
		ctx,
		time.Duration(delaySeconds)*time.Second,
	)

	if err != nil {

		// Client disconnected
		if r.Context().Err() != nil {

			fmt.Println(
				"Handler: Client request cancelled",
			)

			return
		}

		if errors.Is(err, context.DeadlineExceeded) {

			fmt.Println("Handler: Request timed out")

			http.Error(
				w,
				"Employee service timed out",
				http.StatusGatewayTimeout,
			)

			return
		}

		if errors.Is(err, context.Canceled) {

			http.Error(
				w,
				"Operation cancelled",
				http.StatusServiceUnavailable,
			)

			return
		}

		http.Error(
			w,
			"Internal server error",
			http.StatusInternalServerError,
		)

		return
	}

	fmt.Fprintln(w, employee)

	fmt.Println("Handler: Response sent")
}

func main() {

	http.HandleFunc(
		"GET /employee",
		employeeHandler,
	)

	fmt.Println("Server started on port 8080")

	log.Fatal(
		http.ListenAndServe("127.0.0.1:8080", nil),
	)
}
