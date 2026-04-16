package booking

type Booking struct {
	ID      string `json:"id"`
	UserID  string `json:"userId"`
	MovieID string `json:"movieId"`
	SeatID  string `json:"seatId"`
	Status  string `json:"status"`
}

type BookingStore interface {
	Book(b Booking) error
	ListBookings(movieID string) []Booking
}
