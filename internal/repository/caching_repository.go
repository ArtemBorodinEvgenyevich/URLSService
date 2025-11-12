package repository

import (
	"context"
	"time"

	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/cache"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/domain"
)

type cachingRepository struct {
	repo  URLRepository
	cache cache.URLCache
}

func NewCachingRepository(repo URLRepository, cache cache.URLCache) URLRepository {
	return &cachingRepository{
		repo:  repo,
		cache: cache,
	}
}

func (r *cachingRepository) Create(ctx context.Context, url *domain.URL) error {
	err := r.repo.Create(ctx, url)
	if err != nil {
		return err
	}

	cacheTTL := time.Until(url.ExpiresAt)
	if cacheTTL > 0 {
		if err = r.cache.Set(ctx, url.ShortCode, url, cacheTTL); err != nil {
			return err
		}
	}

	return nil
}

func (r *cachingRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.URL, error) {
	url, err := r.cache.Get(ctx, shortCode)
	if err == nil {
		return url, nil
	}

	url, err = r.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	cacheTTL := time.Until(url.ExpiresAt)
	if cacheTTL > 0 {
		if err = r.cache.Set(ctx, url.ShortCode, url, cacheTTL); err != nil {
			return nil, err
		}
	}

	return url, nil
}

func (r *cachingRepository) Delete(ctx context.Context, shortCode string) error {
	err := r.repo.Delete(ctx, shortCode)
	if err != nil {
		return err
	}

	if err = r.cache.Delete(ctx, shortCode); err != nil {
		return err
	}

	return nil
}
