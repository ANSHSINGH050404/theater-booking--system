# Booking Concurrency System

A Go-based movie theater booking system designed to demonstrate safe concurrency handling. This project features a robust backend store that prevents double-booking of seats and a modern, interactive web frontend.

## Features

- **Concurrent Booking Protection:** Uses `sync.RWMutex` to ensure seat assignments are atomic and thread-safe.
- **Interactive Seat Map:** A responsive Tailwind CSS-powered frontend for visual seat selection.
- **Real-time Updates:** Frontend polling to reflect the current state of bookings across multiple clients.
- **Clean Architecture:** Separated domain logic, concurrent storage implementations, and web handlers.

## Project Structure

- `cmd/main.go`: Entry point that initializes the server and API handlers.
- `internal/booking/`: Core business logic and storage interfaces.
    - `concurrent_store.go`: Thread-safe implementation of the booking store.
    - `service.go`: Application service layer.
    - `domain.go`: Data models and interfaces.
- `web/index.html`: The interactive frontend.

## Getting Started

### Prerequisites

- Go 1.25 or higher

### Installation & Running

1. **Clone the repository:**
   ```bash
   git clone <repository-url>
   cd booking-concurrency
   ```

2. **Run the server:**
   ```bash
   go run cmd/main.go
   ```

3. **Access the application:**
   Open [http://localhost:8080](http://localhost:8080) in your web browser.

## API Endpoints

- `GET /api/bookings?movieID=movie-1`: List all bookings for a specific movie.
- `POST /api/bookings`: Create a new booking.
  - Body: `{ "id": "string", "userId": "string", "movieId": "string", "seatId": "string", "status": "booked" }`

## Testing Concurrency

To see the concurrency protection in action, open the application in multiple browser tabs or windows. Attempting to book the same seat from different sessions will result in only one successful booking, while others receive a "seat already booked" error.
