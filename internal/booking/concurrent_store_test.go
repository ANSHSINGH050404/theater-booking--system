package booking

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentStore_Book(t *testing.T) {
	store := NewConcurrentStore()
	const numConcurrentBookings = 100
	const movieID = "movie-1"
	const seatID = "seat-X"

	var wg sync.WaitGroup
	wg.Add(numConcurrentBookings)

	successCount := 0
	var mu sync.Mutex

	for i := 0; i < numConcurrentBookings; i++ {
		go func(id int) {
			defer wg.Done()
			err := store.Book(Booking{
				ID:      fmt.Sprintf("b-%d", id),
				UserID:  fmt.Sprintf("u-%d", id),
				MovieID: movieID,
				SeatID:  seatID,
			})
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf("Expected exactly 1 successful booking, got %d", successCount)
	}

	bookings := store.ListBookings(movieID)
	if len(bookings) != 1 {
		t.Errorf("Expected 1 booking in store, got %d", len(bookings))
	}
}

func TestConcurrentStore_MultipleSeats(t *testing.T) {
	store := NewConcurrentStore()
	const numSeats = 50
	const movieID = "movie-1"

	var wg sync.WaitGroup
	wg.Add(numSeats)

	for i := 0; i < numSeats; i++ {
		go func(id int) {
			defer wg.Done()
			store.Book(Booking{
				ID:      fmt.Sprintf("b-%d", id),
				UserID:  fmt.Sprintf("u-%d", id),
				MovieID: movieID,
				SeatID:  fmt.Sprintf("seat-%d", id),
			})
		}(i)
	}

	wg.Wait()

	bookings := store.ListBookings(movieID)
	if len(bookings) != numSeats {
		t.Errorf("Expected %d bookings in store, got %d", numSeats, len(bookings))
	}
}
