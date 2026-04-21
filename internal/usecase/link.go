package usecase

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/liss-ai/url-shortener/internal/domain"
)

const maxAttempts = 100

type ShortCodeConfig interface {
	GetAlphabet() string
	GetLength() int
}

type ShortCodeGenerator interface {
	Generate() (string, error)
}

type LinkRepo interface {
	Save(ctx context.Context, link domain.Link) error
	GetByCode(ctx context.Context, code string) (domain.Link, error)
	GetByURL(ctx context.Context, url string) (domain.Link, error)
}

type LinkService struct {
	repo      LinkRepo
	generator ShortCodeGenerator
	config    ShortCodeConfig
}

func NewLinkService(repo LinkRepo, generator ShortCodeGenerator, config ShortCodeConfig) *LinkService {
	return &LinkService{
		repo:      repo,
		generator: generator,
		config:    config,
	}
}

func (s *LinkService) CreateShortLink(ctx context.Context, originalURL string) (domain.Link, error) {
	normalizedURL, err := validateURL(originalURL)
	if err != nil {
		return domain.Link{}, err
	}

	existing, err := s.repo.GetByURL(ctx, normalizedURL)
	if err == nil {
		return existing, nil
	}

	if !errors.Is(err, domain.ErrLinkNotFound) {
		return domain.Link{}, err
	}

	for attempt := 0; attempt < maxAttempts; attempt++ {
		candidate, err := s.generator.Generate()
		if err != nil {
			return domain.Link{}, err
		}

		if err := s.validateShortCode(candidate); err != nil {
			continue
		}

		link := domain.Link{
			ShortCode:   candidate,
			OriginalURL: normalizedURL,
		}

		if err := s.repo.Save(ctx, link); err != nil {
			switch {
			case errors.Is(err, domain.ErrShortCodeConflict):
				continue
			case errors.Is(err, domain.ErrOriginalURLConflict):
				existing, getErr := s.repo.GetByURL(ctx, normalizedURL)
				if getErr == nil {
					return existing, nil
				}
				if errors.Is(getErr, domain.ErrLinkNotFound) {
					return domain.Link{}, err
				}
				return domain.Link{}, getErr
			default:
				return domain.Link{}, err
			}
		}

		return link, nil
	}

	return domain.Link{}, domain.ErrShortCodeGenerationFailed
}

func (s *LinkService) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	if err := s.validateShortCode(code); err != nil {
		return domain.Link{}, err
	}

	return s.repo.GetByCode(ctx, code)
}

func validateURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", domain.ErrEmptyURL
	}

	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil {
		return "", domain.ErrInvalidURL
	}

	if parsed.Host == "" {
		return "", domain.ErrInvalidURL
	}

	return trimmed, nil
}

func (s *LinkService) validateShortCode(code string) error {
	if code == "" {
		return domain.ErrEmptyShortCode
	}

	if len(code) != s.config.GetLength() {
		return domain.ErrInvalidShortCode
	}

	alphabet := s.config.GetAlphabet()
	for i := 0; i < len(code); i++ {
		if strings.IndexByte(alphabet, code[i]) == -1 {
			return domain.ErrInvalidShortCode
		}
	}

	return nil
}
