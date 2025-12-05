package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"seat-catalog/internal/domain/entity"
	"seat-catalog/internal/usecase"
)

type AircraftModelHandler struct {
	usecase usecase.AircraftModelUsecase
}

// NewAircraftModelHandler creates a new instance of AircraftModelHandler
func NewAircraftModelHandler(usecase usecase.AircraftModelUsecase) *AircraftModelHandler {
	return &AircraftModelHandler{usecase: usecase}
}

// CreateAircraftModel handles POST /api/v1/aircraft-models
func (h *AircraftModelHandler) CreateAircraftModel(w http.ResponseWriter, r *http.Request) {
	var aircraft entity.AircraftModel
	if err := json.NewDecoder(r.Body).Decode(&aircraft); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.CreateAircraftModel(&aircraft); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	Success(w, http.StatusCreated, aircraft)
}

// GetAircraftModel handles GET /api/v1/aircraft-models/{id}
func (h *AircraftModelHandler) GetAircraftModel(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	aircraft, err := h.usecase.GetAircraftModelByID(id)
	if err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, aircraft)
}

// GetAircraftModelByCode handles GET /api/v1/aircraft-models/code/{code}
func (h *AircraftModelHandler) GetAircraftModelByCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	code := vars["code"]

	aircraft, err := h.usecase.GetAircraftModelByCode(code)
	if err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, aircraft)
}

// GetAllAircraftModels handles GET /api/v1/aircraft-models
func (h *AircraftModelHandler) GetAllAircraftModels(w http.ResponseWriter, r *http.Request) {
	aircrafts, err := h.usecase.GetAllAircraftModels()
	if err != nil {
		Error(w, http.StatusInternalServerError, err)
		return
	}

	Success(w, http.StatusOK, aircrafts)
}

// UpdateAircraftModel handles PUT /api/v1/aircraft-models/{id}
func (h *AircraftModelHandler) UpdateAircraftModel(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	var aircraft entity.AircraftModel
	if err := json.NewDecoder(r.Body).Decode(&aircraft); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	aircraft.ID = id
	if err := h.usecase.UpdateAircraftModel(&aircraft); err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	Success(w, http.StatusOK, aircraft)
}

// DeleteAircraftModel handles DELETE /api/v1/aircraft-models/{id}
func (h *AircraftModelHandler) DeleteAircraftModel(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.DeleteAircraftModel(id); err != nil {
		Error(w, http.StatusNotFound, err)
		return
	}

	Success(w, http.StatusOK, map[string]string{"message": "Aircraft model deleted successfully"})
}

