package entity

import "time"

// SeatAttribute represents seat attributes (window, aisle, extra legroom, blocked, bassinet)
type SeatAttribute struct {
	ID          int       `json:"id" db:"id"`
	AircraftID  int       `json:"aircraft_id" db:"aircraft_id"`
	SeatRow     string    `json:"seat_row" db:"seat_row"`
	SeatNumber  string    `json:"seat_number" db:"seat_number"`
	IsWindow    bool      `json:"is_window" db:"is_window"`
	IsAisle     bool      `json:"is_aisle" db:"is_aisle"`
	ExtraLegroom bool     `json:"extra_legroom" db:"extra_legroom"`
	IsBlocked   bool      `json:"is_blocked" db:"is_blocked"`
	HasBassinet bool      `json:"has_bassinet" db:"has_bassinet"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

