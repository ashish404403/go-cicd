package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Message struct for JSON responses
type Message struct {
	Message string `json:"message"`
}

// Handles exact "/" route
func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { // exact match check
		notFoundHandler(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Message{Message: "hello world"})
}

// Custom 404 handler
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
    log.Printf("404 for %s", r.URL.Path)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(Message{Message: "Endpoint not found"})}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", helloHandler)

	fmt.Println("Server running at http://localhost:8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
