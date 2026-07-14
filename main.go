package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

type Response struct {
	Result float64 `json:"result"`
}

func calculate(w http.ResponseWriter, r *http.Request) {

	op := r.URL.Query().Get("op")
	aStr := r.URL.Query().Get("a")
	bStr := r.URL.Query().Get("b")

	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		http.Error(w, "Invalid first number", http.StatusBadRequest)
		return
	}

	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		http.Error(w, "Invalid second number", http.StatusBadRequest)
		return
	}

	var result float64

	switch op {
	case "add":
		result = a + b

	case "sub":
		result = a - b

	case "mul":
		result = a * b

	case "div":
		if b == 0 {
			http.Error(w, "Cannot divide by zero", http.StatusBadRequest)
			return
		}
		result = a / b

	default:
		http.Error(w, "Invalid operation", http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(Response{Result: result})
}

func main() {

	http.HandleFunc("/calculate", calculate)

	log.Println("Server started at :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}