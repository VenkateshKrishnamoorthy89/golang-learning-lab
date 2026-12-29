package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/cars", carsHandler)

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe("127.0.0.1:8080", nil)
}
