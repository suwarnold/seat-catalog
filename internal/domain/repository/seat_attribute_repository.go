package repository

import "seat-catalog/internal/domain/entity"

// SeatAttributeRepository defines the interface for seat attribute data operations
type SeatAttributeRepository interface {
	Create(attribute *entity.SeatAttribute) error
	GetByID(id int) (*entity.SeatAttribute, error)
	GetByAircraftID(aircraftID int) ([]*entity.SeatAttribute, error)
	GetBySeat(aircraftID int, row, number string) (*entity.SeatAttribute, error)
	GetAll() ([]*entity.SeatAttribute, error)
	Update(attribute *entity.SeatAttribute) error
	Delete(id int) error
}

