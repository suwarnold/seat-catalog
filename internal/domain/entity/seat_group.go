package entity

import "time"

// SeatGroup represents a seat group/zone (e.g., Exit Row, Front Zone, Premium Zone)
type SeatGroup struct {
	ID          int       `json:"id" db:"id"`
	AircraftID  int       `json:"aircraft_id" db:"aircraft_id"`
	Name        string    `json:"name" db:"name"`
	Code        string    `json:"code" db:"code"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

