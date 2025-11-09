package v1

// CreateURLRequest represents the request to create a short URL
type CreateURLRequest struct {
	URL string `json:"url" example:"https://example.com"`
	TTL int    `json:"ttl" example:"3600"`
}

// URLResponse represents the response after creating a short URL
type URLResponse struct {
	ShortURL  string `json:"short_url" example:"abc123"`
	ExpiresAt string `json:"expires_at" example:"2025-11-10T12:00:00Z"`
}

// URLDataResponse represents the response when retrieving URL data
type URLDataResponse struct {
	OriginalURL string `json:"original_url" example:"https://example.com"`
	ExpiresAt   string `json:"expires_at" example:"2025-11-10T12:00:00Z"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error" example:"Invalid request"`
	Message string `json:"message,omitempty" example:"URL is required"`
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

// ReadinessResponse represents readiness check response
type ReadinessResponse struct {
	Status   string `json:"status" example:"ok"`
	Postgres string `json:"postgres,omitempty" example:"up"`
	Redis    string `json:"redis,omitempty" example:"up"`
	Reason   string `json:"reason,omitempty" example:"shutting down"`
}
