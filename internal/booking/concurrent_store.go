package booking

import (
	"errors"
	"sync"
)

type ConcurrentStore struct {
	bookings map[string]Booking
	mu       sync.RWMutex
}

func NewConcurrentStore() *ConcurrentStore {
	return &ConcurrentStore{
		bookings: make(map[string]Booking),
	}
}

func (cs *ConcurrentStore) Book(b Booking) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	// Using SeatID as the key to prevent double booking of the same seat
	if _, exists := cs.bookings[b.SeatID]; exists {
		return errors.New("seat already booked")
	}

	cs.bookings[b.SeatID] = b
	return nil
}

func (cs *ConcurrentStore) ListBookings(movieID string) []Booking {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	var result []Booking
	for _, booking := range cs.bookings {
		if booking.MovieID == movieID {
			result = append(result, booking)
		}
	}
	return result
}
