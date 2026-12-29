package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryOutcomes(t *testing.T) {
	transient := errors.New("temporary error")
	for _, tc := range []struct {
		name      string
		succeedAt int
		wantCalls int
		wantErr   error
	}{
		{"eventual success", 3, 3, nil},
		{"attempts exhausted", 0, 3, transient},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := retry(t.Context(), 3, 0, func(context.Context) error {
				calls++
				if calls == tc.succeedAt {
					return nil
				}
				return transient
			})
			if calls != tc.wantCalls || !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %d calls and %v; want %d calls and %v", calls, err, tc.wantCalls, tc.wantErr)
			}
		})
	}
}

func TestRetryStopsAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	err := retry(ctx, 3, time.Hour, func(context.Context) error {
		calls++
		cancel()
		return errors.New("temporary error")
	})
	if calls != 1 || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %d calls and %v; want one call and cancellation", calls, err)
	}
}
