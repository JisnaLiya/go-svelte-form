package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type FormData struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func submitHandler(w http.ResponseWriter, r *http.Request) {
	// ✅ CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Content-Type", "application/json")

	// ✅ Handle preflight OPTIONS request
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Only allow POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse JSON body
	var data FormData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// ✅ Log form data in backend console
	fmt.Println("Name:", data.Name)
	fmt.Println("Email:", data.Email)

	// Respond with success message
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Form submitted successfully",
	})
}

func main() {
	http.HandleFunc("/submit", submitHandler)
	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
