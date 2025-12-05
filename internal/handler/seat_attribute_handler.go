package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/usecase"

	"github.com/gorilla/mux"
)

type SeatAttributeHandler struct {
	usecase usecase.SeatAttributeUsecase
}

// NewSeatAttributeHandler creates a new instance of SeatAttributeHandler
func NewSeatAttributeHandler(usecase usecase.SeatAttributeUsecase) *SeatAttributeHandler {
	return &SeatAttributeHandler{usecase: usecase}
}

// CreateSeatAttribute handles POST /api/v1/seat-attributes
func (h *SeatAttributeHandler) CreateSeatAttribute(w http.ResponseWriter, r *http.Request) {
	var attribute entity.SeatAttribute
	if err := json.NewDecoder(r.Body).Decode(&attribute); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.CreateSeatAttribute(&attribute); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	Success(w, http.StatusCreated, attribute)
}

// GetSeatAttribute handles GET /api/v1/seat-attributes/{id}
func (h *SeatAttributeHandler) GetSeatAttribute(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	attribute, err := h.usecase.GetSeatAttributeByID(id)
	if err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, attribute)
}

// GetSeatAttributesByAircraft handles GET /api/v1/aircraft-models/{aircraft_id}/seat-attributes
func (h *SeatAttributeHandler) GetSeatAttributesByAircraft(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	aircraftID, err := strconv.Atoi(vars["aircraft_id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	attributes, err := h.usecase.GetSeatAttributesByAircraftID(aircraftID)
	if err != nil {
		Error(w, http.StatusInternalServerError, err)
		return
	}

	Success(w, http.StatusOK, attributes)
}

// GetSeatAttributeBySeat handles GET /api/v1/aircraft-models/{aircraft_id}/seats/{row}/{number}
func (h *SeatAttributeHandler) GetSeatAttributeBySeat(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	aircraftID, err := strconv.Atoi(vars["aircraft_id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	row := vars["row"]
	number := vars["number"]

	attribute, err := h.usecase.GetSeatAttributeBySeat(aircraftID, row, number)
	if err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, attribute)
}

// GetAllSeatAttributes handles GET /api/v1/seat-attributes
func (h *SeatAttributeHandler) GetAllSeatAttributes(w http.ResponseWriter, r *http.Request) {
	attributes, err := h.usecase.GetAllSeatAttributes()
	if err != nil {
		Error(w, http.StatusInternalServerError, err)
		return
	}

	Success(w, http.StatusOK, attributes)
}

// UpdateSeatAttribute handles PUT /api/v1/seat-attributes/{id}
func (h *SeatAttributeHandler) UpdateSeatAttribute(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	var attribute entity.SeatAttribute
	if err := json.NewDecoder(r.Body).Decode(&attribute); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	attribute.ID = id
	if err := h.usecase.UpdateSeatAttribute(&attribute); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	Success(w, http.StatusOK, attribute)
}

// DeleteSeatAttribute handles DELETE /api/v1/seat-attributes/{id}
func (h *SeatAttributeHandler) DeleteSeatAttribute(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.DeleteSeatAttribute(id); err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, map[string]string{"message": "Seat attribute deleted successfully"})
}
