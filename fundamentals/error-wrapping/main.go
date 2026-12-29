//Error propagation across layers example

package main

import (
	"errors"
	"fmt"
)

var ErrEmployeeNotFound = errors.New(
	"employee not found",
)

// Repository layer
func findEmployee(id int) (string, error) {

	if id != 1 {
		return "", ErrEmployeeNotFound
	}

	return "John", nil
}

// Service layer
func getEmployee(id int) (string, error) {

	employee, err := findEmployee(id)

	if err != nil {

		return "", fmt.Errorf(
			"failed to retrieve employee %d: %w",
			id,
			err,
		)
	}

	return employee, nil
}

// Handler layer
func main() {

	employee, err := getEmployee(5)

	if err != nil {

		fmt.Println("Error:", err)

		if errors.Is(err, ErrEmployeeNotFound) {

			fmt.Println("HTTP Status: 404 Not Found")

		} else {

			fmt.Println("HTTP Status: 500 Internal Server Error")
		}

		return
	}

	fmt.Println("Employee:", employee)
}
