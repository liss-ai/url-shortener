package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/liss-ai/url-shortener/internal/domain"
)

type fakeRepo struct {
	saveFn      func(ctx context.Context, link domain.Link) error
	getByCodeFn func(ctx context.Context, code string) (domain.Link, error)
	getByURLFn  func(ctx context.Context, url string) (domain.Link, error)
}

func (f fakeRepo) Save(ctx context.Context, link domain.Link) error {
	return f.saveFn(ctx, link)
}

func (f fakeRepo) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	return f.getByCodeFn(ctx, code)
}

func (f fakeRepo) GetByURL(ctx context.Context, url string) (domain.Link, error) {
	return f.getByURLFn(ctx, url)
}

func TestCreateShortLinkReturnsExistingLink(t *testing.T) {
	service := NewLinkService(fakeRepo{
		saveFn: func(ctx context.Context, link domain.Link) error {
			t.Fatal("save should not be called when url already exists")
			return nil
		},
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{
				ShortCode:   "existing01",
				OriginalURL: url,
			}, nil
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, nil
		},
	})

	link, err := service.CreateShortLink(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("CreateShortLink returned error: %v", err)
	}

	if link.ShortCode != "existing01" {
		t.Fatalf("unexpected short code: %s", link.ShortCode)
	}
}

func TestCreateShortLinkReturnsErrEmptyURL(t *testing.T) {
	service := NewLinkService(fakeRepo{
		saveFn:      func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn:  func(ctx context.Context, url string) (domain.Link, error) { return domain.Link{}, nil },
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) { return domain.Link{}, nil },
	})

	_, err := service.CreateShortLink(context.Background(), "   ")
	if !errors.Is(err, domain.ErrEmptyURL) {
		t.Fatalf("expected ErrEmptyURL, got %v", err)
	}
}

func TestCreateShortLinkReturnsErrInvalidURL(t *testing.T) {
	service := NewLinkService(fakeRepo{
		saveFn:      func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn:  func(ctx context.Context, url string) (domain.Link, error) { return domain.Link{}, nil },
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) { return domain.Link{}, nil },
	})

	tests := []string{
		"example.com",
		"https:///path-only",
	}

	for _, input := range tests {
		_, err := service.CreateShortLink(context.Background(), input)
		if !errors.Is(err, domain.ErrInvalidURL) {
			t.Fatalf("expected ErrInvalidURL for %q, got %v", input, err)
		}
	}
}

func TestCreateShortLinkAcceptsNonHTTPURLScheme(t *testing.T) {
	var saved domain.Link

	service := NewLinkService(fakeRepo{
		saveFn: func(ctx context.Context, link domain.Link) error {
			saved = link
			return nil
		},
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
	})

	link, err := service.CreateShortLink(context.Background(), "ftp://example.com")
	if err != nil {
		t.Fatalf("CreateShortLink returned error: %v", err)
	}

	if link.OriginalURL != "ftp://example.com" {
		t.Fatalf("unexpected original url: %s", link.OriginalURL)
	}

	if saved != link {
		t.Fatalf("expected saved link to match returned link")
	}
}

func TestCreateShortLinkGeneratesAndSavesNewLink(t *testing.T) {
	var saved domain.Link

	service := NewLinkService(fakeRepo{
		saveFn: func(ctx context.Context, link domain.Link) error {
			saved = link
			return nil
		},
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
	})

	link, err := service.CreateShortLink(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("CreateShortLink returned error: %v", err)
	}

	if len(link.ShortCode) != 10 {
		t.Fatalf("unexpected short code length: %d", len(link.ShortCode))
	}

	if saved != link {
		t.Fatalf("expected saved link to match returned link")
	}
}

func TestGetByCodeDelegatesToRepo(t *testing.T) {
	service := NewLinkService(fakeRepo{
		saveFn:     func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) { return domain.Link{}, nil },
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{ShortCode: code, OriginalURL: "https://example.com"}, nil
		},
	})

	link, err := service.GetByCode(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("GetByCode returned error: %v", err)
	}

	if link.OriginalURL != "https://example.com" {
		t.Fatalf("unexpected original url: %s", link.OriginalURL)
	}
}
