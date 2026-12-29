package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func retry(
	ctx context.Context,
	maxAttempts int,
	delay time.Duration,
	operation func(context.Context) error,
) error {

	if maxAttempts <= 0 {
		return errors.New("invalid attempt count")
	}

	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {

		if err := ctx.Err(); err != nil {
			return err
		}

		lastErr = operation(ctx)

		if lastErr == nil {

			fmt.Printf(
				"Attempt %d succeeded\n",
				attempt,
			)

			return nil
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		fmt.Printf(
			"Attempt %d failed: %v\n",
			attempt,
			lastErr,
		)

		if attempt == maxAttempts {
			break
		}

		timer := time.NewTimer(delay)

		select {

		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()

		case <-timer.C:
		}
	}

	return fmt.Errorf(
		"operation failed after %d attempts: %w",
		maxAttempts,
		lastErr,
	)
}

func main() {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	calls := 0

	operation := func(ctx context.Context) error {

		if err := ctx.Err(); err != nil {
			return err
		}

		calls++

		if calls < 3 {
			return errors.New(
				"temporary service failure",
			)
		}

		return nil
	}

	err := retry(
		ctx,
		3,
		time.Second,
		operation,
	)

	if err != nil {

		fmt.Println("Error:", err)

		return
	}

	fmt.Println("Operation completed successfully")
}
