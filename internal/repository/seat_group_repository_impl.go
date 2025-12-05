package repository

import (
	"time"

	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/domain/repository"

	"github.com/jmoiron/sqlx"
)

type seatGroupRepository struct {
	db *sqlx.DB
}

// NewSeatGroupRepository creates a new instance of SeatGroupRepository
func NewSeatGroupRepository(db *sqlx.DB) repository.SeatGroupRepository {
	return &seatGroupRepository{db: db}
}

func (r *seatGroupRepository) Create(group *entity.SeatGroup) error {
	query := `
		INSERT INTO seat_groups (aircraft_id, name, code, description, created_at, updated_at)
		VALUES (:aircraft_id, :name, :code, :description, :created_at, :updated_at);
		SELECT SCOPE_IDENTITY() AS id;
	`

	now := time.Now()
	group.CreatedAt = now
	group.UpdatedAt = now

	rows, err := r.db.NamedQuery(query, group)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&group.ID); err != nil {
			return err
		}
	}

	return nil
}

func (r *seatGroupRepository) GetByID(id int) (*entity.SeatGroup, error) {
	var group entity.SeatGroup
	query := `SELECT * FROM seat_groups WHERE id = @p1`

	err := r.db.Get(&group, query, id)
	if err != nil {
		return nil, err
	}

	return &group, nil
}

func (r *seatGroupRepository) GetByAircraftID(aircraftID int) ([]*entity.SeatGroup, error) {
	var groups []*entity.SeatGroup
	query := `SELECT * FROM seat_groups WHERE aircraft_id = @p1 ORDER BY code`

	err := r.db.Select(&groups, query, aircraftID)
	if err != nil {
		return nil, err
	}

	return groups, nil
}

func (r *seatGroupRepository) GetAll() ([]*entity.SeatGroup, error) {
	var groups []*entity.SeatGroup
	query := `SELECT * FROM seat_groups ORDER BY aircraft_id, code`

	err := r.db.Select(&groups, query)
	if err != nil {
		return nil, err
	}

	return groups, nil
}

func (r *seatGroupRepository) Update(group *entity.SeatGroup) error {
	query := `
		UPDATE seat_groups 
		SET aircraft_id = :aircraft_id, name = :name, code = :code, 
		    description = :description, updated_at = :updated_at
		WHERE id = :id
	`

	group.UpdatedAt = time.Now()

	_, err := r.db.NamedExec(query, group)
	return err
}

func (r *seatGroupRepository) Delete(id int) error {
	query := `DELETE FROM seat_groups WHERE id = @p1`

	_, err := r.db.Exec(query, id)
	return err
}
