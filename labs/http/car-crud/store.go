package main

import "sync"

var carsMu sync.Mutex

var cars = []Car{
	{1, "Ford", "Mustang", "1992"},
	{2, "Honda", "Civic", "2003"},
}

var nextID = 3
