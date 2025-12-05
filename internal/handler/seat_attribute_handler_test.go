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

// MockSeatAttributeUsecase is a mock implementation of SeatAttributeUsecase
type MockSeatAttributeUsecase struct {
	mock.Mock
}

func (m *MockSeatAttributeUsecase) CreateSeatAttribute(attribute *entity.SeatAttribute) error {
	args := m.Called(attribute)
	return args.Error(0)
}

func (m *MockSeatAttributeUsecase) GetSeatAttributeByID(id int) (*entity.SeatAttribute, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.SeatAttribute), args.Error(1)
}

func (m *MockSeatAttributeUsecase) GetSeatAttributesByAircraftID(aircraftID int) ([]*entity.SeatAttribute, error) {
	args := m.Called(aircraftID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SeatAttribute), args.Error(1)
}

func (m *MockSeatAttributeUsecase) GetSeatAttributeBySeat(aircraftID int, row, number string) (*entity.SeatAttribute, error) {
	args := m.Called(aircraftID, row, number)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.SeatAttribute), args.Error(1)
}

func (m *MockSeatAttributeUsecase) GetAllSeatAttributes() ([]*entity.SeatAttribute, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SeatAttribute), args.Error(1)
}

func (m *MockSeatAttributeUsecase) UpdateSeatAttribute(attribute *entity.SeatAttribute) error {
	args := m.Called(attribute)
	return args.Error(0)
}

