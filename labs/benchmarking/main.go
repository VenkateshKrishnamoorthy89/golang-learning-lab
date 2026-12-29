package main

import (
	"fmt"
	"strings"
)

func UsingConcatenation() string {

	result := ""

	for i := 0; i < 1000; i++ {

		result += "Golang "
	}

	return result
}

func UsingBuilder() string {

	var builder strings.Builder

	for i := 0; i < 1000; i++ {

		builder.WriteString("Golang ")
	}

	return builder.String()
}

func main() {

	result1 := UsingConcatenation()

	result2 := UsingBuilder()

	fmt.Println("Concatenation length:", len(result1))

	fmt.Println("Builder length:", len(result2))

	fmt.Println("Results are equal:", result1 == result2)
}
