package usecase

import (
	"fmt"

	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/domain/repository"
)

// AircraftModelUsecase defines the business logic for aircraft models
type AircraftModelUsecase interface {
	CreateAircraftModel(aircraft *entity.AircraftModel) error
	GetAircraftModelByID(id int) (*entity.AircraftModel, error)
	GetAircraftModelByCode(code string) (*entity.AircraftModel, error)
	GetAllAircraftModels() ([]*entity.AircraftModel, error)
	UpdateAircraftModel(aircraft *entity.AircraftModel) error
	DeleteAircraftModel(id int) error
}

type aircraftModelUsecase struct {
	aircraftRepo repository.AircraftModelRepository
}

// NewAircraftModelUsecase creates a new instance of AircraftModelUsecase
func NewAircraftModelUsecase(aircraftRepo repository.AircraftModelRepository) AircraftModelUsecase {
	return &aircraftModelUsecase{
		aircraftRepo: aircraftRepo,
	}
}

func (u *aircraftModelUsecase) CreateAircraftModel(aircraft *entity.AircraftModel) error {
	if aircraft.Code == "" {
		return fmt.Errorf("aircraft code is required")
	}
	if aircraft.Name == "" {
		return fmt.Errorf("aircraft name is required")
	}

	// Check if code already exists
	existing, _ := u.aircraftRepo.GetByCode(aircraft.Code)
	if existing != nil {
		return fmt.Errorf("aircraft model with code %s already exists", aircraft.Code)
	}

	return u.aircraftRepo.Create(aircraft)
}

func (u *aircraftModelUsecase) GetAircraftModelByID(id int) (*entity.AircraftModel, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid aircraft model ID")
	}
	return u.aircraftRepo.GetByID(id)
}

func (u *aircraftModelUsecase) GetAircraftModelByCode(code string) (*entity.AircraftModel, error) {
	if code == "" {
		return nil, fmt.Errorf("aircraft code is required")
	}
	return u.aircraftRepo.GetByCode(code)
}

func (u *aircraftModelUsecase) GetAllAircraftModels() ([]*entity.AircraftModel, error) {
	return u.aircraftRepo.GetAll()
}

func (u *aircraftModelUsecase) UpdateAircraftModel(aircraft *entity.AircraftModel) error {
	if aircraft.ID <= 0 {
		return fmt.Errorf("invalid aircraft model ID")
	}
	if aircraft.Code == "" {
		return fmt.Errorf("aircraft code is required")
	}
	if aircraft.Name == "" {
		return fmt.Errorf("aircraft name is required")
	}

	// Check if aircraft exists
	existing, err := u.aircraftRepo.GetByID(aircraft.ID)
	if err != nil {
		return fmt.Errorf("aircraft model not found: %w", err)
	}

	// Check if code is being changed and if new code already exists
	if existing.Code != aircraft.Code {
		codeExists, _ := u.aircraftRepo.GetByCode(aircraft.Code)
		if codeExists != nil {
			return fmt.Errorf("aircraft model with code %s already exists", aircraft.Code)
		}
	}

	return u.aircraftRepo.Update(aircraft)
}

func (u *aircraftModelUsecase) DeleteAircraftModel(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid aircraft model ID")
	}

	// Check if aircraft exists
	_, err := u.aircraftRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("aircraft model not found: %w", err)
	}

	return u.aircraftRepo.Delete(id)
}
