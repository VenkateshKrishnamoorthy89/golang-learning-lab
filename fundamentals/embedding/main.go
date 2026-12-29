package main

import "fmt"

//Embedded Structs example demonstrating composition in Go

type Vehicle struct {
	Brand string
	Year  string
}

func (v Vehicle) DisplayBasicInfo() {
	fmt.Println("Brand:", v.Brand)
	fmt.Println("Year :", v.Year)
}

type CarSt struct {
	Vehicle
	Model string
}

func main() {
	car := CarSt{
		Vehicle: Vehicle{
			Brand: "Ford",
			Year:  "1992",
		},
		Model: "Mustang",
	}

	car.DisplayBasicInfo()
	fmt.Println("Model:", car.Model)
}
