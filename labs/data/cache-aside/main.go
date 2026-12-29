package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type Employee struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	Salary     int    `json:"salary"`
}

var db *sql.DB
var redisClient *redis.Client
var ctx = context.Background()

func connectPostgres() {

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		panic("DATABASE_URL is required")
	}

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Connected to PostgreSQL")
}

func connectRedis() {
	redisClient = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		panic(err)
	}

	fmt.Println("Connected to Redis")
}

func getEmployeesFromDB() ([]Employee, error) {
	fmt.Println("Fetching from PostgreSQL...")

	rows, err := db.Query("SELECT id, name, department, salary FROM employees ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []Employee

	for rows.Next() {
		var emp Employee

		err := rows.Scan(&emp.ID, &emp.Name, &emp.Department, &emp.Salary)
		if err != nil {
			return nil, err
		}

		employees = append(employees, emp)
	}

	return employees, nil
}

func getEmployeesHandler(w http.ResponseWriter, r *http.Request) {
	cacheKey := "employees"

	cachedData, err := redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		fmt.Println("Returning from Redis cache")

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(cachedData))
		return
	}

	employees, err := getEmployeesFromDB()
	if err != nil {
		http.Error(w, "Failed to fetch employees", http.StatusInternalServerError)
		return
	}

	jsonData, err := json.Marshal(employees)
	if err != nil {
		http.Error(w, "Failed to convert employees to JSON", http.StatusInternalServerError)
		return
	}

	redisClient.Set(ctx, cacheKey, jsonData, 60*time.Second)

	fmt.Println("Saved PostgreSQL data into Redis cache")

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func addEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}

	var emp Employee

	err := json.NewDecoder(r.Body).Decode(&emp)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err = db.QueryRow(
		"INSERT INTO employees(name, department, salary) VALUES($1, $2, $3) RETURNING id",
		emp.Name,
		emp.Department,
		emp.Salary,
	).Scan(&emp.ID)

	if err != nil {
		http.Error(w, "Failed to insert employee", http.StatusInternalServerError)
		return
	}

	redisClient.Del(ctx, "employees")

	fmt.Println("Employee inserted into PostgreSQL")
	fmt.Println("Redis cache invalidated")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(emp)
}

func main() {
	connectPostgres()
	connectRedis()

	http.HandleFunc("/employees", getEmployeesHandler)
	http.HandleFunc("/employee", addEmployeeHandler)

	fmt.Println("Server running on port 8080")
	http.ListenAndServe("127.0.0.1:8080", nil)
}
