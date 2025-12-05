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

// MockSeatGroupUsecase is a mock implementation of SeatGroupUsecase
type MockSeatGroupUsecase struct {
	mock.Mock
}

func (m *MockSeatGroupUsecase) CreateSeatGroup(group *entity.SeatGroup) error {
	args := m.Called(group)
	return args.Error(0)
}

func (m *MockSeatGroupUsecase) GetSeatGroupByID(id int) (*entity.SeatGroup, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.SeatGroup), args.Error(1)
}

func (m *MockSeatGroupUsecase) GetSeatGroupsByAircraftID(aircraftID int) ([]*entity.SeatGroup, error) {
	args := m.Called(aircraftID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SeatGroup), args.Error(1)
}

func (m *MockSeatGroupUsecase) GetAllSeatGroups() ([]*entity.SeatGroup, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.SeatGroup), args.Error(1)
}

func (m *MockSeatGroupUsecase) UpdateSeatGroup(group *entity.SeatGroup) error {
	args := m.Called(group)
	return args.Error(0)
}

func (m *MockSeatGroupUsecase) DeleteSeatGroup(id int) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestSeatGroupHandler_CreateSeatGroup(t *testing.T) {
	tests := []struct {
		name             string
		requestBody      interface{}
		setupMock        func(*MockSeatGroupUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful creation",
			requestBody: entity.SeatGroup{
				AircraftID:  1,
				Name:        "Exit Row",
				Code:        "EXIT",
				Description: "Emergency exit row",
			},
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("CreateSeatGroup", mock.AnythingOfType("*entity.SeatGroup")).Return(nil).Run(func(args mock.Arguments) {
					group := args.Get(0).(*entity.SeatGroup)
					group.ID = 1
					group.CreatedAt = time.Now()
					group.UpdatedAt = time.Now()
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
			setupMock:      func(m *MockSeatGroupUsecase) {},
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
			requestBody: entity.SeatGroup{
				AircraftID: 1,
				Name:       "Exit Row",
			},
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("CreateSeatGroup", mock.AnythingOfType("*entity.SeatGroup")).Return(assert.AnError)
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
			mockUsecase := new(MockSeatGroupUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatGroupHandler(mockUsecase)

			var reqBody []byte
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				var err error
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/api/v1/seat-groups", bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.CreateSeatGroup(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatGroupHandler_GetSeatGroup(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		setupMock        func(*MockSeatGroupUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get",
			id:   "1",
			setupMock: func(m *MockSeatGroupUsecase) {
				group := &entity.SeatGroup{
					ID:          1,
					AircraftID:  1,
					Name:        "Exit Row",
					Code:        "EXIT",
					Description: "Emergency exit row",
					CreatedAt:   time.Now(),
					UpdatedAt:   time.Now(),
				}
				m.On("GetSeatGroupByID", 1).Return(group, nil)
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
			setupMock:      func(m *MockSeatGroupUsecase) {},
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
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("GetSeatGroupByID", 999).Return(nil, assert.AnError)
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
			mockUsecase := new(MockSeatGroupUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatGroupHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/seat-groups/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.GetSeatGroup(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatGroupHandler_GetSeatGroupsByAircraft(t *testing.T) {
	tests := []struct {
		name             string
		aircraftID       string
		setupMock        func(*MockSeatGroupUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:       "successful get",
			aircraftID: "1",
			setupMock: func(m *MockSeatGroupUsecase) {
				groups := []*entity.SeatGroup{
					{ID: 1, AircraftID: 1, Name: "Exit Row", Code: "EXIT"},
					{ID: 2, AircraftID: 1, Name: "Front Zone", Code: "FRONT"},
				}
				m.On("GetSeatGroupsByAircraftID", 1).Return(groups, nil)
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
			setupMock:      func(m *MockSeatGroupUsecase) {},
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
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("GetSeatGroupsByAircraftID", 1).Return(nil, assert.AnError)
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
			mockUsecase := new(MockSeatGroupUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatGroupHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/aircraft-models/"+tt.aircraftID+"/seat-groups", nil)
			req = mux.SetURLVars(req, map[string]string{"aircraft_id": tt.aircraftID})
			w := httptest.NewRecorder()

			handler.GetSeatGroupsByAircraft(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatGroupHandler_GetAllSeatGroups(t *testing.T) {
	tests := []struct {
		name             string
		setupMock        func(*MockSeatGroupUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful get all",
			setupMock: func(m *MockSeatGroupUsecase) {
				groups := []*entity.SeatGroup{
					{ID: 1, AircraftID: 1, Name: "Exit Row", Code: "EXIT"},
					{ID: 2, AircraftID: 1, Name: "Front Zone", Code: "FRONT"},
				}
				m.On("GetAllSeatGroups").Return(groups, nil)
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
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("GetAllSeatGroups").Return(nil, assert.AnError)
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
			mockUsecase := new(MockSeatGroupUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatGroupHandler(mockUsecase)

			req := httptest.NewRequest("GET", "/api/v1/seat-groups", nil)
			w := httptest.NewRecorder()

			handler.GetAllSeatGroups(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatGroupHandler_UpdateSeatGroup(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		requestBody      interface{}
		setupMock        func(*MockSeatGroupUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful update",
			id:   "1",
			requestBody: entity.SeatGroup{
				AircraftID:  1,
				Name:        "Exit Row Updated",
				Code:        "EXIT",
				Description: "Updated emergency exit row",
			},
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("UpdateSeatGroup", mock.AnythingOfType("*entity.SeatGroup")).Return(nil).Run(func(args mock.Arguments) {
					group := args.Get(0).(*entity.SeatGroup)
					assert.Equal(t, 1, group.ID)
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
			requestBody: entity.SeatGroup{
				AircraftID: 1,
				Name:       "Exit Row",
			},
			setupMock:      func(m *MockSeatGroupUsecase) {},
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
			setupMock:      func(m *MockSeatGroupUsecase) {},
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
			requestBody: entity.SeatGroup{
				AircraftID: 1,
				Name:       "Exit Row",
				Code:       "EXIT",
			},
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("UpdateSeatGroup", mock.AnythingOfType("*entity.SeatGroup")).Return(assert.AnError)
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
			mockUsecase := new(MockSeatGroupUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatGroupHandler(mockUsecase)

			var reqBody []byte
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				var err error
				reqBody, err = json.Marshal(tt.requestBody)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("PUT", "/api/v1/seat-groups/"+tt.id, bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.UpdateSeatGroup(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}

func TestSeatGroupHandler_DeleteSeatGroup(t *testing.T) {
	tests := []struct {
		name             string
		id               string
		setupMock        func(*MockSeatGroupUsecase)
		expectedStatus   int
		validateResponse func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful delete",
			id:   "1",
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("DeleteSeatGroup", 1).Return(nil)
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
			setupMock:      func(m *MockSeatGroupUsecase) {},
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
			setupMock: func(m *MockSeatGroupUsecase) {
				m.On("DeleteSeatGroup", 999).Return(assert.AnError)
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
			mockUsecase := new(MockSeatGroupUsecase)
			tt.setupMock(mockUsecase)

			handler := NewSeatGroupHandler(mockUsecase)

			req := httptest.NewRequest("DELETE", "/api/v1/seat-groups/"+tt.id, nil)
			req = mux.SetURLVars(req, map[string]string{"id": tt.id})
			w := httptest.NewRecorder()

			handler.DeleteSeatGroup(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.validateResponse(t, w)
			mockUsecase.AssertExpectations(t)
		})
	}
}
