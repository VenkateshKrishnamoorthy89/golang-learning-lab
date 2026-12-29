//Parallel microservice calls using errgroup

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
)

type Product struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Inventory struct {
	Stock int `json:"stock"`
}

type Review struct {
	Rating float64 `json:"rating"`
}

type ProductDetails struct {
	Product   Product   `json:"product"`
	Inventory Inventory `json:"inventory"`
	Review    Review    `json:"review"`
}

// Simulate a cancellable external service call
func simulateService(
	ctx context.Context,
	name string,
	delay time.Duration,
	shouldFail bool,
) error {

	fmt.Println(name, "started")

	timer := time.NewTimer(delay)

	defer timer.Stop()

	select {

	case <-ctx.Done():

		fmt.Println(
			name,
			"cancelled:",
			ctx.Err(),
		)

		return ctx.Err()

	case <-timer.C:

		if shouldFail {

			fmt.Println(name, "failed")

			return fmt.Errorf(
				"%s unavailable",
				name,
			)
		}

		fmt.Println(name, "completed")

		return nil
	}
}

// Product Service
func getProduct(
	ctx context.Context,
) (Product, error) {

	err := simulateService(
		ctx,
		"Product Service",
		time.Second,
		false,
	)

	if err != nil {

		return Product{}, err
	}

	return Product{
		Name:  "Laptop",
		Price: 1200,
	}, nil
}

// Inventory Service
func getInventory(
	ctx context.Context,
	shouldFail bool,
) (Inventory, error) {

	err := simulateService(
		ctx,
		"Inventory Service",
		2*time.Second,
		shouldFail,
	)

	if err != nil {

		return Inventory{}, err
	}

	return Inventory{
		Stock: 25,
	}, nil
}

// Review Service
func getReview(
	ctx context.Context,
	delay time.Duration,
) (Review, error) {

	err := simulateService(
		ctx,
		"Review Service",
		delay,
		false,
	)

	if err != nil {

		return Review{}, err
	}

	return Review{
		Rating: 4.5,
	}, nil
}

// Aggregation Service
func getProductDetails(
	ctx context.Context,
	productService func(context.Context) (Product, error),
	inventoryService func(context.Context) (Inventory, error),
	reviewService func(context.Context) (Review, error),
) (ProductDetails, error) {

	g, groupCtx := errgroup.WithContext(ctx)

	var product Product

	var inventory Inventory

	var review Review

	g.Go(func() error {

		var err error

		product, err = productService(groupCtx)

		return err
	})

	g.Go(func() error {

		var err error

		inventory, err = inventoryService(groupCtx)

		return err
	})

	g.Go(func() error {

		var err error

		review, err = reviewService(groupCtx)

		return err
	})

	if err := g.Wait(); err != nil {

		return ProductDetails{}, err
	}

	return ProductDetails{
		Product:   product,
		Inventory: inventory,
		Review:    review,
	}, nil
}

// REST API Handler
func productDetailsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	startTime := time.Now()

	defer func() {

		fmt.Println(
			"Request execution time:",
			time.Since(startTime),
		)
	}()

	failInventory :=
		r.URL.Query().Get("fail") == "true"

	reviewDelay := 3 * time.Second

	if r.URL.Query().Get("slow") == "true" {

		reviewDelay = 10 * time.Second
	}

	// Global request timeout
	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)

	defer cancel()

	details, err := getProductDetails(
		ctx,
		getProduct,
		func(ctx context.Context) (Inventory, error) {
			return getInventory(ctx, failInventory)
		},
		func(ctx context.Context) (Review, error) {
			return getReview(ctx, reviewDelay)
		},
	)

	if err != nil {

		if r.Context().Err() != nil {

			fmt.Println("Client request cancelled")

			return
		}

		if errors.Is(
			err,
			context.DeadlineExceeded,
		) {

			http.Error(
				w,
				"Product details request timed out",
				http.StatusGatewayTimeout,
			)

			return
		}

		fmt.Println("Aggregation error:", err)

		http.Error(
			w,
			"Unable to retrieve product details",
			http.StatusBadGateway,
		)

		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	if err := json.NewEncoder(w).Encode(details); err != nil {

		log.Println("Response encoding error:", err)
	}
}

func main() {

	http.HandleFunc(
		"GET /product-details",
		productDetailsHandler,
	)

	fmt.Println("Server started on port 8080")

	log.Fatal(
		http.ListenAndServe("127.0.0.1:8080", nil),
	)
}
