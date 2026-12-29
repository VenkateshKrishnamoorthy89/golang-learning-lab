package main

import "fmt"

type Employee struct {
	Name string
}

func main() {

	var employee *Employee = nil

	var data any = employee

	fmt.Println("Pointer is nil:", employee == nil)

	fmt.Println("Interface is nil:", data == nil)

	fmt.Printf("Interface type: %T\n", data)

	fmt.Printf("Interface value: %v\n", data)
}
