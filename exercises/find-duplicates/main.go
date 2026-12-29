package main

import "fmt"

func findDuplicates(numbers []int) map[int]int {

	frequency := make(map[int]int)
	duplicates := make(map[int]int)

	for _, number := range numbers {
		frequency[number]++
	}

	for number, count := range frequency {

		if count > 1 {
			duplicates[number] = count
		}
	}

	return duplicates
}

func main() {

	numbers := []int{
		10, 20, 30, 20, 40, 10, 50, 20,
	}

	duplicates := findDuplicates(numbers)

	for number, count := range duplicates {

		fmt.Printf(
			"%d occurs %d times\n",
			number,
			count,
		)
	}
}
