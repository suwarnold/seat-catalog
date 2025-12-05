package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

// ErrorDetail represents detailed error information
type ErrorDetail struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// Response represents a standard API response
type Response struct {
	Success    bool         `json:"success"`
	StatusCode int          `json:"status_code"`
	Data       interface{}  `json:"data,omitempty"`
	Error      *ErrorDetail `json:"error,omitempty"`
	Message    string       `json:"message,omitempty"`
}

// JSON writes a JSON response
func JSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log encoding errors but can't change response at this point
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

// Success writes a success response
func Success(w http.ResponseWriter, statusCode int, data interface{}) {
	JSON(w, statusCode, Response{
		Success:    true,
		StatusCode: statusCode,
		Data:       data,
	})
}

// SuccessWithMessage writes a success response with a message
func SuccessWithMessage(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	JSON(w, statusCode, Response{
		Success:    true,
		StatusCode: statusCode,
		Data:       data,
		Message:    message,
	})
}

// Error writes an error response
func Error(w http.ResponseWriter, statusCode int, err error) {
	if err == nil {
		// Fallback if nil error is passed
		JSON(w, statusCode, Response{
			Success:    false,
			StatusCode: statusCode,
			Error: &ErrorDetail{
				Message: "An unknown error occurred",
			},
		})
		return
	}

	JSON(w, statusCode, Response{
		Success:    false,
		StatusCode: statusCode,
		Error: &ErrorDetail{
			Message: err.Error(),
		},
	})
}

// ErrorWithCode writes an error response with an error code
func ErrorWithCode(w http.ResponseWriter, statusCode int, code string, message string) {
	JSON(w, statusCode, Response{
		Success:    false,
		StatusCode: statusCode,
		Error: &ErrorDetail{
			Message: message,
			Code:    code,
		},
	})
}
