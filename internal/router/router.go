package router

import (
	"net/http"

	"seat-catalog/internal/handler"
	"seat-catalog/internal/usecase"

	"github.com/gorilla/mux"
)

// NewRouter creates and configures the HTTP router
func NewRouter(
	aircraftUsecase usecase.AircraftModelUsecase,
	seatGroupUsecase usecase.SeatGroupUsecase,
	seatAttributeUsecase usecase.SeatAttributeUsecase,
	seatClassificationUsecase usecase.SeatClassificationUsecase,
) *mux.Router {
	r := mux.NewRouter()

	// Initialize handlers
	aircraftHandler := handler.NewAircraftModelHandler(aircraftUsecase)
	seatGroupHandler := handler.NewSeatGroupHandler(seatGroupUsecase)
	seatAttributeHandler := handler.NewSeatAttributeHandler(seatAttributeUsecase)
	seatClassificationHandler := handler.NewSeatClassificationHandler(seatClassificationUsecase)

	// API v1 routes
	v1 := r.PathPrefix("/api/v1").Subrouter()

	// Aircraft Model routes
	v1.HandleFunc("/aircraft-models", aircraftHandler.CreateAircraftModel).Methods("POST")
	v1.HandleFunc("/aircraft-models", aircraftHandler.GetAllAircraftModels).Methods("GET")
	v1.HandleFunc("/aircraft-models/{id}", aircraftHandler.GetAircraftModel).Methods("GET")
	v1.HandleFunc("/aircraft-models/code/{code}", aircraftHandler.GetAircraftModelByCode).Methods("GET")
	v1.HandleFunc("/aircraft-models/{id}", aircraftHandler.UpdateAircraftModel).Methods("PUT")
	v1.HandleFunc("/aircraft-models/{id}", aircraftHandler.DeleteAircraftModel).Methods("DELETE")

	// Seat Group routes
	v1.HandleFunc("/seat-groups", seatGroupHandler.CreateSeatGroup).Methods("POST")
	v1.HandleFunc("/seat-groups", seatGroupHandler.GetAllSeatGroups).Methods("GET")
	v1.HandleFunc("/seat-groups/{id}", seatGroupHandler.GetSeatGroup).Methods("GET")
	v1.HandleFunc("/aircraft-models/{aircraft_id}/seat-groups", seatGroupHandler.GetSeatGroupsByAircraft).Methods("GET")
	v1.HandleFunc("/seat-groups/{id}", seatGroupHandler.UpdateSeatGroup).Methods("PUT")
	v1.HandleFunc("/seat-groups/{id}", seatGroupHandler.DeleteSeatGroup).Methods("DELETE")

	// Seat Attribute routes
	v1.HandleFunc("/seat-attributes", seatAttributeHandler.CreateSeatAttribute).Methods("POST")
	v1.HandleFunc("/seat-attributes", seatAttributeHandler.GetAllSeatAttributes).Methods("GET")
	v1.HandleFunc("/seat-attributes/{id}", seatAttributeHandler.GetSeatAttribute).Methods("GET")
	v1.HandleFunc("/aircraft-models/{aircraft_id}/seat-attributes", seatAttributeHandler.GetSeatAttributesByAircraft).Methods("GET")
	v1.HandleFunc("/aircraft-models/{aircraft_id}/seats/{row}/{number}", seatAttributeHandler.GetSeatAttributeBySeat).Methods("GET")
	v1.HandleFunc("/seat-attributes/{id}", seatAttributeHandler.UpdateSeatAttribute).Methods("PUT")
	v1.HandleFunc("/seat-attributes/{id}", seatAttributeHandler.DeleteSeatAttribute).Methods("DELETE")

	// Seat Classification routes
	v1.HandleFunc("/seat-classifications", seatClassificationHandler.CreateSeatClassification).Methods("POST")
	v1.HandleFunc("/seat-classifications", seatClassificationHandler.GetAllSeatClassifications).Methods("GET")
	v1.HandleFunc("/seat-classifications/{id}", seatClassificationHandler.GetSeatClassification).Methods("GET")
	v1.HandleFunc("/aircraft-models/{aircraft_id}/seat-classifications", seatClassificationHandler.GetSeatClassificationsByAircraft).Methods("GET")
	v1.HandleFunc("/aircraft-models/{aircraft_id}/seat-classifications/active", seatClassificationHandler.GetActiveSeatClassificationsByAircraft).Methods("GET")
	v1.HandleFunc("/seat-classifications/{id}", seatClassificationHandler.UpdateSeatClassification).Methods("PUT")
	v1.HandleFunc("/seat-classifications/{id}", seatClassificationHandler.DeleteSeatClassification).Methods("DELETE")

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	return r
}
