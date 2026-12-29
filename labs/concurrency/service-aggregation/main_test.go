package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestGetProductDetails(t *testing.T) {
	product := Product{Name: "Laptop", Price: 1200}
	inventory := Inventory{Stock: 25}
	review := Review{Rating: 4.5}

	got, err := getProductDetails(t.Context(),
		func(context.Context) (Product, error) { return product, nil },
		func(context.Context) (Inventory, error) { return inventory, nil },
		func(context.Context) (Review, error) { return review, nil },
	)
	want := ProductDetails{Product: product, Inventory: inventory, Review: review}
	if err != nil || got != want {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestDependencyFailureCancelsSibling(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	unavailable := errors.New("inventory unavailable")
	var siblingErr error

	got, err := getProductDetails(ctx,
		func(context.Context) (Product, error) { return Product{}, nil },
		func(context.Context) (Inventory, error) { return Inventory{}, unavailable },
		func(ctx context.Context) (Review, error) {
			<-ctx.Done()
			siblingErr = ctx.Err()
			return Review{}, siblingErr
		},
	)
	if !errors.Is(err, unavailable) || got != (ProductDetails{}) {
		t.Fatalf("got %+v, %v; want empty result and dependency error", got, err)
	}
	if !errors.Is(siblingErr, context.Canceled) {
		t.Fatalf("sibling got %v; want cancellation", siblingErr)
	}
}

func TestGetProductDetailsContextErrors(t *testing.T) {
	t.Run("expired deadline", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
		defer cancel()
		checkContextError(t, ctx, context.DeadlineExceeded)
	})
	t.Run("canceled while aggregating", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		_, err := getProductDetails(ctx,
			func(ctx context.Context) (Product, error) {
				cancel()
				return Product{}, ctx.Err()
			},
			func(ctx context.Context) (Inventory, error) { return Inventory{}, ctx.Err() },
			func(ctx context.Context) (Review, error) { return Review{}, ctx.Err() },
		)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v; want cancellation", err)
		}
	})
}

func checkContextError(t *testing.T, ctx context.Context, want error) {
	t.Helper()
	_, err := getProductDetails(ctx,
		func(ctx context.Context) (Product, error) { return Product{}, ctx.Err() },
		func(ctx context.Context) (Inventory, error) { return Inventory{}, ctx.Err() },
		func(ctx context.Context) (Review, error) { return Review{}, ctx.Err() },
	)
	if !errors.Is(err, want) {
		t.Fatalf("got %v; want %v", err, want)
	}
}
