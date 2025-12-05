package entity

import "time"

// SeatClassification represents classification rules for the rule engine
// (e.g., "Zone 1 is paid", "Row 1–3 extra legroom")
type SeatClassification struct {
	ID          int       `json:"id" db:"id"`
	AircraftID  int       `json:"aircraft_id" db:"aircraft_id"`
	SeatGroupID *int      `json:"seat_group_id,omitempty" db:"seat_group_id"`
	RuleType    string    `json:"rule_type" db:"rule_type"` // e.g., "paid", "extra_legroom", "restricted"
	RuleValue   string    `json:"rule_value" db:"rule_value"` // e.g., "Zone 1", "Row 1-3"
	Description string    `json:"description" db:"description"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

