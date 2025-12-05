package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"seat-catalog/internal/domain/entity"
)

// MockSeatClassificationUsecase is a mock implementation of SeatClassificationUsecase
type MockSeatClassificationUsecase struct {
	mock.Mock
}

func (m *MockSeatClassificationUsecase) CreateSeatClassification(classification *entity.SeatClassification) error {
	args := m.Called(classification)
	return args.Error(0)
}

func (m *MockSeatClassificationUsecase) GetSeatClassificationByID(id int) (*entity.SeatClassification, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.SeatClassification), args.Error(1)
}

func (m *MockSeatClassificationUsecase) GetSeatClassificationsByAircraftID(aircraftID int) ([]*entity.SeatClassification, error) {
	args := m.Called(aircraftID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SeatClassification), args.Error(1)
}

func (m *MockSeatClassificationUsecase) GetActiveSeatClassificationsByAircraftID(aircraftID int) ([]*entity.SeatClassification, error) {
	args := m.Called(aircraftID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SeatClassification), args.Error(1)
}

func (m *MockSeatClassificationUsecase) GetAllSeatClassifications() ([]*entity.SeatClassification, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SeatClassification), args.Error(1)
}

func (m *MockSeatClassificationUsecase) UpdateSeatClassification(classification *entity.SeatClassification) error {
	args := m.Called(classification)
	return args.Error(0)
}

