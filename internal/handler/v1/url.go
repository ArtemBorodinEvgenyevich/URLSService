package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/logger"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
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
	ctx := r.Context()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.AppLogErrorCtx(ctx, "Failed to decode request body", zap.Error(err))
		respondWithError(ctx, w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	url, err := h.service.CreateShortURL(ctx, req.URL, req.TTL)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidURL):
			logger.AppLogInfoCtx(ctx, "Invalid URL provided",
				zap.String("url", req.URL),
				zap.Error(err),
			)
			respondWithError(ctx, w, http.StatusBadRequest, "Invalid URL", err.Error())
		case errors.Is(err, service.ErrInvalidTTL):
			logger.AppLogInfoCtx(ctx, "Invalid URL provided",
				zap.Int("ttl", req.TTL),
				zap.Error(err),
			)
			respondWithError(ctx, w, http.StatusBadRequest, "Invalid TTL", err.Error())
		default:
			logger.AppLogErrorCtx(ctx, "Failed to create URL",
				zap.Error(err),
				zap.String("url", req.URL),
			)
			respondWithError(ctx, w, http.StatusInternalServerError, "Internal server error", "")
		}
		return
	}

	response := URLResponse{
		ShortURL:  url.ShortCode,
		ExpiresAt: url.ExpiresAt.Format(time.RFC3339),
	}

	respondWithJSON(ctx, w, http.StatusCreated, response)
}

// Get retrieves the original URL by short code
func (h *URLHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	shortCode := chi.URLParam(r, "shortCode")

	if shortCode == "" {
		logger.AppLogInfoCtx(ctx, "Empty short code provided")
		respondWithError(ctx, w, http.StatusBadRequest, "Short code is required", "")
		return
	}

	url, err := h.service.GetURL(ctx, shortCode)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			logger.AppLogInfoCtx(ctx, "URL not found",
				zap.String("short_code", shortCode),
			)
			respondWithError(ctx, w, http.StatusNotFound, "URL not found", "")
		default:
			logger.AppLogErrorCtx(ctx, "Failed to get URL",
				zap.Error(err),
				zap.String("short_code", shortCode),
			)
			respondWithError(ctx, w, http.StatusInternalServerError, "Internal server error", "")
		}
		return
	}

	response := URLDataResponse{
		OriginalURL: url.OriginalURL,
		ExpiresAt:   url.ExpiresAt.Format(time.RFC3339),
	}

	respondWithJSON(ctx, w, http.StatusOK, response)
}

// Delete removes a short URL
func (h *URLHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	shortCode := chi.URLParam(r, "shortCode")

	if shortCode == "" {
		logger.AppLogInfoCtx(ctx, "Empty short code provided")
		respondWithError(ctx, w, http.StatusBadRequest, "Short code is required", "")
		return
	}

	err := h.service.DeleteURL(ctx, shortCode)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			logger.AppLogInfoCtx(ctx, "URL not found",
				zap.String("short_code", shortCode),
			)
			respondWithError(ctx, w, http.StatusNotFound, "URL not found", "")
		default:
			logger.AppLogErrorCtx(ctx, "Failed to delete URL",
				zap.Error(err),
				zap.String("short_code", shortCode),
			)
			respondWithError(ctx, w, http.StatusInternalServerError, "Internal server error", "")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
