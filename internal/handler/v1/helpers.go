package v1

import (
	"encoding/json"
	"log"
	"net/http"
)

// respondWithJSON is a helper function for consistent JSON responses
func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if payload != nil {
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			log.Printf("[ERROR] Failed to encode JSON response: %v", err)
		}
	}
}

// respondWithError is a helper function for consistent error responses
func respondWithError(w http.ResponseWriter, statusCode int, error string, message string) {
	errorResponse := ErrorResponse{
		Error:   error,
		Message: message,
	}
	respondWithJSON(w, statusCode, errorResponse)
}
