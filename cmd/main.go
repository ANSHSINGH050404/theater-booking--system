package main

import (
	"booking-system/internal/booking"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
)

func main() {
	store := booking.NewConcurrentStore()
	service := booking.NewService(store)

	// API: List Bookings
	http.HandleFunc("/api/bookings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			movieID := r.URL.Query().Get("movieID")
			bookings := service.ListBookings(movieID)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(bookings)
		} else if r.Method == http.MethodPost {
			var b booking.Booking
			if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := service.Book(b); err != nil {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusCreated)
		}
	})

	// Serve Frontend
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join("web", "index.html"))
			return
		}
		http.NotFound(w, r)
	})

	port := ":8080"
	fmt.Printf("Server starting on http://localhost%s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}
