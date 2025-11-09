package v1

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/service"
	"github.com/go-chi/chi/v5"
)

type URLHandler struct {
	service service.URLService
}

func NewURLHandler(service service.URLService) *URLHandler {
	return &URLHandler{service: service}
}

// Create creates a new short URL
func (h *URLHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateURLRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	url, err := h.service.CreateShortURL(r.Context(), req.URL, req.TTL)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidURL):
			respondWithError(w, http.StatusBadRequest, "Invalid URL", err.Error())
		case errors.Is(err, service.ErrInvalidTTL):
			respondWithError(w, http.StatusBadRequest, "Invalid TTL", err.Error())
		default:
			log.Printf("[ERROR] Failed to create short URL: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Internal server error", "")
		}
		return
	}

	response := URLResponse{
		ShortURL:  url.ShortCode,
		ExpiresAt: url.ExpiresAt.Format(time.RFC3339),
	}

	respondWithJSON(w, http.StatusCreated, response)
}

// Get retrieves the original URL by short code
func (h *URLHandler) Get(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")

	if shortCode == "" {
		respondWithError(w, http.StatusBadRequest, "Short code is required", "")
		return
	}

	url, err := h.service.GetURL(r.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			respondWithError(w, http.StatusNotFound, "URL not found", "")
		default:
			log.Printf("[ERROR] Failed to get URL: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Internal server error", "")
		}
		return
	}

	response := URLDataResponse{
		OriginalURL: url.OriginalURL,
		ExpiresAt:   url.ExpiresAt.Format(time.RFC3339),
	}

	respondWithJSON(w, http.StatusOK, response)
}

// Delete removes a short URL
func (h *URLHandler) Delete(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")

	if shortCode == "" {
		respondWithError(w, http.StatusBadRequest, "Short code is required", "")
		return
	}

	err := h.service.DeleteURL(r.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			respondWithError(w, http.StatusNotFound, "URL not found", "")
		default:
			log.Printf("[ERROR] Failed to delete URL: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Internal server error", "")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
