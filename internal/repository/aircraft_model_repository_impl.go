package repository

import (
	"time"

	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/domain/repository"

	"github.com/jmoiron/sqlx"
)

type aircraftModelRepository struct {
	db *sqlx.DB
}

// NewAircraftModelRepository creates a new instance of AircraftModelRepository
func NewAircraftModelRepository(db *sqlx.DB) repository.AircraftModelRepository {
	return &aircraftModelRepository{db: db}
}

func (r *aircraftModelRepository) Create(aircraft *entity.AircraftModel) error {
	query := `
		INSERT INTO aircraft_models (code, name, manufacturer, description, created_at, updated_at)
		VALUES (:code, :name, :manufacturer, :description, :created_at, :updated_at);
		SELECT SCOPE_IDENTITY() AS id;
	`

	now := time.Now()
	aircraft.CreatedAt = now
	aircraft.UpdatedAt = now

	rows, err := r.db.NamedQuery(query, aircraft)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&aircraft.ID); err != nil {
			return err
		}
	}

	return nil
}

func (r *aircraftModelRepository) GetByID(id int) (*entity.AircraftModel, error) {
	var aircraft entity.AircraftModel
	query := `SELECT * FROM aircraft_models WHERE id = @p1`

	err := r.db.Get(&aircraft, query, id)
	if err != nil {
		return nil, err
	}

	return &aircraft, nil
}

func (r *aircraftModelRepository) GetByCode(code string) (*entity.AircraftModel, error) {
	var aircraft entity.AircraftModel
	query := `SELECT * FROM aircraft_models WHERE code = @p1`

	err := r.db.Get(&aircraft, query, code)
	if err != nil {
		return nil, err
	}

	return &aircraft, nil
}

func (r *aircraftModelRepository) GetAll() ([]*entity.AircraftModel, error) {
	var aircrafts []*entity.AircraftModel
	query := `SELECT * FROM aircraft_models ORDER BY code`

	err := r.db.Select(&aircrafts, query)
	if err != nil {
		return nil, err
	}

	return aircrafts, nil
}

func (r *aircraftModelRepository) Update(aircraft *entity.AircraftModel) error {
	query := `
		UPDATE aircraft_models 
		SET code = :code, name = :name, manufacturer = :manufacturer, 
		    description = :description, updated_at = :updated_at
		WHERE id = :id
	`

	aircraft.UpdatedAt = time.Now()

	_, err := r.db.NamedExec(query, aircraft)
	return err
}

func (r *aircraftModelRepository) Delete(id int) error {
	query := `DELETE FROM aircraft_models WHERE id = @p1`

	_, err := r.db.Exec(query, id)
	return err
}
