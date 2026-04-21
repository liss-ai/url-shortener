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

type fakeGenerator struct {
	generateFn func() (string, error)
}

type fakeConfig struct {
	alphabet string
	length   int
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

func (f fakeGenerator) Generate() (string, error) {
	return f.generateFn()
}

func (f fakeConfig) GetAlphabet() string {
	return f.alphabet
}

func (f fakeConfig) GetLength() int {
	return f.length
}

func generatorFromNext(nextFn func() (string, error)) fakeGenerator {
	return fakeGenerator{
		generateFn: nextFn,
	}
}

func defaultTestConfig() fakeConfig {
	return fakeConfig{
		alphabet: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_",
		length:   10,
	}
}

func newTestLinkService(repo fakeRepo, generator fakeGenerator) *LinkService {
	return NewLinkService(repo, generator, defaultTestConfig())
}

func TestCreateShortLinkReturnsExistingLink(t *testing.T) {
	service := newTestLinkService(fakeRepo{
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
	}, generatorFromNext(func() (string, error) {
		t.Fatal("generator should not be called when url already exists")
		return "", nil
	}))

	link, err := service.CreateShortLink(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("CreateShortLink returned error: %v", err)
	}

	if link.ShortCode != "existing01" {
		t.Fatalf("unexpected short code: %s", link.ShortCode)
	}
}

func TestCreateShortLinkReturnsErrEmptyURL(t *testing.T) {
	service := newTestLinkService(fakeRepo{
		saveFn:      func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn:  func(ctx context.Context, url string) (domain.Link, error) { return domain.Link{}, nil },
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) { return domain.Link{}, nil },
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

	_, err := service.CreateShortLink(context.Background(), "   ")
	if !errors.Is(err, domain.ErrEmptyURL) {
		t.Fatalf("expected ErrEmptyURL, got %v", err)
	}
}

func TestCreateShortLinkReturnsErrInvalidURL(t *testing.T) {
	service := newTestLinkService(fakeRepo{
		saveFn:      func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn:  func(ctx context.Context, url string) (domain.Link, error) { return domain.Link{}, nil },
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) { return domain.Link{}, nil },
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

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

	service := newTestLinkService(fakeRepo{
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
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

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

	service := newTestLinkService(fakeRepo{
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
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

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
	service := newTestLinkService(fakeRepo{
		saveFn:     func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) { return domain.Link{}, nil },
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{ShortCode: code, OriginalURL: "https://example.com"}, nil
		},
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

	link, err := service.GetByCode(context.Background(), "abc123defg")
	if err != nil {
		t.Fatalf("GetByCode returned error: %v", err)
	}

	if link.OriginalURL != "https://example.com" {
		t.Fatalf("unexpected original url: %s", link.OriginalURL)
	}
}

func TestGetByCodeReturnsErrEmptyShortCode(t *testing.T) {
	service := newTestLinkService(fakeRepo{
		saveFn:     func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) { return domain.Link{}, nil },
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			t.Fatal("GetByCode repository method should not be called for empty short code")
			return domain.Link{}, nil
		},
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

	_, err := service.GetByCode(context.Background(), "")
	if !errors.Is(err, domain.ErrEmptyShortCode) {
		t.Fatalf("expected ErrEmptyShortCode, got %v", err)
	}
}

func TestGetByCodeReturnsErrInvalidShortCode(t *testing.T) {
	service := newTestLinkService(fakeRepo{
		saveFn:     func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) { return domain.Link{}, nil },
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			t.Fatal("GetByCode repository method should not be called for invalid short code")
			return domain.Link{}, nil
		},
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

	invalidCodes := []string{
		"abc",
		"abc123def!",
	}

	for _, code := range invalidCodes {
		_, err := service.GetByCode(context.Background(), code)
		if !errors.Is(err, domain.ErrInvalidShortCode) {
			t.Fatalf("expected ErrInvalidShortCode for %q, got %v", code, err)
		}
	}
}

func TestCreateShortLinkRetriesOnShortCodeConflict(t *testing.T) {
	attempts := 0

	service := newTestLinkService(fakeRepo{
		saveFn: func(ctx context.Context, link domain.Link) error {
			if link.ShortCode == "abc123defg" {
				return domain.ErrShortCodeConflict
			}

			return nil
		},
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
	}, generatorFromNext(func() (string, error) {
		attempts++
		if attempts == 1 {
			return "abc123defg", nil
		}
		return "xyz987qwer", nil
	}))

	link, err := service.CreateShortLink(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("CreateShortLink returned error: %v", err)
	}

	if attempts != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts)
	}

	if link.ShortCode != "xyz987qwer" {
		t.Fatalf("unexpected short code: %s", link.ShortCode)
	}
}

func TestCreateShortLinkReturnsExistingOnOriginalURLConflict(t *testing.T) {
	service := newTestLinkService(fakeRepo{
		saveFn: func(ctx context.Context, link domain.Link) error {
			return domain.ErrOriginalURLConflict
		},
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{
				ShortCode:   "existing01",
				OriginalURL: url,
			}, nil
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

	link, err := service.CreateShortLink(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("CreateShortLink returned error: %v", err)
	}

	if link.ShortCode != "existing01" {
		t.Fatalf("unexpected short code: %s", link.ShortCode)
	}
}

func TestCreateShortLinkReturnsGeneratorError(t *testing.T) {
	genErr := errors.New("generator failed")

	service := newTestLinkService(fakeRepo{
		saveFn: func(ctx context.Context, link domain.Link) error { return nil },
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
	}, generatorFromNext(func() (string, error) { return "", genErr }))

	_, err := service.CreateShortLink(context.Background(), "https://example.com")
	if !errors.Is(err, genErr) {
		t.Fatalf("expected generator error, got %v", err)
	}
}

func TestCreateShortLinkSkipsInvalidGeneratedCode(t *testing.T) {
	attempts := 0

	service := newTestLinkService(fakeRepo{
		saveFn: func(ctx context.Context, link domain.Link) error {
			if link.ShortCode != "abc123defg" {
				t.Fatalf("unexpected code saved: %s", link.ShortCode)
			}
			return nil
		},
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
	}, generatorFromNext(func() (string, error) {
		attempts++
		if attempts == 1 {
			return "bad", nil
		}
		return "abc123defg", nil
	}))

	link, err := service.CreateShortLink(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("CreateShortLink returned error: %v", err)
	}

	if attempts != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts)
	}

	if link.ShortCode != "abc123defg" {
		t.Fatalf("unexpected short code: %s", link.ShortCode)
	}
}

func TestCreateShortLinkReturnsErrShortCodeGenerationFailedOnMaxAttempts(t *testing.T) {
	service := newTestLinkService(fakeRepo{
		saveFn: func(ctx context.Context, link domain.Link) error { return domain.ErrShortCodeConflict },
		getByURLFn: func(ctx context.Context, url string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
		getByCodeFn: func(ctx context.Context, code string) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkNotFound
		},
	}, generatorFromNext(func() (string, error) { return "abc123defg", nil }))

	_, err := service.CreateShortLink(context.Background(), "https://example.com")
	if !errors.Is(err, domain.ErrShortCodeGenerationFailed) {
		t.Fatalf("expected ErrShortCodeGenerationFailed, got %v", err)
	}
}
