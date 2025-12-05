package repository

import (
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/domain/repository"
	"seat-catalog/pkg/database"
)

type seatClassificationRepository struct {
	db *sqlx.DB
}

// NewSeatClassificationRepository creates a new instance of SeatClassificationRepository
func NewSeatClassificationRepository(db *sqlx.DB) repository.SeatClassificationRepository {
	return &seatClassificationRepository{db: db}
}

func (r *seatClassificationRepository) Create(classification *entity.SeatClassification) error {
	query := `
		INSERT INTO seat_classifications (aircraft_id, seat_group_id, rule_type, rule_value, 
		                                  description, is_active, created_at, updated_at)
		VALUES (:aircraft_id, :seat_group_id, :rule_type, :rule_value, 
		        :description, :is_active, :created_at, :updated_at);
		SELECT SCOPE_IDENTITY() AS id;
	`
	
	now := time.Now()
	classification.CreatedAt = now
	classification.UpdatedAt = now

	rows, err := r.db.NamedQuery(query, map[string]interface{}{
		"aircraft_id":  classification.AircraftID,
		"seat_group_id": database.NullInt64(classification.SeatGroupID),
		"rule_type":     classification.RuleType,
		"rule_value":    classification.RuleValue,
		"description":   classification.Description,
		"is_active":     classification.IsActive,
		"created_at":    now,
		"updated_at":    now,
	})
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&classification.ID); err != nil {
			return err
		}
	}

	return nil
}

func (r *seatClassificationRepository) GetByID(id int) (*entity.SeatClassification, error) {
	var classification entity.SeatClassification
	query := `SELECT * FROM seat_classifications WHERE id = @p1`
	
	err := r.db.Get(&classification, query, id)
	if err != nil {
		return nil, err
	}
	
	// Handle nullable seat_group_id
	var seatGroupID sql.NullInt64
	err = r.db.Get(&seatGroupID, `SELECT seat_group_id FROM seat_classifications WHERE id = @p1`, id)
	if err == nil {
		classification.SeatGroupID = database.Int64Ptr(seatGroupID)
	}
	
	return &classification, nil
}

func (r *seatClassificationRepository) GetByAircraftID(aircraftID int) ([]*entity.SeatClassification, error) {
	var classifications []*entity.SeatClassification
	query := `SELECT * FROM seat_classifications WHERE aircraft_id = @p1 ORDER BY rule_type, rule_value`
	
	err := r.db.Select(&classifications, query, aircraftID)
	if err != nil {
		return nil, err
	}
	
	// Handle nullable seat_group_id for each classification
	for i := range classifications {
		var seatGroupID sql.NullInt64
		err = r.db.Get(&seatGroupID, `SELECT seat_group_id FROM seat_classifications WHERE id = @p1`, classifications[i].ID)
		if err == nil {
			classifications[i].SeatGroupID = database.Int64Ptr(seatGroupID)
		}
	}
	
	return classifications, nil
}

func (r *seatClassificationRepository) GetActiveByAircraftID(aircraftID int) ([]*entity.SeatClassification, error) {
	var classifications []*entity.SeatClassification
	query := `SELECT * FROM seat_classifications WHERE aircraft_id = @p1 AND is_active = 1 ORDER BY rule_type, rule_value`
	
	err := r.db.Select(&classifications, query, aircraftID)
	if err != nil {
		return nil, err
	}
	
	// Handle nullable seat_group_id for each classification
	for i := range classifications {
		var seatGroupID sql.NullInt64
		err = r.db.Get(&seatGroupID, `SELECT seat_group_id FROM seat_classifications WHERE id = @p1`, classifications[i].ID)
		if err == nil {
			classifications[i].SeatGroupID = database.Int64Ptr(seatGroupID)
		}
	}
	
	return classifications, nil
}

func (r *seatClassificationRepository) GetAll() ([]*entity.SeatClassification, error) {
	var classifications []*entity.SeatClassification
	query := `SELECT * FROM seat_classifications ORDER BY aircraft_id, rule_type, rule_value`
	
	err := r.db.Select(&classifications, query)
	if err != nil {
		return nil, err
	}
	
	// Handle nullable seat_group_id for each classification
	for i := range classifications {
		var seatGroupID sql.NullInt64
		err = r.db.Get(&seatGroupID, `SELECT seat_group_id FROM seat_classifications WHERE id = @p1`, classifications[i].ID)
		if err == nil {
			classifications[i].SeatGroupID = database.Int64Ptr(seatGroupID)
		}
	}
	
	return classifications, nil
}

func (r *seatClassificationRepository) Update(classification *entity.SeatClassification) error {
	query := `
		UPDATE seat_classifications 
		SET aircraft_id = :aircraft_id, seat_group_id = :seat_group_id, rule_type = :rule_type,
		    rule_value = :rule_value, description = :description, is_active = :is_active,
		    updated_at = :updated_at
		WHERE id = :id
	`
	
	classification.UpdatedAt = time.Now()
	
	_, err := r.db.NamedExec(query, map[string]interface{}{
		"id":            classification.ID,
		"aircraft_id":   classification.AircraftID,
		"seat_group_id": database.NullInt64(classification.SeatGroupID),
		"rule_type":     classification.RuleType,
		"rule_value":    classification.RuleValue,
		"description":   classification.Description,
		"is_active":     classification.IsActive,
		"updated_at":    classification.UpdatedAt,
	})
	return err
}

func (r *seatClassificationRepository) Delete(id int) error {
	query := `DELETE FROM seat_classifications WHERE id = @p1`
	
	_, err := r.db.Exec(query, id)
	return err
}

