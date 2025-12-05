package usecase

import (
	"fmt"

	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/domain/repository"
)

// SeatAttributeUsecase defines the business logic for seat attributes
type SeatAttributeUsecase interface {
	CreateSeatAttribute(attribute *entity.SeatAttribute) error
	GetSeatAttributeByID(id int) (*entity.SeatAttribute, error)
	GetSeatAttributesByAircraftID(aircraftID int) ([]*entity.SeatAttribute, error)
	GetSeatAttributeBySeat(aircraftID int, row, number string) (*entity.SeatAttribute, error)
	GetAllSeatAttributes() ([]*entity.SeatAttribute, error)
	UpdateSeatAttribute(attribute *entity.SeatAttribute) error
	DeleteSeatAttribute(id int) error
}

type seatAttributeUsecase struct {
	attributeRepo repository.SeatAttributeRepository
	aircraftRepo  repository.AircraftModelRepository
}

// NewSeatAttributeUsecase creates a new instance of SeatAttributeUsecase
func NewSeatAttributeUsecase(attributeRepo repository.SeatAttributeRepository, aircraftRepo repository.AircraftModelRepository) SeatAttributeUsecase {
	return &seatAttributeUsecase{
		attributeRepo: attributeRepo,
		aircraftRepo:  aircraftRepo,
	}
}

func (u *seatAttributeUsecase) CreateSeatAttribute(attribute *entity.SeatAttribute) error {
	if attribute.AircraftID <= 0 {
		return fmt.Errorf("aircraft ID is required")
	}
	if attribute.SeatRow == "" {
		return fmt.Errorf("seat row is required")
	}
	if attribute.SeatNumber == "" {
		return fmt.Errorf("seat number is required")
	}

	// Verify aircraft exists
	_, err := u.aircraftRepo.GetByID(attribute.AircraftID)
	if err != nil {
		return fmt.Errorf("aircraft model not found: %w", err)
	}

	// Check if seat already exists
	existing, _ := u.attributeRepo.GetBySeat(attribute.AircraftID, attribute.SeatRow, attribute.SeatNumber)
	if existing != nil {
		return fmt.Errorf("seat attribute for %s%s already exists", attribute.SeatRow, attribute.SeatNumber)
	}

	return u.attributeRepo.Create(attribute)
}

func (u *seatAttributeUsecase) GetSeatAttributeByID(id int) (*entity.SeatAttribute, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid seat attribute ID")
	}
	return u.attributeRepo.GetByID(id)
}

func (u *seatAttributeUsecase) GetSeatAttributesByAircraftID(aircraftID int) ([]*entity.SeatAttribute, error) {
	if aircraftID <= 0 {
		return nil, fmt.Errorf("invalid aircraft ID")
	}
	return u.attributeRepo.GetByAircraftID(aircraftID)
}

func (u *seatAttributeUsecase) GetSeatAttributeBySeat(aircraftID int, row, number string) (*entity.SeatAttribute, error) {
	if aircraftID <= 0 {
		return nil, fmt.Errorf("invalid aircraft ID")
	}
	if row == "" || number == "" {
		return nil, fmt.Errorf("seat row and number are required")
	}
	return u.attributeRepo.GetBySeat(aircraftID, row, number)
}

func (u *seatAttributeUsecase) GetAllSeatAttributes() ([]*entity.SeatAttribute, error) {
	return u.attributeRepo.GetAll()
}

func (u *seatAttributeUsecase) UpdateSeatAttribute(attribute *entity.SeatAttribute) error {
	if attribute.ID <= 0 {
		return fmt.Errorf("invalid seat attribute ID")
	}
	if attribute.AircraftID <= 0 {
		return fmt.Errorf("aircraft ID is required")
	}
	if attribute.SeatRow == "" {
		return fmt.Errorf("seat row is required")
	}
	if attribute.SeatNumber == "" {
		return fmt.Errorf("seat number is required")
	}

	// Verify aircraft exists
	_, err := u.aircraftRepo.GetByID(attribute.AircraftID)
	if err != nil {
		return fmt.Errorf("aircraft model not found: %w", err)
	}

	// Check if seat attribute exists
	existing, err := u.attributeRepo.GetByID(attribute.ID)
	if err != nil {
		return fmt.Errorf("seat attribute not found: %w", err)
	}

	// Check if seat position is being changed and if new position already exists
	if existing.SeatRow != attribute.SeatRow || existing.SeatNumber != attribute.SeatNumber {
		seatExists, _ := u.attributeRepo.GetBySeat(attribute.AircraftID, attribute.SeatRow, attribute.SeatNumber)
		if seatExists != nil && seatExists.ID != attribute.ID {
			return fmt.Errorf("seat attribute for %s%s already exists", attribute.SeatRow, attribute.SeatNumber)
		}
	}

	return u.attributeRepo.Update(attribute)
}

func (u *seatAttributeUsecase) DeleteSeatAttribute(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid seat attribute ID")
	}

	// Check if seat attribute exists
	_, err := u.attributeRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("seat attribute not found: %w", err)
	}

	return u.attributeRepo.Delete(id)
}

