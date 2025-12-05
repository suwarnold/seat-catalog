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

// MockAircraftModelUsecase is a mock implementation of AircraftModelUsecase
type MockAircraftModelUsecase struct {
	mock.Mock
}

func (m *MockAircraftModelUsecase) CreateAircraftModel(aircraft *entity.AircraftModel) error {
	args := m.Called(aircraft)
	return args.Error(0)
}

func (m *MockAircraftModelUsecase) GetAircraftModelByID(id int) (*entity.AircraftModel, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.AircraftModel), args.Error(1)
}

func (m *MockAircraftModelUsecase) GetAircraftModelByCode(code string) (*entity.AircraftModel, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.AircraftModel), args.Error(1)
}

func (m *MockAircraftModelUsecase) GetAllAircraftModels() ([]*entity.AircraftModel, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.AircraftModel), args.Error(1)
}

func (m *MockAircraftModelUsecase) UpdateAircraftModel(aircraft *entity.AircraftModel) error {
	args := m.Called(aircraft)
	return args.Error(0)
}

func (m *MockAircraftModelUsecase) DeleteAircraftModel(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestAircraftModelHandler_CreateAircraftModel(t *testing.T) {
	tests := []struct {
		name             string
		requestBody      interface{}
		setupMock        func(*MockAircraftModelUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful creation",
			requestBody: entity.AircraftModel{
				Code:         "A320",
				Name:         "Airbus A320",
				Manufacturer: "Airbus",
				Description:  "Narrow-body aircraft",
			},
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("CreateAircraftModel", mock.AnythingOfType("*entity.AircraftModel")).Return(nil).Run(func(args mock.Arguments) {
					aircraft := args.Get(0).(*entity.AircraftModel)
					aircraft.ID = 1
					aircraft.CreatedAt = time.Now()
					aircraft.UpdatedAt = time.Now()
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
			setupMock:      func(m *MockAircraftModelUsecase) {},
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
			requestBody: entity.AircraftModel{
				Code: "A320",
			},
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("CreateAircraftModel", mock.AnythingOfType("*entity.AircraftModel")).Return(assert.AnError)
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
			mockUsecase := new(MockAircraftModelUsecase)
			tt.setupMock(mockUsecase)

			handler := NewAircraftModelHandler(mockUsecase)

			var reqBody []byte
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				var err error
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/api/v1/aircraft-models", bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CreateAircraftModel(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestAircraftModelHandler_GetAircraftModel(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		setupMock        func(*MockAircraftModelUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get",
			id:   "1",
			setupMock: func(m *MockAircraftModelUsecase) {
				aircraft := &entity.AircraftModel{
					ID:           1,
					Code:         "A320",
					Name:         "Airbus A320",
					Manufacturer: "Airbus",
					CreatedAt:    time.Now(),
					UpdatedAt:    time.Now(),
				}
				m.On("GetAircraftModelByID", 1).Return(aircraft, nil)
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
			setupMock:      func(m *MockAircraftModelUsecase) {},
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
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("GetAircraftModelByID", 999).Return(nil, assert.AnError)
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
			mockUsecase := new(MockAircraftModelUsecase)
			tt.setupMock(mockUsecase)

			handler := NewAircraftModelHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/aircraft-models/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.GetAircraftModel(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestAircraftModelHandler_GetAircraftModelByCode(t *testing.T) {
	tests := []struct {
		name             string
		code             string
		setupMock        func(*MockAircraftModelUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get by code",
			code: "A320",
			setupMock: func(m *MockAircraftModelUsecase) {
				aircraft := &entity.AircraftModel{
					ID:           1,
					Code:         "A320",
					Name:         "Airbus A320",
					Manufacturer: "Airbus",
				}
				m.On("GetAircraftModelByCode", "A320").Return(aircraft, nil)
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
			name: "not found",
			code: "INVALID",
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("GetAircraftModelByCode", "INVALID").Return(nil, assert.AnError)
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
			mockUsecase := new(MockAircraftModelUsecase)
			tt.setupMock(mockUsecase)

			handler := NewAircraftModelHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/aircraft-models/code/"+tt.code, nil)
			req = mux.SetURLVars(req, map[string]string{"code": tt.code})
			w := httptest.NewRecorder()

			handler.GetAircraftModelByCode(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestAircraftModelHandler_GetAllAircraftModels(t *testing.T) {
	tests := []struct {
		name             string
		setupMock        func(*MockAircraftModelUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get all",
			setupMock: func(m *MockAircraftModelUsecase) {
				aircrafts := []*entity.AircraftModel{
					{ID: 1, Code: "A320", Name: "Airbus A320"},
					{ID: 2, Code: "B737", Name: "Boeing 737"},
				}
				m.On("GetAllAircraftModels").Return(aircrafts, nil)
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
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("GetAllAircraftModels").Return(nil, assert.AnError)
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
			mockUsecase := new(MockAircraftModelUsecase)
			tt.setupMock(mockUsecase)

			handler := NewAircraftModelHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/aircraft-models", nil)
			w := httptest.NewRecorder()

			handler.GetAllAircraftModels(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestAircraftModelHandler_UpdateAircraftModel(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		requestBody      interface{}
		setupMock        func(*MockAircraftModelUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful update",
			id:   "1",
			requestBody: entity.AircraftModel{
				Code:         "A320",
				Name:         "Airbus A320 Neo",
				Manufacturer: "Airbus",
			},
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("UpdateAircraftModel", mock.AnythingOfType("*entity.AircraftModel")).Return(nil).Run(func(args mock.Arguments) {
					aircraft := args.Get(0).(*entity.AircraftModel)
					assert.Equal(t, 1, aircraft.ID)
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
			requestBody: entity.AircraftModel{
				Code: "A320",
			},
			setupMock:      func(m *MockAircraftModelUsecase) {},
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
			setupMock:      func(m *MockAircraftModelUsecase) {},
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
			requestBody: entity.AircraftModel{
				Code: "A320",
				Name: "Airbus A320",
			},
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("UpdateAircraftModel", mock.AnythingOfType("*entity.AircraftModel")).Return(assert.AnError)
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
			mockUsecase := new(MockAircraftModelUsecase)
			tt.setupMock(mockUsecase)

			handler := NewAircraftModelHandler(mockUsecase)

			var reqBody []byte
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				var err error
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("PUT", "/api/v1/aircraft-models/"+tt.id, bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.UpdateAircraftModel(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestAircraftModelHandler_DeleteAircraftModel(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		setupMock        func(*MockAircraftModelUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful delete",
			id:   "1",
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("DeleteAircraftModel", 1).Return(nil)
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
			setupMock:      func(m *MockAircraftModelUsecase) {},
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
			setupMock: func(m *MockAircraftModelUsecase) {
				m.On("DeleteAircraftModel", 999).Return(assert.AnError)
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
			mockUsecase := new(MockAircraftModelUsecase)
			tt.setupMock(mockUsecase)

			handler := NewAircraftModelHandler(mockUsecase)

			req := httptest.NewRequest("DELETE", "/api/v1/aircraft-models/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.DeleteAircraftModel(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}
