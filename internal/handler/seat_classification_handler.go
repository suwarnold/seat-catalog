package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/usecase"
)

type SeatClassificationHandler struct {
	usecase usecase.SeatClassificationUsecase
}

// NewSeatClassificationHandler creates a new instance of SeatClassificationHandler
func NewSeatClassificationHandler(usecase usecase.SeatClassificationUsecase) *SeatClassificationHandler {
	return &SeatClassificationHandler{usecase: usecase}
}

// CreateSeatClassification handles POST /api/v1/seat-classifications
func (h *SeatClassificationHandler) CreateSeatClassification(w http.ResponseWriter, r *http.Request) {
	var classification entity.SeatClassification
	if err := json.NewDecoder(r.Body).Decode(&classification); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.CreateSeatClassification(&classification); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	Success(w, http.StatusCreated, classification)
}

// GetSeatClassification handles GET /api/v1/seat-classifications/{id}
func (h *SeatClassificationHandler) GetSeatClassification(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	classification, err := h.usecase.GetSeatClassificationByID(id)
	if err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, classification)
}

// GetSeatClassificationsByAircraft handles GET /api/v1/aircraft-models/{aircraft_id}/seat-classifications
func (h *SeatClassificationHandler) GetSeatClassificationsByAircraft(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	aircraftID, err := strconv.Atoi(vars["aircraft_id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	classifications, err := h.usecase.GetSeatClassificationsByAircraftID(aircraftID)
	if err != nil {
		Error(w, http.StatusInternalServerError, err)
		return
	}

	Success(w, http.StatusOK, classifications)
}

// GetActiveSeatClassificationsByAircraft handles GET /api/v1/aircraft-models/{aircraft_id}/seat-classifications/active
func (h *SeatClassificationHandler) GetActiveSeatClassificationsByAircraft(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	aircraftID, err := strconv.Atoi(vars["aircraft_id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	classifications, err := h.usecase.GetActiveSeatClassificationsByAircraftID(aircraftID)
	if err != nil {
		Error(w, http.StatusInternalServerError, err)
		return
	}

	Success(w, http.StatusOK, classifications)
}

// GetAllSeatClassifications handles GET /api/v1/seat-classifications
func (h *SeatClassificationHandler) GetAllSeatClassifications(w http.ResponseWriter, r *http.Request) {
	classifications, err := h.usecase.GetAllSeatClassifications()
	if err != nil {
		Error(w, http.StatusInternalServerError, err)
		return
	}

	Success(w, http.StatusOK, classifications)
}

// UpdateSeatClassification handles PUT /api/v1/seat-classifications/{id}
func (h *SeatClassificationHandler) UpdateSeatClassification(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	var classification entity.SeatClassification
	if err := json.NewDecoder(r.Body).Decode(&classification); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	classification.ID = id
	if err := h.usecase.UpdateSeatClassification(&classification); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	Success(w, http.StatusOK, classification)
}

// DeleteSeatClassification handles DELETE /api/v1/seat-classifications/{id}
func (h *SeatClassificationHandler) DeleteSeatClassification(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.DeleteSeatClassification(id); err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, map[string]string{"message": "Seat classification deleted successfully"})
}