func (m *MockSeatAttributeUsecase) DeleteSeatAttribute(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestSeatAttributeHandler_CreateSeatAttribute(t *testing.T) {
	tests := []struct {
		name             string
		requestBody      interface{}
		setupMock        func(*MockSeatAttributeUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful creation",
			requestBody: entity.SeatAttribute{
				AircraftID:   1,
				SeatRow:      "1",
				SeatNumber:   "A",
				IsWindow:     true,
				IsAisle:      false,
				ExtraLegroom: false,
				IsBlocked:    false,
				HasBassinet:  false,
			},
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("CreateSeatAttribute", mock.AnythingOfType("*entity.SeatAttribute")).Return(nil).Run(func(args mock.Arguments) {
					attr := args.Get(0).(*entity.SeatAttribute)
					attr.ID = 1
					attr.CreatedAt = time.Now()
					attr.UpdatedAt = time.Now()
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
			setupMock:      func(m *MockSeatAttributeUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
				assert.NotNil(t, response.Error)
			},
		},
		{
			name: "usecase error",
			requestBody: entity.SeatAttribute{
				AircraftID: 1,
				SeatRow:    "1",
				SeatNumber: "A",
			},
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("CreateSeatAttribute", mock.AnythingOfType("*entity.SeatAttribute")).Return(assert.AnError)
			},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
				assert.NotNil(t, response.Error)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsecase := new(MockSeatAttributeUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatAttributeHandler(mockUsecase)

			var reqBody []byte
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				var err error
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/api/v1/seat-attributes", bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CreateSeatAttribute(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatAttributeHandler_GetSeatAttribute(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		setupMock        func(*MockSeatAttributeUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get",
			id:   "1",
			setupMock: func(m *MockSeatAttributeUsecase) {
				attribute := &entity.SeatAttribute{
					ID:         1,
					AircraftID: 1,
					SeatRow:    "1",
					SeatNumber: "A",
					IsWindow:   true,
					CreatedAt:  time.Now(),
					UpdatedAt:  time.Now(),
				}
				m.On("GetSeatAttributeByID", 1).Return(attribute, nil)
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
			setupMock:      func(m *MockSeatAttributeUsecase) {},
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
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("GetSeatAttributeByID", 999).Return(nil, assert.AnError)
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
			mockUsecase := new(MockSeatAttributeUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatAttributeHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/seat-attributes/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.GetSeatAttribute(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatAttributeHandler_GetSeatAttributesByAircraft(t *testing.T) {
	tests := []struct {
		name             string
		aircraftID       string
		setupMock        func(*MockSeatAttributeUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:       "successful get",
			aircraftID: "1",
			setupMock: func(m *MockSeatAttributeUsecase) {
				attributes := []*entity.SeatAttribute{
					{ID: 1, AircraftID: 1, SeatRow: "1", SeatNumber: "A"},
					{ID: 2, AircraftID: 1, SeatRow: "1", SeatNumber: "B"},
				}
				m.On("GetSeatAttributesByAircraftID", 1).Return(attributes, nil)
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
			setupMock:      func(m *MockSeatAttributeUsecase) {},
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
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("GetSeatAttributesByAircraftID", 1).Return(nil, assert.AnError)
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
			mockUsecase := new(MockSeatAttributeUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatAttributeHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/aircraft-models/"+tt.aircraftID+"/seat-attributes", nil)
			req = mux.SetURLVars(req, map[string]string{"aircraft_id": tt.aircraftID})
			w := httptest.NewRecorder()

			handler.GetSeatAttributesByAircraft(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatAttributeHandler_GetSeatAttributeBySeat(t *testing.T) {
	tests := []struct {
		name             string
		aircraftID       string
		row              string
		number           string
		setupMock        func(*MockSeatAttributeUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:       "successful get",
			aircraftID: "1",
			row:        "1",
			number:     "A",
			setupMock: func(m *MockSeatAttributeUsecase) {
				attribute := &entity.SeatAttribute{
					ID:         1,
					AircraftID: 1,
					SeatRow:    "1",
					SeatNumber: "A",
				}
				m.On("GetSeatAttributeBySeat", 1, "1", "A").Return(attribute, nil)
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
			row:            "1",
			number:         "A",
			setupMock:      func(m *MockSeatAttributeUsecase) {},
			expectedStatus: http.StatusBadRequest,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response Response
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.False(t, response.Success)
			},
		},
		{
			name:       "not found",
			aircraftID: "1",
			row:        "99",
			number:     "Z",
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("GetSeatAttributeBySeat", 1, "99", "Z").Return(nil, assert.AnError)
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
			mockUsecase := new(MockSeatAttributeUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatAttributeHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/aircraft-models/"+tt.aircraftID+"/seats/"+tt.row+"/"+tt.number, nil)
			req = mux.SetURLVars(req, map[string]string{
				"aircraft_id": tt.aircraftID,
				"row":         tt.row,
				"number":      tt.number,
			})
			w := httptest.NewRecorder()

			handler.GetSeatAttributeBySeat(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatAttributeHandler_GetAllSeatAttributes(t *testing.T) {
	tests := []struct {
		name             string
		setupMock        func(*MockSeatAttributeUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get all",
			setupMock: func(m *MockSeatAttributeUsecase) {
				attributes := []*entity.SeatAttribute{
					{ID: 1, AircraftID: 1, SeatRow: "1", SeatNumber: "A"},
					{ID: 2, AircraftID: 1, SeatRow: "1", SeatNumber: "B"},
				}
				m.On("GetAllSeatAttributes").Return(attributes, nil)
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
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("GetAllSeatAttributes").Return(nil, assert.AnError)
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
			mockUsecase := new(MockSeatAttributeUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatAttributeHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/seat-attributes", nil)
			w := httptest.NewRecorder()

			handler.GetAllSeatAttributes(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatAttributeHandler_UpdateSeatAttribute(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		requestBody      interface{}
		setupMock        func(*MockSeatAttributeUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful update",
			id:   "1",
			requestBody: entity.SeatAttribute{
				AircraftID: 1,
				SeatRow:    "1",
				SeatNumber: "A",
				IsWindow:   true,
			},
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("UpdateSeatAttribute", mock.AnythingOfType("*entity.SeatAttribute")).Return(nil).Run(func(args mock.Arguments) {
					attr := args.Get(0).(*entity.SeatAttribute)
					assert.Equal(t, 1, attr.ID)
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
			requestBody: entity.SeatAttribute{
				AircraftID: 1,
			},
			setupMock:      func(m *MockSeatAttributeUsecase) {},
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
			setupMock:      func(m *MockSeatAttributeUsecase) {},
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
			requestBody: entity.SeatAttribute{
				AircraftID: 1,
				SeatRow:    "1",
				SeatNumber: "A",
			},
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("UpdateSeatAttribute", mock.AnythingOfType("*entity.SeatAttribute")).Return(assert.AnError)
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
			mockUsecase := new(MockSeatAttributeUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatAttributeHandler(mockUsecase)

			var reqBody []byte
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				var err error
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("PUT", "/api/v1/seat-attributes/"+tt.id, bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.UpdateSeatAttribute(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatAttributeHandler_DeleteSeatAttribute(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		setupMock        func(*MockSeatAttributeUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful delete",
			id:   "1",
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("DeleteSeatAttribute", 1).Return(nil)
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
			setupMock:      func(m *MockSeatAttributeUsecase) {},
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
			setupMock: func(m *MockSeatAttributeUsecase) {
				m.On("DeleteSeatAttribute", 999).Return(assert.AnError)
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
			mockUsecase := new(MockSeatAttributeUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatAttributeHandler(mockUsecase)

			req := httptest.NewRequest("DELETE", "/api/v1/seat-attributes/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.DeleteSeatAttribute(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}
