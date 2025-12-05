package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/usecase"
)

type SeatGroupHandler struct {
	usecase usecase.SeatGroupUsecase
}

// NewSeatGroupHandler creates a new instance of SeatGroupHandler
func NewSeatGroupHandler(usecase usecase.SeatGroupUsecase) *SeatGroupHandler {
	return &SeatGroupHandler{usecase: usecase}
}

// CreateSeatGroup handles POST /api/v1/seat-groups
func (h *SeatGroupHandler) CreateSeatGroup(w http.ResponseWriter, r *http.Request) {
	var group entity.SeatGroup
	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.CreateSeatGroup(&group); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	Success(w, http.StatusCreated, group)
}

// GetSeatGroup handles GET /api/v1/seat-groups/{id}
func (h *SeatGroupHandler) GetSeatGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	group, err := h.usecase.GetSeatGroupByID(id)
	if err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, group)
}

// GetSeatGroupsByAircraft handles GET /api/v1/aircraft-models/{aircraft_id}/seat-groups
func (h *SeatGroupHandler) GetSeatGroupsByAircraft(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	aircraftID, err := strconv.Atoi(vars["aircraft_id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	groups, err := h.usecase.GetSeatGroupsByAircraftID(aircraftID)
	if err != nil {
		Error(w, http.StatusInternalServerError, err)
		return
	}

	Success(w, http.StatusOK, groups)
}

// GetAllSeatGroups handles GET /api/v1/seat-groups
func (h *SeatGroupHandler) GetAllSeatGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := h.usecase.GetAllSeatGroups()
	if err != nil {
		Error(w, http.StatusInternalServerError, err)
		return
	}

	Success(w, http.StatusOK, groups)
}

// UpdateSeatGroup handles PUT /api/v1/seat-groups/{id}
func (h *SeatGroupHandler) UpdateSeatGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	var group entity.SeatGroup
	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	group.ID = id
	if err := h.usecase.UpdateSeatGroup(&group); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	Success(w, http.StatusOK, group)
}

// DeleteSeatGroup handles DELETE /api/v1/seat-groups/{id}
func (h *SeatGroupHandler) DeleteSeatGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.DeleteSeatGroup(id); err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, map[string]string{"message": "Seat group deleted successfully"})
}

