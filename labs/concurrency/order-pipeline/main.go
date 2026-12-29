package main

import (
	"fmt"
	"time"
)

type Order struct {
	ID        int
	Product   string
	Quantity  int
	UnitPrice int64
	Subtotal  int64
	Discount  int64
	Tax       int64
	Total     int64
}

// Convert cents to a display string
func money(cents int64) string {

	return fmt.Sprintf(
		"$%d.%02d",
		cents/100,
		cents%100,
	)
}

// Stage 1: Generate orders
func generateOrders(orders ...Order) <-chan Order {

	out := make(chan Order)

	go func() {

		defer close(out)

		for _, order := range orders {
			out <- order
		}
	}()

	return out
}

// Stage 2: Validate orders
func validateOrders(input <-chan Order) <-chan Order {

	out := make(chan Order)

	go func() {

		defer close(out)

		for order := range input {

			if order.Quantity <= 0 ||
				order.UnitPrice <= 0 {

				fmt.Printf(
					"Order %d rejected: Invalid order\n",
					order.ID,
				)

				continue
			}

			fmt.Printf(
				"Order %d validated\n",
				order.ID,
			)

			out <- order
		}
	}()

	return out
}

// Stage 3: Calculate subtotal
func calculateSubtotal(input <-chan Order) <-chan Order {

	out := make(chan Order)

	go func() {

		defer close(out)

		for order := range input {

			order.Subtotal =
				int64(order.Quantity) * order.UnitPrice

			out <- order
		}
	}()

	return out
}

// Stage 4: Apply discount
func applyDiscount(input <-chan Order) <-chan Order {

	out := make(chan Order)

	go func() {

		defer close(out)

		for order := range input {

			// $500 = 50000 cents
			if order.Subtotal >= 50000 {

				order.Discount =
					(order.Subtotal*10 + 50) / 100
			}

			out <- order
		}
	}()

	return out
}

// Stage 5: Calculate tax and final amount
func calculateTax(input <-chan Order) <-chan Order {

	out := make(chan Order)

	go func() {

		defer close(out)

		for order := range input {

			taxableAmount :=
				order.Subtotal - order.Discount

			order.Tax =
				(taxableAmount*13 + 50) / 100

			order.Total =
				taxableAmount + order.Tax

			out <- order
		}
	}()

	return out
}

func main() {

	startTime := time.Now()

	orders := generateOrders(

		Order{
			ID:        1,
			Product:   "Laptop",
			Quantity:  1,
			UnitPrice: 120000,
		},

		Order{
			ID:        2,
			Product:   "Headphones",
			Quantity:  2,
			UnitPrice: 7500,
		},

		Order{
			ID:        3,
			Product:   "Monitor",
			Quantity:  2,
			UnitPrice: 30000,
		},

		Order{
			ID:        4,
			Product:   "Keyboard",
			Quantity:  -1,
			UnitPrice: 5000,
		},
	)

	// Connect pipeline stages
	validOrders := validateOrders(orders)

	subtotalOrders := calculateSubtotal(validOrders)

	discountedOrders := applyDiscount(subtotalOrders)

	finalOrders := calculateTax(discountedOrders)

	processedCount := 0
	var totalRevenue int64

	// Stage 6: Consume processed orders
	for order := range finalOrders {

		fmt.Println("\n------------------------")

		fmt.Println("Order ID:", order.ID)
		fmt.Println("Product:", order.Product)
		fmt.Println("Quantity:", order.Quantity)
		fmt.Println("Unit Price:", money(order.UnitPrice))
		fmt.Println("Subtotal:", money(order.Subtotal))
		fmt.Println("Discount:", money(order.Discount))
		fmt.Println("Tax:", money(order.Tax))
		fmt.Println("Final Total:", money(order.Total))

		processedCount++

		totalRevenue += order.Total
	}

	fmt.Println("\n========================")

	fmt.Println("Orders processed:", processedCount)

	fmt.Println(
		"Total amount collected:",
		money(totalRevenue),
	)

	fmt.Println(
		"Execution time:",
		time.Since(startTime),
	)
}
