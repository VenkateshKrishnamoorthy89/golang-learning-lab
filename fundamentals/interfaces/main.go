package main

import "fmt"

//Code reusability using Interfaces

type Printable interface {
	Print()
}

type Car2 struct {
	Brand string
}

func (c Car2) Print() {
	fmt.Println("Car brand:", c.Brand)
}

type Bike struct {
	Brand string
}

func (b Bike) Print() {
	fmt.Println("Bike brand:", b.Brand)
}

func PrintAnything(p Printable) {
	p.Print()
}

func main() {
	car := Car2{"Ford"}
	bike := Bike{"Yamaha"}

	PrintAnything(car)
	PrintAnything(bike)
}
