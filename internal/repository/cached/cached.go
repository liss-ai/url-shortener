package cached

import (
	"context"
	"log"

	"github.com/liss-ai/url-shortener/internal/domain"
)

type Cache interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

type PrimaryRepository interface {
	Save(ctx context.Context, link domain.Link) error
	GetByCode(ctx context.Context, code string) (domain.Link, error)
	GetByURL(ctx context.Context, url string) (domain.Link, error)
}

type Repository struct {
	primary PrimaryRepository
	cache   Cache
}

func NewRepository(primary PrimaryRepository, cache Cache) *Repository {
	return &Repository{
		primary: primary,
		cache:   cache,
	}
}

func (r *Repository) Save(ctx context.Context, link domain.Link) error {
	if err := r.primary.Save(ctx, link); err != nil {
		return err
	}

	if err := r.cache.Set(ctx, cacheKey(link.ShortCode), link.OriginalURL); err != nil {
		log.Printf("cache set failed for code %q: %v", link.ShortCode, err)
	}

	return nil
}

func (r *Repository) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	originalURL, ok, err := r.cache.Get(ctx, cacheKey(code))
	if err == nil && ok {
		return domain.Link{
			ShortCode:   code,
			OriginalURL: originalURL,
		}, nil
	}

	link, err := r.primary.GetByCode(ctx, code)
	if err != nil {
		return domain.Link{}, err
	}

	if err := r.cache.Set(ctx, cacheKey(code), link.OriginalURL); err != nil {
		log.Printf("cache set failed for code %q: %v", code, err)
	}

	return link, nil
}

func (r *Repository) GetByURL(ctx context.Context, url string) (domain.Link, error) {
	return r.primary.GetByURL(ctx, url)
}

func cacheKey(code string) string {
	return "code:" + code
}
