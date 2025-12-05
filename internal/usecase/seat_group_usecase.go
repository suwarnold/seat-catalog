package usecase

import (
	"fmt"

	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/domain/repository"
)

// SeatGroupUsecase defines the business logic for seat groups
type SeatGroupUsecase interface {
	CreateSeatGroup(group *entity.SeatGroup) error
	GetSeatGroupByID(id int) (*entity.SeatGroup, error)
	GetSeatGroupsByAircraftID(aircraftID int) ([]*entity.SeatGroup, error)
	GetAllSeatGroups() ([]*entity.SeatGroup, error)
	UpdateSeatGroup(group *entity.SeatGroup) error
	DeleteSeatGroup(id int) error
}

type seatGroupUsecase struct {
	groupRepo    repository.SeatGroupRepository
	aircraftRepo repository.AircraftModelRepository
}

// NewSeatGroupUsecase creates a new instance of SeatGroupUsecase
func NewSeatGroupUsecase(groupRepo repository.SeatGroupRepository, aircraftRepo repository.AircraftModelRepository) SeatGroupUsecase {
	return &seatGroupUsecase{
		groupRepo:    groupRepo,
		aircraftRepo: aircraftRepo,
	}
}

func (u *seatGroupUsecase) CreateSeatGroup(group *entity.SeatGroup) error {
	if group.AircraftID <= 0 {
		return fmt.Errorf("aircraft ID is required")
	}
	if group.Name == "" {
		return fmt.Errorf("seat group name is required")
	}
	if group.Code == "" {
		return fmt.Errorf("seat group code is required")
	}

	// Verify aircraft exists
	_, err := u.aircraftRepo.GetByID(group.AircraftID)
	if err != nil {
		return fmt.Errorf("aircraft model not found: %w", err)
	}

	return u.groupRepo.Create(group)
}

func (u *seatGroupUsecase) GetSeatGroupByID(id int) (*entity.SeatGroup, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid seat group ID")
	}
	return u.groupRepo.GetByID(id)
}

func (u *seatGroupUsecase) GetSeatGroupsByAircraftID(aircraftID int) ([]*entity.SeatGroup, error) {
	if aircraftID <= 0 {
		return nil, fmt.Errorf("invalid aircraft ID")
	}
	return u.groupRepo.GetByAircraftID(aircraftID)
}

func (u *seatGroupUsecase) GetAllSeatGroups() ([]*entity.SeatGroup, error) {
	return u.groupRepo.GetAll()
}

func (u *seatGroupUsecase) UpdateSeatGroup(group *entity.SeatGroup) error {
	if group.ID <= 0 {
		return fmt.Errorf("invalid seat group ID")
	}
	if group.AircraftID <= 0 {
		return fmt.Errorf("aircraft ID is required")
	}
	if group.Name == "" {
		return fmt.Errorf("seat group name is required")
	}
	if group.Code == "" {
		return fmt.Errorf("seat group code is required")
	}

	// Verify aircraft exists
	_, err := u.aircraftRepo.GetByID(group.AircraftID)
	if err != nil {
		return fmt.Errorf("aircraft model not found: %w", err)
	}

	// Check if seat group exists
	_, err = u.groupRepo.GetByID(group.ID)
	if err != nil {
		return fmt.Errorf("seat group not found: %w", err)
	}

	return u.groupRepo.Update(group)
}

func (u *seatGroupUsecase) DeleteSeatGroup(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid seat group ID")
	}

	// Check if seat group exists
	_, err := u.groupRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("seat group not found: %w", err)
	}

	return u.groupRepo.Delete(id)
}

