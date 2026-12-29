package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func carsHandler(w http.ResponseWriter, r *http.Request) {
	carsMu.Lock()
	defer carsMu.Unlock()

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		getCars(w, r)
	case http.MethodPost:
		createCar(w, r)
	case http.MethodPut:
		updateCar(w, r)
	case http.MethodDelete:
		deleteCar(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getCars(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")

	if idParam == "" {
		json.NewEncoder(w).Encode(cars)
		return
	}

	id, _ := strconv.Atoi(idParam)

	for _, car := range cars {
		if car.ID == id {
			json.NewEncoder(w).Encode(car)
			return
		}
	}

	http.Error(w, "Car not found", http.StatusNotFound)
}

func createCar(w http.ResponseWriter, r *http.Request) {
	var car Car

	err := json.NewDecoder(r.Body).Decode(&car)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	car.ID = nextID
	nextID++

	cars = append(cars, car)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(car)
}

func updateCar(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idParam)

	var updatedCar Car

	err := json.NewDecoder(r.Body).Decode(&updatedCar)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	for index, car := range cars {
		if car.ID == id {
			updatedCar.ID = car.ID
			cars[index] = updatedCar
			json.NewEncoder(w).Encode(updatedCar)
			return
		}
	}

	http.Error(w, "Car not found", http.StatusNotFound)
}

func deleteCar(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idParam)

	for index, car := range cars {
		if car.ID == id {
			cars = append(cars[:index], cars[index+1:]...)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Car deleted successfully",
			})
			return
		}
	}

	http.Error(w, "Car not found", http.StatusNotFound)
}
