package repository

import "seat-catalog/internal/domain/entity"

// AircraftModelRepository defines the interface for aircraft model data operations
type AircraftModelRepository interface {
	Create(aircraft *entity.AircraftModel) error
	GetByID(id int) (*entity.AircraftModel, error)
	GetByCode(code string) (*entity.AircraftModel, error)
	GetAll() ([]*entity.AircraftModel, error)
	Update(aircraft *entity.AircraftModel) error
	Delete(id int) error
}

