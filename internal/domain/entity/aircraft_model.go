package entity

import "time"

// AircraftModel represents an aircraft model (e.g., A320, B737, ATR72)
type AircraftModel struct {
	ID          int       `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	Name        string    `json:"name" db:"name"`
	Manufacturer string   `json:"manufacturer" db:"manufacturer"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

