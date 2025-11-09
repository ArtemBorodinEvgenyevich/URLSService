package repository

import (
	"context"
	"errors"

	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/domain"
)

var ErrNotFound = errors.New("url not found")

type URLRepository interface {
	Create(ctx context.Context, url *domain.URL) error
	GetByShortCode(ctx context.Context, shortCode string) (*domain.URL, error)
	Delete(ctx context.Context, shortCode string) error
}
