package main

import "fmt"

// Custom type constraint
type Number interface {
	~int | ~int64 | ~float32 | ~float64
}

// Generic addition
func Add[T Number](a T, b T) T {
	return a + b
}

// Generic slice search
func Contains[T comparable](items []T, target T) bool {

	for _, item := range items {

		if item == target {
			return true
		}
	}

	return false
}

// Generic map value retrieval
func GetValue[K comparable, V any](
	items map[K]V,
	key K,
) (V, bool) {

	value, found := items[key]

	return value, found
}

func main() {

	// Generic addition
	fmt.Println("Integer addition:", Add(10, 20))

	fmt.Println("Float addition:", Add(10.5, 20.5))

	// Generic slice search
	numbers := []int{10, 20, 30, 40}

	names := []string{"John", "David", "Robert"}

	fmt.Println("Contains 30:", Contains(numbers, 30))

	fmt.Println("Contains David:", Contains(names, "David"))

	fmt.Println("Contains Peter:", Contains(names, "Peter"))

	// Generic map retrieval
	employees := map[int]string{
		1: "John",
		2: "David",
		3: "Robert",
	}

	value, found := GetValue(employees, 2)

	fmt.Println("Employee:", value)

	fmt.Println("Found:", found)
}
