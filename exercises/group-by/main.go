package main

import "fmt"

type Employee struct {
	ID         int
	Name       string
	Department string
}

func groupByDepartment(
	employees []Employee,
) map[string][]string {

	result := make(map[string][]string)

	for _, employee := range employees {

		department := employee.Department

		result[department] = append(
			result[department],
			employee.Name,
		)
	}

	return result
}

func main() {

	employees := []Employee{
		{1, "John", "IT"},
		{2, "David", "HR"},
		{3, "Robert", "IT"},
		{4, "Michael", "Finance"},
		{5, "James", "HR"},
	}

	departments := groupByDepartment(employees)

	for department, names := range departments {

		fmt.Printf("%s: %v\n", department, names)
	}
}
