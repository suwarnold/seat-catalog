package repository

import "seat-catalog/internal/domain/entity"

// SeatClassificationRepository defines the interface for seat classification data operations
type SeatClassificationRepository interface {
	Create(classification *entity.SeatClassification) error
	GetByID(id int) (*entity.SeatClassification, error)
	GetByAircraftID(aircraftID int) ([]*entity.SeatClassification, error)
	GetActiveByAircraftID(aircraftID int) ([]*entity.SeatClassification, error)
	GetAll() ([]*entity.SeatClassification, error)
	Update(classification *entity.SeatClassification) error
	Delete(id int) error
}

