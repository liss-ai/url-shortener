package usecase

import (
	"URLshorter/internal/domain"
	"URLshorter/pkg/shortcode"
	"context"
	"errors"
	"strings"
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
	if strings.TrimSpace(originalURL) == "" {
		return domain.Link{}, domain.ErrEmptyURL
	}

	existing, err := s.repo.GetByURL(ctx, originalURL)
	if err == nil {
		return existing, nil
	}

	if !errors.Is(err, domain.ErrLinkNotFound) {
		return domain.Link{}, err
	}

	for attempt := 0; attempt < maxAttempts; attempt++ {
		probe := attempt * attempt
		candidate := shortcode.GenerateFromURL(originalURL, probe)

		existingByCode, err := s.repo.GetByCode(ctx, candidate)
		if err != nil {
			if !errors.Is(err, domain.ErrLinkNotFound) {
				return domain.Link{}, err
			}

			link := domain.Link{
				ShortCode:   candidate,
				OriginalURL: originalURL,
			}

			if err := s.repo.Save(ctx, link); err != nil {
				return domain.Link{}, err
			}

			return link, nil
		}

		if existingByCode.OriginalURL == originalURL {
			return existingByCode, nil
		}
	}

	return domain.Link{}, domain.ErrShortCodeGenerationFailed
}

func (s *LinkService) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	return s.repo.GetByCode(ctx, code)
}
