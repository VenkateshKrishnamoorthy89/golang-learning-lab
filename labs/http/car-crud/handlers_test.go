package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestCarCRUD(t *testing.T) {
	originalCars, originalNextID := cars, nextID
	cars, nextID = []Car{}, 1
	t.Cleanup(func() { cars, nextID = originalCars, originalNextID })

	created := requestCar(t, http.MethodPost, "/cars", `{"brand":"Honda","model":"Civic","year":"2003"}`, http.StatusCreated)
	var car Car
	if err := json.Unmarshal(created.Body.Bytes(), &car); err != nil || car.ID != 1 || car.Model != "Civic" {
		t.Fatalf("unexpected create response: %s", created.Body)
	}

	item := "/cars?id=" + strconv.Itoa(car.ID)
	requestCar(t, http.MethodGet, item, "", http.StatusOK)
	requestCar(t, http.MethodPut, item, `{"brand":"Honda","model":"Accord","year":"2004"}`, http.StatusOK)

	list := requestCar(t, http.MethodGet, "/cars", "", http.StatusOK)
	var got []Car
	want := Car{ID: car.ID, Brand: "Honda", Model: "Accord", Year: "2004"}
	if err := json.Unmarshal(list.Body.Bytes(), &got); err != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("unexpected list response: %s", list.Body)
	}

	requestCar(t, http.MethodDelete, item, "", http.StatusOK)
	requestCar(t, http.MethodGet, item, "", http.StatusNotFound)
}

func TestCarInvalidRequests(t *testing.T) {
	requestCar(t, http.MethodPost, "/cars", "{", http.StatusBadRequest)
	requestCar(t, http.MethodPut, "/cars?id=1", "{", http.StatusBadRequest)
	requestCar(t, http.MethodGet, "/cars?id=invalid", "", http.StatusNotFound)
	requestCar(t, http.MethodPatch, "/cars", "", http.StatusMethodNotAllowed)
}

func requestCar(t *testing.T, method, path, body string, wantStatus int) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	carsHandler(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
	if recorder.Code != wantStatus {
		t.Fatalf("%s %s: status %d; want %d; body %s", method, path, recorder.Code, wantStatus, recorder.Body)
	}
	return recorder
}
