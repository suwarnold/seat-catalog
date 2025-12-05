package usecase

import (
	"fmt"

	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/domain/repository"
)

// SeatClassificationUsecase defines the business logic for seat classifications
type SeatClassificationUsecase interface {
	CreateSeatClassification(classification *entity.SeatClassification) error
	GetSeatClassificationByID(id int) (*entity.SeatClassification, error)
	GetSeatClassificationsByAircraftID(aircraftID int) ([]*entity.SeatClassification, error)
	GetActiveSeatClassificationsByAircraftID(aircraftID int) ([]*entity.SeatClassification, error)
	GetAllSeatClassifications() ([]*entity.SeatClassification, error)
	UpdateSeatClassification(classification *entity.SeatClassification) error
	DeleteSeatClassification(id int) error
}

type seatClassificationUsecase struct {
	classificationRepo repository.SeatClassificationRepository
	aircraftRepo       repository.AircraftModelRepository
	groupRepo          repository.SeatGroupRepository
}

// NewSeatClassificationUsecase creates a new instance of SeatClassificationUsecase
func NewSeatClassificationUsecase(
	classificationRepo repository.SeatClassificationRepository,
	aircraftRepo repository.AircraftModelRepository,
	groupRepo repository.SeatGroupRepository,
) SeatClassificationUsecase {
	return &seatClassificationUsecase{
		classificationRepo: classificationRepo,
		aircraftRepo:       aircraftRepo,
		groupRepo:          groupRepo,
	}
}

func (u *seatClassificationUsecase) CreateSeatClassification(classification *entity.SeatClassification) error {
	if classification.AircraftID <= 0 {
		return fmt.Errorf("aircraft ID is required")
	}
	if classification.RuleType == "" {
		return fmt.Errorf("rule type is required")
	}
	if classification.RuleValue == "" {
		return fmt.Errorf("rule value is required")
	}

	// Verify aircraft exists
	_, err := u.aircraftRepo.GetByID(classification.AircraftID)
	if err != nil {
		return fmt.Errorf("aircraft model not found: %w", err)
	}

	// Verify seat group exists if provided
	if classification.SeatGroupID != nil {
		_, err := u.groupRepo.GetByID(*classification.SeatGroupID)
		if err != nil {
			return fmt.Errorf("seat group not found: %w", err)
		}
	}

	return u.classificationRepo.Create(classification)
}

func (u *seatClassificationUsecase) GetSeatClassificationByID(id int) (*entity.SeatClassification, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid seat classification ID")
	}
	return u.classificationRepo.GetByID(id)
}

func (u *seatClassificationUsecase) GetSeatClassificationsByAircraftID(aircraftID int) ([]*entity.SeatClassification, error) {
	if aircraftID <= 0 {
		return nil, fmt.Errorf("invalid aircraft ID")
	}
	return u.classificationRepo.GetByAircraftID(aircraftID)
}

func (u *seatClassificationUsecase) GetActiveSeatClassificationsByAircraftID(aircraftID int) ([]*entity.SeatClassification, error) {
	if aircraftID <= 0 {
		return nil, fmt.Errorf("invalid aircraft ID")
	}
	return u.classificationRepo.GetActiveByAircraftID(aircraftID)
}

func (u *seatClassificationUsecase) GetAllSeatClassifications() ([]*entity.SeatClassification, error) {
	return u.classificationRepo.GetAll()
}

func (u *seatClassificationUsecase) UpdateSeatClassification(classification *entity.SeatClassification) error {
	if classification.ID <= 0 {
		return fmt.Errorf("invalid seat classification ID")
	}
	if classification.AircraftID <= 0 {
		return fmt.Errorf("aircraft ID is required")
	}
	if classification.RuleType == "" {
		return fmt.Errorf("rule type is required")
	}
	if classification.RuleValue == "" {
		return fmt.Errorf("rule value is required")
	}

	// Verify aircraft exists
	_, err := u.aircraftRepo.GetByID(classification.AircraftID)
	if err != nil {
		return fmt.Errorf("aircraft model not found: %w", err)
	}

	// Verify seat group exists if provided
	if classification.SeatGroupID != nil {
		_, err := u.groupRepo.GetByID(*classification.SeatGroupID)
		if err != nil {
			return fmt.Errorf("seat group not found: %w", err)
		}
	}

	// Check if classification exists
	_, err = u.classificationRepo.GetByID(classification.ID)
	if err != nil {
		return fmt.Errorf("seat classification not found: %w", err)
	}

	return u.classificationRepo.Update(classification)
}

func (u *seatClassificationUsecase) DeleteSeatClassification(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid seat classification ID")
	}

	// Check if classification exists
	_, err := u.classificationRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("seat classification not found: %w", err)
	}

	return u.classificationRepo.Delete(id)
}

