package response

import (
	"encoding/json"
	"net/http"
)

type apiEnvelope struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// JSON writes a raw JSON payload with the given HTTP status code.
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// OK writes a standardized success response.
func OK(w http.ResponseWriter, status int, message string, data any) {
	JSON(w, status, apiEnvelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error writes a standardized JSON error response.
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, apiEnvelope{
		Success: false,
		Message: message,
	})
}
