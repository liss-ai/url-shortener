package cached

import (
	"context"

	"github.com/liss-ai/url-shortener/internal/domain"
	"github.com/liss-ai/url-shortener/internal/usecase"
)

type Cache interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

type Repository struct {
	primary usecase.LinkRepo
	cache   Cache
}

func NewRepository(primary usecase.LinkRepo, cache Cache) *Repository {
	return &Repository{
		primary: primary,
		cache:   cache,
	}
}

func (r *Repository) Save(ctx context.Context, link domain.Link) error {
	if err := r.primary.Save(ctx, link); err != nil {
		return err
	}

	_ = r.cache.Set(ctx, cacheKey(link.ShortCode), link.OriginalURL)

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

	_ = r.cache.Set(ctx, cacheKey(code), link.OriginalURL)

	return link, nil
}

func (r *Repository) GetByURL(ctx context.Context, url string) (domain.Link, error) {
	return r.primary.GetByURL(ctx, url)
}

func cacheKey(code string) string {
	return "code:" + code
}
