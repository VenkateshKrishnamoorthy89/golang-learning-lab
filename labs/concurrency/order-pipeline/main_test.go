package main

import (
	"slices"
	"testing"
)

func TestOrderPipeline(t *testing.T) {
	input := generateOrders(
		Order{ID: 1, Quantity: 0, UnitPrice: 100},
		Order{ID: 2, Quantity: 1, UnitPrice: -100},
		Order{ID: 3, Quantity: 1, UnitPrice: 49999},
		Order{ID: 4, Quantity: 2, UnitPrice: 25000},
	)
	output := calculateTax(applyDiscount(calculateSubtotal(validateOrders(input))))
	var got []Order
	for order := range output {
		got = append(got, order)
	}
	want := []Order{
		{ID: 3, Quantity: 1, UnitPrice: 49999, Subtotal: 49999, Tax: 6500, Total: 56499},
		{ID: 4, Quantity: 2, UnitPrice: 25000, Subtotal: 50000, Discount: 5000, Tax: 5850, Total: 50850},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v; want %+v", got, want)
	}
}
