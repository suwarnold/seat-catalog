package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/domain/repository"
)

type seatAttributeRepository struct {
	db *sqlx.DB
}

// NewSeatAttributeRepository creates a new instance of SeatAttributeRepository
func NewSeatAttributeRepository(db *sqlx.DB) repository.SeatAttributeRepository {
	return &seatAttributeRepository{db: db}
}

func (r *seatAttributeRepository) Create(attribute *entity.SeatAttribute) error {
	query := `
		INSERT INTO seat_attributes (aircraft_id, seat_row, seat_number, is_window, is_aisle, 
		                             extra_legroom, is_blocked, has_bassinet, created_at, updated_at)
		VALUES (:aircraft_id, :seat_row, :seat_number, :is_window, :is_aisle, 
		        :extra_legroom, :is_blocked, :has_bassinet, :created_at, :updated_at);
		SELECT SCOPE_IDENTITY() AS id;
	`
	
	now := time.Now()
	attribute.CreatedAt = now
	attribute.UpdatedAt = now

	rows, err := r.db.NamedQuery(query, attribute)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&attribute.ID); err != nil {
			return err
		}
	}

	return nil
}

func (r *seatAttributeRepository) GetByID(id int) (*entity.SeatAttribute, error) {
	var attribute entity.SeatAttribute
	query := `SELECT * FROM seat_attributes WHERE id = @p1`
	
	err := r.db.Get(&attribute, query, id)
	if err != nil {
		return nil, err
	}
	
	return &attribute, nil
}

func (r *seatAttributeRepository) GetByAircraftID(aircraftID int) ([]*entity.SeatAttribute, error) {
	var attributes []*entity.SeatAttribute
	query := `SELECT * FROM seat_attributes WHERE aircraft_id = @p1 ORDER BY seat_row, seat_number`
	
	err := r.db.Select(&attributes, query, aircraftID)
	if err != nil {
		return nil, err
	}
	
	return attributes, nil
}

func (r *seatAttributeRepository) GetBySeat(aircraftID int, row, number string) (*entity.SeatAttribute, error) {
	var attribute entity.SeatAttribute
	query := `SELECT * FROM seat_attributes WHERE aircraft_id = @p1 AND seat_row = @p2 AND seat_number = @p3`
	
	err := r.db.Get(&attribute, query, aircraftID, row, number)
	if err != nil {
		return nil, err
	}
	
	return &attribute, nil
}

func (r *seatAttributeRepository) GetAll() ([]*entity.SeatAttribute, error) {
	var attributes []*entity.SeatAttribute
	query := `SELECT * FROM seat_attributes ORDER BY aircraft_id, seat_row, seat_number`
	
	err := r.db.Select(&attributes, query)
	if err != nil {
		return nil, err
	}
	
	return attributes, nil
}

func (r *seatAttributeRepository) Update(attribute *entity.SeatAttribute) error {
	query := `
		UPDATE seat_attributes 
		SET aircraft_id = :aircraft_id, seat_row = :seat_row, seat_number = :seat_number,
		    is_window = :is_window, is_aisle = :is_aisle, extra_legroom = :extra_legroom,
		    is_blocked = :is_blocked, has_bassinet = :has_bassinet, updated_at = :updated_at
		WHERE id = :id
	`
	
	attribute.UpdatedAt = time.Now()
	
	_, err := r.db.NamedExec(query, attribute)
	return err
}

func (r *seatAttributeRepository) Delete(id int) error {
	query := `DELETE FROM seat_attributes WHERE id = @p1`
	
	_, err := r.db.Exec(query, id)
	return err
}

