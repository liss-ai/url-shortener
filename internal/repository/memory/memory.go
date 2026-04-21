package memory

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/liss-ai/url-shortener/internal/domain"
)

type Repository struct {
	mu       sync.RWMutex
	byCode   map[string]string
	byURL    map[string]string
	dumpPath string
}

type snapshot struct {
	Links []domain.Link `json:"links"`
}

type Option func(*Repository) error

func WithDump(path string) Option {
	return func(r *Repository) error {
		r.dumpPath = path
		if path == "" {
			return nil
		}

		if err := r.LoadFromFile(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}

			return err
		}

		return nil
	}
}

func NewRepository(opts ...Option) (*Repository, error) {
	repo := &Repository{
		byCode: make(map[string]string),
		byURL:  make(map[string]string),
	}

	for _, opt := range opts {
		if err := opt(repo); err != nil {
			return nil, err
		}
	}

	return repo, nil
}

func MustNewRepository(opts ...Option) *Repository {
	repo, err := NewRepository(opts...)
	if err != nil {
		panic(err)
	}

	return repo
}

func (r *Repository) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	originalURL, ok := r.byCode[code]
	if !ok {
		return domain.Link{}, domain.ErrLinkNotFound
	}

	return domain.Link{
		ShortCode:   code,
		OriginalURL: originalURL,
	}, nil
}

func (r *Repository) GetByURL(ctx context.Context, url string) (domain.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	shortCode, ok := r.byURL[url]
	if !ok {
		return domain.Link{}, domain.ErrLinkNotFound
	}

	return domain.Link{
		ShortCode:   shortCode,
		OriginalURL: url,
	}, nil
}

func (r *Repository) Save(ctx context.Context, link domain.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if existingOriginalURL, ok := r.byCode[link.ShortCode]; ok && existingOriginalURL != link.OriginalURL {
		return domain.ErrShortCodeConflict
	}

	if existingShortCode, ok := r.byURL[link.OriginalURL]; ok && existingShortCode != link.ShortCode {
		return domain.ErrOriginalURLConflict
	}

	r.byCode[link.ShortCode] = link.OriginalURL
	r.byURL[link.OriginalURL] = link.ShortCode

	return nil
}

func (r *Repository) DumpToFile(path string) error {
	r.mu.RLock()
	links := make([]domain.Link, 0, len(r.byCode))
	for shortCode, originalURL := range r.byCode {
		links = append(links, domain.Link{
			ShortCode:   shortCode,
			OriginalURL: originalURL,
		})
	}
	r.mu.RUnlock()

	data, err := json.MarshalIndent(snapshot{Links: links}, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp(filepath.Dir(path), "memory-dump-*.tmp")
	if err != nil {
		return err
	}

	tmpName := tmpFile.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}

	if err := tmpFile.Close(); err != nil {
		return err
	}

	return os.Rename(tmpName, path)
}

func (r *Repository) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var dump snapshot
	if err := json.Unmarshal(data, &dump); err != nil {
		return err
	}

	byCode := make(map[string]string, len(dump.Links))
	byURL := make(map[string]string, len(dump.Links))
	for _, link := range dump.Links {
		byCode[link.ShortCode] = link.OriginalURL
		byURL[link.OriginalURL] = link.ShortCode
	}

	r.mu.Lock()
	r.byCode = byCode
	r.byURL = byURL
	r.dumpPath = path
	r.mu.Unlock()

	return nil
}

func (r *Repository) Dump() error {
	if r.dumpPath == "" {
		return nil
	}

	return r.DumpToFile(r.dumpPath)
}

func (r *Repository) StartAutoDump(ctx context.Context, interval time.Duration, onError func(error)) {
	if r.dumpPath == "" || interval <= 0 {
		return
	}

	ticker := time.NewTicker(interval)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := r.Dump(); err != nil && onError != nil {
					onError(err)
				}
			}
		}
	}()
}
