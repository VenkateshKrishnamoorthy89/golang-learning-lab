package main

import (
	"errors"
	"fmt"
)

type PaymentProcessor interface {
	Pay(amount int64) error
}

type CreditCardPayment struct{}

func (c CreditCardPayment) Pay(amount int64) error {

	fmt.Printf(
		"Credit card payment: $%d.%02d\n",
		amount/100, amount%100,
	)

	return nil
}

type PayPalPayment struct{}

func (p PayPalPayment) Pay(amount int64) error {

	fmt.Printf(
		"PayPal payment: $%d.%02d\n",
		amount/100, amount%100,
	)

	return nil
}

type PaymentService struct {
	processor PaymentProcessor
}

func NewPaymentService(
	processor PaymentProcessor,
) *PaymentService {

	return &PaymentService{
		processor: processor,
	}
}

func (s *PaymentService) ProcessPayment(
	amount int64,
) error {

	if amount <= 0 {
		return errors.New(
			"payment amount must be positive",
		)
	}

	return s.processor.Pay(amount)
}

func main() {

	creditCardService := NewPaymentService(
		CreditCardPayment{},
	)

	paypalService := NewPaymentService(
		PayPalPayment{},
	)

	if err := creditCardService.ProcessPayment(10000); err != nil {
		fmt.Println("Error:", err)
	}

	if err := paypalService.ProcessPayment(25000); err != nil {
		fmt.Println("Error:", err)
	}

	err := creditCardService.ProcessPayment(-5000)

	if err != nil {
		fmt.Println("Error:", err)
	}
}
