package booking

import "errors"

type MemoryStore struct {
	bookings map[string]Booking   // "1":"Booking{ID: "1", UserID: "u1", MovieID: "m1", SeatID: "s1", Status: "booked"}
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bookings: map[string]Booking{},
	}
}


func (s *MemoryStore) Book(b Booking) error {
	if _, exists := s.bookings[b.SeatID]; exists {
		return errors.New("seat already booked")
	}
	s.bookings[b.SeatID] = b
	return nil
}

func (s *MemoryStore) ListBookings(movieID string) []Booking {
	var result []Booking
	for _, booking := range s.bookings {
		if booking.MovieID == movieID {
			result = append(result, booking)
		}
	}
	return result
}
