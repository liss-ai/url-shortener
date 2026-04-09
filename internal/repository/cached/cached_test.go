package cached

import (
	"context"
	"errors"
	"testing"

	"github.com/liss-ai/url-shortener/internal/domain"
)

type fakePrimary struct {
	saveFn      func(ctx context.Context, link domain.Link) error
	getByCodeFn func(ctx context.Context, code string) (domain.Link, error)
	getByURLFn  func(ctx context.Context, url string) (domain.Link, error)
}

func (f fakePrimary) Save(ctx context.Context, link domain.Link) error {
	return f.saveFn(ctx, link)
}

func (f fakePrimary) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	return f.getByCodeFn(ctx, code)
}

func (f fakePrimary) GetByURL(ctx context.Context, url string) (domain.Link, error) {
	return f.getByURLFn(ctx, url)
}

type fakeCache struct {
	getFn func(ctx context.Context, key string) (string, bool, error)
	setFn func(ctx context.Context, key, value string) error
}

func (f fakeCache) Get(ctx context.Context, key string) (string, bool, error) {
	return f.getFn(ctx, key)
}

func (f fakeCache) Set(ctx context.Context, key, value string) error {
	return f.setFn(ctx, key, value)
}

func TestGetByCodeReturnsFromCache(t *testing.T) {
	repo := NewRepository(
		fakePrimary{
			getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
				t.Fatal("primary repo should not be called on cache hit")
				return domain.Link{}, nil
			},
			saveFn: func(ctx context.Context, link domain.Link) error { return nil },
			getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
				return domain.Link{}, nil
			},
		},
		fakeCache{
			getFn: func(ctx context.Context, key string) (string, bool, error) {
				if key != "code:abc123" {
					t.Fatalf("unexpected cache key: %s", key)
				}

				return "https://example.com", true, nil
			},
			setFn: func(ctx context.Context, key, value string) error { return nil },
		},
	)

	link, err := repo.GetByCode(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("GetByCode returned error: %v", err)
	}

	if link.ShortCode != "abc123" {
		t.Fatalf("unexpected short code: %s", link.ShortCode)
	}

	if link.OriginalURL != "https://example.com" {
		t.Fatalf("unexpected original url: %s", link.OriginalURL)
	}
}

func TestGetByCodeWarmsCacheAfterPrimaryLookup(t *testing.T) {
	cacheSetCalled := false

	repo := NewRepository(
		fakePrimary{
			getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
				return domain.Link{
					ShortCode:   "abc123",
					OriginalURL: "https://example.com",
				}, nil
			},
			saveFn: func(ctx context.Context, link domain.Link) error { return nil },
			getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
				return domain.Link{}, nil
			},
		},
		fakeCache{
			getFn: func(ctx context.Context, key string) (string, bool, error) {
				return "", false, nil
			},
			setFn: func(ctx context.Context, key, value string) error {
				cacheSetCalled = true
				if key != "code:abc123" {
					t.Fatalf("unexpected cache key: %s", key)
				}

				if value != "https://example.com" {
					t.Fatalf("unexpected cache value: %s", value)
				}

				return nil
			},
		},
	)

	_, err := repo.GetByCode(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("GetByCode returned error: %v", err)
	}

	if !cacheSetCalled {
		t.Fatal("expected cache.Set to be called")
	}
}

func TestSaveWritesPrimaryAndAttemptsCache(t *testing.T) {
	primarySaved := false
	cacheSaved := false

	repo := NewRepository(
		fakePrimary{
			saveFn: func(ctx context.Context, link domain.Link) error {
				primarySaved = true
				return nil
			},
			getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
				return domain.Link{}, nil
			},
			getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
				return domain.Link{}, nil
			},
		},
		fakeCache{
			getFn: func(ctx context.Context, key string) (string, bool, error) {
				return "", false, nil
			},
			setFn: func(ctx context.Context, key, value string) error {
				cacheSaved = true
				return nil
			},
		},
	)

	err := repo.Save(context.Background(), domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
	})
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	if !primarySaved {
		t.Fatal("expected primary Save to be called")
	}

	if !cacheSaved {
		t.Fatal("expected cache Set to be called")
	}
}

func TestGetByCodeFallsBackToPrimaryOnCacheError(t *testing.T) {
	repo := NewRepository(
		fakePrimary{
			getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
				return domain.Link{
					ShortCode:   code,
					OriginalURL: "https://example.com",
				}, nil
			},
			saveFn: func(ctx context.Context, link domain.Link) error { return nil },
			getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
				return domain.Link{}, nil
			},
		},
		fakeCache{
			getFn: func(ctx context.Context, key string) (string, bool, error) {
				return "", false, errors.New("cache down")
			},
			setFn: func(ctx context.Context, key, value string) error { return nil },
		},
	)

	link, err := repo.GetByCode(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("GetByCode returned error: %v", err)
	}

	if link.OriginalURL != "https://example.com" {
		t.Fatalf("unexpected original url: %s", link.OriginalURL)
	}
}

func TestSaveIgnoresCacheError(t *testing.T) {
	repo := NewRepository(
		fakePrimary{
			saveFn: func(ctx context.Context, link domain.Link) error { return nil },
			getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
				return domain.Link{}, nil
			},
			getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
				return domain.Link{}, nil
			},
		},
		fakeCache{
			getFn: func(ctx context.Context, key string) (string, bool, error) {
				return "", false, nil
			},
			setFn: func(ctx context.Context, key, value string) error {
				return errors.New("cache down")
			},
		},
	)

	err := repo.Save(context.Background(), domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
	})
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
}
