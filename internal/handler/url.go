package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/service"
	"github.com/go-chi/chi/v5"
)

type CreateURLRequest struct {
	URL string `json:"url"`
	TTL int    `json:"ttl"`
}

type URLResponse struct {
	ShortUrl  string `json:"short_url"`
	ExpiresAt string `json:"expires_at"`
}

type URLDataResponse struct {
	OriginalURL string `json:"original_url"`
	ExpiresAt   string `json:"expires_at"`
}

type URLHandler struct {
	service service.URLService
}

func NewURLHandler(service service.URLService) *URLHandler {
	return &URLHandler{service: service}
}

func (h *URLHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateURLRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	url, err := h.service.CreateShortURL(r.Context(), req.URL, req.TTL)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidURL) || errors.Is(err, service.ErrInvalidTTL):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			log.Printf("Internal server error: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	response := URLResponse{
		ShortUrl:  url.ShortCode,
		ExpiresAt: url.ExpiresAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *URLHandler) Get(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")

	url, err := h.service.GetURL(r.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			http.NotFound(w, r)
		default:
			log.Printf("Internal server error: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	response := URLDataResponse{
		OriginalURL: url.OriginalURL,
		ExpiresAt:   url.ExpiresAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *URLHandler) Delete(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")

	err := h.service.DeleteURL(r.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			http.NotFound(w, r)
		default:
			log.Printf("Internal server error: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
