package usecase

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/liss-ai/url-shortener/internal/domain"
	"github.com/liss-ai/url-shortener/pkg/shortcode"
)

const maxAttempts = 100

type LinkRepo interface {
	Save(ctx context.Context, link domain.Link) error
	GetByCode(ctx context.Context, code string) (domain.Link, error)
	GetByURL(ctx context.Context, url string) (domain.Link, error)
}

type LinkService struct {
	repo LinkRepo
}

func NewLinkService(repo LinkRepo) *LinkService {
	return &LinkService{repo: repo}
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
		probe := attempt * attempt
		candidate := shortcode.GenerateFromURL(normalizedURL, probe)

		existingByCode, err := s.repo.GetByCode(ctx, candidate)
		if err != nil {
			if !errors.Is(err, domain.ErrLinkNotFound) {
				return domain.Link{}, err
			}

			link := domain.Link{
				ShortCode:   candidate,
				OriginalURL: normalizedURL,
			}

			if err := s.repo.Save(ctx, link); err != nil {
				return domain.Link{}, err
			}

			return link, nil
		}

		if existingByCode.OriginalURL == normalizedURL {
			return existingByCode, nil
		}
	}

	return domain.Link{}, domain.ErrShortCodeGenerationFailed
}

func (s *LinkService) GetByCode(ctx context.Context, code string) (domain.Link, error) {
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

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", domain.ErrInvalidURL
	}

	return trimmed, nil
}