func (m *MockSeatClassificationUsecase) DeleteSeatClassification(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestSeatClassificationHandler_CreateSeatClassification(t *testing.T) {
	tests := []struct {
		name             string
		requestBody      interface{}
		setupMock        func(*MockSeatClassificationUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful creation",
			requestBody: entity.SeatClassification{
				AircraftID:  1,
				RuleType:    "paid",
				RuleValue:   "Zone 1",
				Description: "Zone 1 is paid seating",
				IsActive:    true,
			},
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("CreateSeatClassification", mock.AnythingOfType("*entity.SeatClassification")).Return(nil).Run(func(args mock.Arguments) {
					classification := args.Get(0).(*entity.SeatClassification)
					classification.ID = 1
					classification.CreatedAt = time.Now()
					classification.UpdatedAt = time.Now()
				})
			},
			expectedStatus: http.StatusCreated,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response.Success)
				assert.Equal(t, http.StatusCreated, response.StatusCode)
			},
		},
		{
			name:           "invalid JSON",
			requestBody:    "invalid json",
			setupMock:      func(m *MockSeatClassificationUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
		{
			name: "usecase error",
			requestBody: entity.SeatClassification{
				AircraftID: 1,
				RuleType:   "paid",
			},
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("CreateSeatClassification", mock.AnythingOfType("*entity.SeatClassification")).Return(assert.AnError)
			},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := new(MockSeatClassificationUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatClassificationHandler(mockUsecase)

			var reqBody []byte
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				var err error
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/api/v1/seat-classifications", bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CreateSeatClassification(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatClassificationHandler_GetSeatClassification(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		setupMock        func(*MockSeatClassificationUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get",
			id:   "1",
			setupMock: func(m *MockSeatClassificationUsecase) {
				classification := &entity.SeatClassification{
					ID:         1,
					AircraftID: 1,
					RuleType:   "paid",
					RuleValue:  "Zone 1",
					IsActive:   true,
					CreatedAt:  time.Now(),
					UpdatedAt:  time.Now(),
				}
				m.On("GetSeatClassificationByID", 1).Return(classification, nil)
			},
			expectedStatus: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response.Success)
				assert.NotNil(t, response.Data)
			},
		},
		{
			name:           "invalid ID",
			id:             "invalid",
			setupMock:      func(m *MockSeatClassificationUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
		{
			name: "not found",
			id:   "999",
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("GetSeatClassificationByID", 999).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusNotFound,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := new(MockSeatClassificationUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatClassificationHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/seat-classifications/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.GetSeatClassification(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatClassificationHandler_GetSeatClassificationsByAircraft(t *testing.T) {
	tests := []struct {
		name             string
		aircraftID       string
		setupMock        func(*MockSeatClassificationUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:       "successful get",
			aircraftID: "1",
			setupMock: func(m *MockSeatClassificationUsecase) {
				classifications := []*entity.SeatClassification{
					{ID: 1, AircraftID: 1, RuleType: "paid", RuleValue: "Zone 1"},
					{ID: 2, AircraftID: 1, RuleType: "extra_legroom", RuleValue: "Row 1-3"},
				}
				m.On("GetSeatClassificationsByAircraftID", 1).Return(classifications, nil)
			},
			expectedStatus: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response.Success)
			},
		},
		{
			name:           "invalid aircraft ID",
			aircraftID:     "invalid",
			setupMock:      func(m *MockSeatClassificationUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
		{
			name:       "usecase error",
			aircraftID: "1",
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("GetSeatClassificationsByAircraftID", 1).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := new(MockSeatClassificationUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatClassificationHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/aircraft-models/"+tt.aircraftID+"/seat-classifications", nil)
			req = mux.SetURLVars(req, map[string]string{"aircraft_id": tt.aircraftID})
			w := httptest.NewRecorder()

			handler.GetSeatClassificationsByAircraft(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatClassificationHandler_GetActiveSeatClassificationsByAircraft(t *testing.T) {
	tests := []struct {
		name             string
		aircraftID       string
		setupMock        func(*MockSeatClassificationUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:       "successful get active",
			aircraftID: "1",
			setupMock: func(m *MockSeatClassificationUsecase) {
				classifications := []*entity.SeatClassification{
					{ID: 1, AircraftID: 1, RuleType: "paid", RuleValue: "Zone 1", IsActive: true},
				}
				m.On("GetActiveSeatClassificationsByAircraftID", 1).Return(classifications, nil)
			},
			expectedStatus: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response.Success)
			},
		},
		{
			name:           "invalid aircraft ID",
			aircraftID:     "invalid",
			setupMock:      func(m *MockSeatClassificationUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
		{
			name:       "usecase error",
			aircraftID: "1",
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("GetActiveSeatClassificationsByAircraftID", 1).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := new(MockSeatClassificationUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatClassificationHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/aircraft-models/"+tt.aircraftID+"/seat-classifications/active", nil)
			req = mux.SetURLVars(req, map[string]string{"aircraft_id": tt.aircraftID})
			w := httptest.NewRecorder()

			handler.GetActiveSeatClassificationsByAircraft(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatClassificationHandler_GetAllSeatClassifications(t *testing.T) {
	tests := []struct {
		name             string
		setupMock        func(*MockSeatClassificationUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get all",
			setupMock: func(m *MockSeatClassificationUsecase) {
				classifications := []*entity.SeatClassification{
					{ID: 1, AircraftID: 1, RuleType: "paid", RuleValue: "Zone 1"},
					{ID: 2, AircraftID: 1, RuleType: "extra_legroom", RuleValue: "Row 1-3"},
				}
				m.On("GetAllSeatClassifications").Return(classifications, nil)
			},
			expectedStatus: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response.Success)
			},
		},
		{
			name: "usecase error",
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("GetAllSeatClassifications").Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := new(MockSeatClassificationUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatClassificationHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/seat-classifications", nil)
			w := httptest.NewRecorder()

			handler.GetAllSeatClassifications(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatClassificationHandler_UpdateSeatClassification(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		requestBody      interface{}
		setupMock        func(*MockSeatClassificationUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful update",
			id:   "1",
			requestBody: entity.SeatClassification{
				AircraftID:  1,
				RuleType:    "paid",
				RuleValue:   "Zone 1",
				Description: "Updated description",
				IsActive:    true,
			},
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("UpdateSeatClassification", mock.AnythingOfType("*entity.SeatClassification")).Return(nil).Run(func(args mock.Arguments) {
					classification := args.Get(0).(*entity.SeatClassification)
					assert.Equal(t, 1, classification.ID)
				})
			},
			expectedStatus: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response.Success)
			},
		},
		{
			name: "invalid ID",
			id:   "invalid",
			requestBody: entity.SeatClassification{
				AircraftID: 1,
				RuleType:   "paid",
			},
			setupMock:      func(m *MockSeatClassificationUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
		{
			name:           "invalid JSON",
			id:             "1",
			requestBody:    "invalid json",
			setupMock:      func(m *MockSeatClassificationUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
		{
			name: "usecase error",
			id:   "1",
			requestBody: entity.SeatClassification{
				AircraftID: 1,
				RuleType:   "paid",
				RuleValue:  "Zone 1",
			},
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("UpdateSeatClassification", mock.AnythingOfType("*entity.SeatClassification")).Return(assert.AnError)
			},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := new(MockSeatClassificationUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatClassificationHandler(mockUsecase)

			var reqBody []byte
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				var err error
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("PUT", "/api/v1/seat-classifications/"+tt.id, bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.UpdateSeatClassification(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatClassificationHandler_DeleteSeatClassification(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		setupMock        func(*MockSeatClassificationUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful delete",
			id:   "1",
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("DeleteSeatClassification", 1).Return(nil)
			},
			expectedStatus: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.True(t, response.Success)
			},
		},
		{
			name:           "invalid ID",
			id:             "invalid",
			setupMock:      func(m *MockSeatClassificationUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
		{
			name: "not found",
			id:   "999",
			setupMock: func(m *MockSeatClassificationUsecase) {
				m.On("DeleteSeatClassification", 999).Return(assert.AnError)
			},
			expectedStatus: http.StatusNotFound,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := new(MockSeatClassificationUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatClassificationHandler(mockUsecase)

			req := httptest.NewRequest("DELETE", "/api/v1/seat-classifications/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.DeleteSeatClassification(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}
