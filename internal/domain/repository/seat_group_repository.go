package repository

import "seat-catalog/internal/domain/entity"

// SeatGroupRepository defines the interface for seat group data operations
type SeatGroupRepository interface {
	Create(group *entity.SeatGroup) error
	GetByID(id int) (*entity.SeatGroup, error)
	GetByAircraftID(aircraftID int) ([]*entity.SeatGroup, error)
	GetAll() ([]*entity.SeatGroup, error)
	Update(group *entity.SeatGroup) error
	Delete(id int) error
}

